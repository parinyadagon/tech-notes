package handler

import (
	"net/http"
	"time"

	"github.com/labstack/echo/v4"
	echomw "github.com/labstack/echo/v4/middleware"
	"golang.org/x/time/rate"

	"personal-bloggx/internal/adapters/driving/http/middleware"
	"personal-bloggx/internal/core/domain"
	"personal-bloggx/internal/core/port"
)

const (
	bodyLimit = "1MB"

	// Login: 5 requests/minute per IP
	loginRateInterval = 12 * time.Second
	loginRateBurst    = 5
	loginRateExpiry   = 3 * time.Minute

	// Write (create/update/delete): 30 requests/minute per IP
	writeRateInterval = 2 * time.Second
	writeRateBurst    = 10
	writeRateExpiry   = 1 * time.Minute
)

// NewRouter wires all routes onto a new Echo instance and returns it.
func NewRouter(
	authSvc port.AuthService,
	articleSvc port.ArticleService,
	projectSvc port.ProjectService,
	seriesSvc port.SeriesService,
	corsOrigin string,
) *echo.Echo {
	e := echo.New()
	e.HideBanner = true

	e.Use(echomw.RequestLoggerWithConfig(echomw.RequestLoggerConfig{
		LogMethod:   true,
		LogURI:      true,
		LogStatus:   true,
		LogLatency:  true,
		LogRemoteIP: true,
		LogError:    true,
		HandleError: true,
		LogValuesFunc: func(c echo.Context, v echomw.RequestLoggerValues) error {
			if v.Error != nil {
				c.Logger().Errorf("REQUEST method=%s uri=%s status=%d latency=%s ip=%s error=%v",
					v.Method, v.URI, v.Status, v.Latency, v.RemoteIP, v.Error)
			} else {
				c.Logger().Infof("REQUEST method=%s uri=%s status=%d latency=%s ip=%s",
					v.Method, v.URI, v.Status, v.Latency, v.RemoteIP)
			}
			return nil
		},
	}))
	e.Use(echomw.Recover())
	// Security headers: X-Content-Type-Options, X-Frame-Options, HSTS, etc.
	e.Use(echomw.SecureWithConfig(echomw.SecureConfig{
		XSSProtection:         "1; mode=block",
		ContentTypeNosniff:    "nosniff",
		XFrameOptions:         "DENY",
		HSTSMaxAge:            31536000,
		HSTSPreloadEnabled:    true,
		ContentSecurityPolicy: "default-src 'none'",
		ReferrerPolicy:        "strict-origin-when-cross-origin",
	}))
	// Prevent large-body DoS
	e.Use(echomw.BodyLimit(bodyLimit))
	e.Use(echomw.CORSWithConfig(echomw.CORSConfig{
		AllowOrigins:     []string{corsOrigin},
		AllowMethods:     []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodOptions},
		AllowHeaders:     []string{echo.HeaderContentType, echo.HeaderAccept},
		AllowCredentials: true,
	}))

	authH := NewAuthHandler(authSvc)
	articleH := NewArticleHandler(articleSvc)
	projectH := NewProjectHandler(projectSvc)
	seriesH := NewSeriesHandler(seriesSvc)

	// Middleware factories
	requireAuth := middleware.RequireAuth(authSvc)
	requireAdmin := middleware.RequireAnyRole(domain.RoleAdmin)
	requireContentRole := middleware.RequireAnyRole(domain.RoleAdmin, domain.RoleAuthor) // admin or author

	api := e.Group("/api")

	// ── Auth ──────────────────────────────────────────────────────────────
	a := api.Group("/auth")
	// Rate-limit login: 5 attempts per minute per IP (burst of 5)
	loginRateLimiter := echomw.RateLimiterWithConfig(echomw.RateLimiterConfig{
		Store: echomw.NewRateLimiterMemoryStoreWithConfig(
			echomw.RateLimiterMemoryStoreConfig{
				Rate:      rate.Every(loginRateInterval),
				Burst:     loginRateBurst,
				ExpiresIn: loginRateExpiry,
			},
		),
	})
	// Rate-limit write operations: 30 requests per minute per IP (burst of 10)
	writeRateLimiter := echomw.RateLimiterWithConfig(echomw.RateLimiterConfig{
		Store: echomw.NewRateLimiterMemoryStoreWithConfig(
			echomw.RateLimiterMemoryStoreConfig{
				Rate:      rate.Every(writeRateInterval),
				Burst:     writeRateBurst,
				ExpiresIn: writeRateExpiry,
			},
		),
	})
	a.POST("/login", authH.Login, loginRateLimiter)
	a.POST("/logout", authH.Logout)
	a.GET("/me", authH.Me, requireAuth) // any authenticated user

	// ── Articles ─────────────────────────────────────────────────────────────
	// GET (public)    — no auth required; List returns published articles only
	// POST/PUT/DELETE — admin or author;
	//   admin can edit any article, author can only edit their own (enforced in service)
	art := api.Group("/articles")
	art.GET("/admin", articleH.ListAdmin, requireAuth, requireContentRole)
	art.GET("", articleH.List)
	art.GET("/:slug", articleH.GetBySlug)
	art.POST("", articleH.Create, requireAuth, requireContentRole, writeRateLimiter)
	art.PUT("/:slug", articleH.Update, requireAuth, requireContentRole, writeRateLimiter)
	art.DELETE("/:slug", articleH.Delete, requireAuth, requireContentRole, writeRateLimiter)
	art.PATCH("/:slug/series", seriesH.AssignArticle, requireAuth, requireContentRole, writeRateLimiter)

	// ── Series ────────────────────────────────────────────────────────────
	ser := api.Group("/series")
	ser.GET("", seriesH.List)
	ser.GET("/:slug", seriesH.GetBySlug)
	ser.POST("", seriesH.Create, requireAuth, requireAdmin, writeRateLimiter)
	ser.PUT("/:slug", seriesH.Update, requireAuth, requireAdmin, writeRateLimiter)
	ser.DELETE("/:slug", seriesH.Delete, requireAuth, requireAdmin, writeRateLimiter)

	// ── Projects ──────────────────────────────────────────────────────────
	// Same rules as Articles
	proj := api.Group("/projects")
	proj.GET("", projectH.List)
	proj.GET("/:name", projectH.GetByName)
	proj.POST("", projectH.Create, requireAuth, requireContentRole, writeRateLimiter)
	proj.PUT("/:name", projectH.Update, requireAuth, requireContentRole, writeRateLimiter)
	proj.DELETE("/:name", projectH.Delete, requireAuth, requireContentRole, writeRateLimiter)

	// ── Users ─────────────────────────────────────────────────────────────
	// Admin only — list, create, update, delete users
	u := api.Group("/users", requireAuth, requireAdmin)
	u.GET("", authH.ListUsers)
	u.POST("", authH.CreateUser)
	u.PUT("/:id", authH.UpdateUser)
	u.DELETE("/:id", authH.DeleteUser)

	return e
}
