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

// NewRouter wires all routes onto a new Echo instance and returns it.
func NewRouter(
	authSvc port.AuthService,
	articleSvc port.ArticleService,
	projectSvc port.ProjectService,
	corsOrigin string,
) *echo.Echo {
	e := echo.New()
	e.HideBanner = true

	e.Use(echomw.Logger())
	e.Use(echomw.Recover())
	// Security headers: X-Content-Type-Options, X-Frame-Options, HSTS, etc.
	e.Use(echomw.SecureWithConfig(echomw.SecureConfig{
		XSSProtection:         "1; mode=block",
		ContentTypeNosniff:    "nosniff",
		XFrameOptions:         "DENY",
		HSTSMaxAge:            31536000,
		HSTSPreloadEnabled:    true,
		ContentSecurityPolicy: "",
		ReferrerPolicy:        "strict-origin-when-cross-origin",
	}))
	// Prevent large-body DoS
	e.Use(echomw.BodyLimit("1MB"))
	e.Use(echomw.CORSWithConfig(echomw.CORSConfig{
		AllowOrigins:     []string{corsOrigin},
		AllowMethods:     []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodOptions},
		AllowHeaders:     []string{echo.HeaderContentType, echo.HeaderAccept},
		AllowCredentials: true,
	}))

	authH := NewAuthHandler(authSvc)
	articleH := NewArticleHandler(articleSvc)
	projectH := NewProjectHandler(projectSvc)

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
				Rate:      rate.Every(12 * time.Second), // 5 req/min
				Burst:     5,
				ExpiresIn: 3 * time.Minute,
			},
		),
	})
	a.POST("/login", authH.Login, loginRateLimiter)
	a.POST("/logout", authH.Logout)
	a.GET("/me", authH.Me, requireAuth) // any authenticated user

	// ── Articles ──────────────────────────────────────────────────────────
	// GET (public)    — no auth required
	// POST/PUT/DELETE — admin or author;
	//   admin can edit any article, author can only edit their own (enforced in service)
	art := api.Group("/articles")
	art.GET("", articleH.List)
	art.GET("/:slug", articleH.GetBySlug)
	art.POST("", articleH.Create, requireAuth, requireContentRole)
	art.PUT("/:slug", articleH.Update, requireAuth, requireContentRole)
	art.DELETE("/:slug", articleH.Delete, requireAuth, requireContentRole)

	// ── Projects ──────────────────────────────────────────────────────────
	// Same rules as Articles
	proj := api.Group("/projects")
	proj.GET("", projectH.List)
	proj.GET("/:name", projectH.GetByName)
	proj.POST("", projectH.Create, requireAuth, requireContentRole)
	proj.PUT("/:name", projectH.Update, requireAuth, requireContentRole)
	proj.DELETE("/:name", projectH.Delete, requireAuth, requireContentRole)

	// ── Users ─────────────────────────────────────────────────────────────
	// Admin only — list, create, update, delete users
	u := api.Group("/users", requireAuth, requireAdmin)
	u.GET("", authH.ListUsers)
	u.POST("", authH.CreateUser)
	u.PUT("/:id", authH.UpdateUser)
	u.DELETE("/:id", authH.DeleteUser)

	return e
}
