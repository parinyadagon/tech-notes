package handler

import (
	"net/http"
	"time"

	"github.com/labstack/echo/v4"
	echomw "github.com/labstack/echo/v4/middleware"
	"go.uber.org/zap"
	"golang.org/x/time/rate"

	"tech-notes/internal/adapters/driving/http/middleware"
	"tech-notes/internal/core/domain"
	"tech-notes/internal/core/port"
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
	articleJobSvc port.ArticleJobService,
	projectSvc port.ProjectService,
	seriesSvc port.SeriesService,
	aiConfigSvc port.AIConfigService,
	corsOrigin string,
	env string,
	articleViewSalt string,
	log *zap.Logger,
	healthChecks HealthChecks,
	articleConfigServiceToken string,
) *echo.Echo {
	e := echo.New()
	e.HideBanner = true
	e.Use(middleware.RequestLogger(log, env))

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

	authH := NewAuthHandler(authSvc, log)
	healthH := NewHealthHandler(healthChecks)
	articleH := NewArticleHandler(articleSvc, log, articleViewSalt)
	articleJobH := NewArticleJobHandler(articleJobSvc, log)
	projectH := NewProjectHandler(projectSvc, log)
	seriesH := NewSeriesHandler(seriesSvc, log)
	aiConfigH := NewAIConfigHandler(aiConfigSvc)

	// Middleware factories
	requireAuth := middleware.RequireAuth(authSvc)
	requireAdmin := middleware.RequireAnyRole(domain.RoleAdmin)
	requireContentRole := middleware.RequireAnyRole(domain.RoleAdmin, domain.RoleAuthor) // admin or author

	api := e.Group("/api")
	api.GET("/health", healthH.Get)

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
	art.GET("/secure", articleH.ListSecure, requireAuth, requireContentRole)
	art.GET("/secure/:slug", articleH.GetSecureBySlug, requireAuth, requireContentRole)
	art.GET("", articleH.List)
	art.GET("/:slug", articleH.GetBySlug)
	art.POST("/:slug/views", articleH.RecordView)
	art.POST("", articleH.Create, requireAuth, requireContentRole, writeRateLimiter)
	art.PUT("/:slug", articleH.Update, requireAuth, requireContentRole, writeRateLimiter)
	art.DELETE("/:slug", articleH.Delete, requireAuth, requireContentRole, writeRateLimiter)
	art.PATCH("/:slug/series", seriesH.AssignArticle, requireAuth, requireContentRole, writeRateLimiter)

	jobs := api.Group("/article-jobs", requireAuth, requireContentRole)
	jobs.GET("", articleJobH.List)
	jobs.POST("", articleJobH.Create, writeRateLimiter)
	jobs.POST("/suggestions", articleJobH.SuggestBriefs, writeRateLimiter)
	jobs.GET("/by-article/:slug", articleJobH.GetByArticleSlug)
	jobs.POST("/:job_id/cancel", articleJobH.Cancel, writeRateLimiter)
	jobs.GET("/:job_id", articleJobH.Get)
	jobs.GET("/:job_id/events", articleJobH.Events)

	// ── Series ────────────────────────────────────────────────────────────
	ser := api.Group("/series")
	ser.GET("/secure", seriesH.ListSecure, requireAuth, requireContentRole)
	ser.GET("/secure/:slug", seriesH.GetSecureBySlug, requireAuth, requireContentRole)
	ser.GET("", seriesH.List)
	ser.GET("/:slug", seriesH.GetBySlug)
	ser.POST("", seriesH.Create, requireAuth, requireAdmin, writeRateLimiter)
	ser.PUT("/:slug", seriesH.Update, requireAuth, requireAdmin, writeRateLimiter)
	ser.DELETE("/:slug", seriesH.Delete, requireAuth, requireAdmin, writeRateLimiter)
	ser.POST("/:slug/articles/batch", seriesH.BatchAssignArticles, requireAuth, requireContentRole, writeRateLimiter)

	// ── Projects ──────────────────────────────────────────────────────────
	// Same rules as Articles
	proj := api.Group("/projects")
	proj.GET("", projectH.List)
	proj.GET("/secure", projectH.ListSecure, requireAuth, requireContentRole)
	proj.GET("/secure/:slug", projectH.GetSecureBySlug, requireAuth, requireContentRole)
	proj.GET("/:slug", projectH.GetBySlug)
	proj.POST("", projectH.Create, requireAuth, requireContentRole, writeRateLimiter)
	proj.PUT("/:slug", projectH.Update, requireAuth, requireContentRole, writeRateLimiter)
	proj.DELETE("/:slug", projectH.Delete, requireAuth, requireContentRole, writeRateLimiter)

	// ── Users ─────────────────────────────────────────────────────────────
	// Admin only — list, create, update, delete users
	u := api.Group("/users", requireAuth, requireAdmin)
	u.GET("", authH.ListUsers)
	u.POST("", authH.CreateUser)
	u.PUT("/:id", authH.UpdateUser)
	u.DELETE("/:id", authH.DeleteUser)

	if aiConfigSvc != nil {
		ai := api.Group("/ai-config", requireAuth, requireAdmin)
		ai.GET("/credentials", aiConfigH.ListCredentials)
		ai.POST("/credential-tests", aiConfigH.TestCredential, writeRateLimiter)
		ai.POST("/credentials", aiConfigH.CreateCredential, writeRateLimiter)
		ai.PUT("/credentials/:id", aiConfigH.UpdateCredentialName, writeRateLimiter)
		ai.POST("/credentials/:id/replacement-tests", aiConfigH.TestCredentialReplacement, writeRateLimiter)
		ai.POST("/credentials/:id/tests", aiConfigH.TestStoredCredential, writeRateLimiter)
		ai.POST("/credentials/:id/replace", aiConfigH.ReplaceCredential, writeRateLimiter)
		ai.GET("/agents", aiConfigH.ListAgents)
		ai.POST("/agents/:agent_id/tests", aiConfigH.TestAgent, writeRateLimiter)
		ai.PUT("/agents/:agent_id", aiConfigH.SaveAgent, writeRateLimiter)

		internal := e.Group("/internal/article-generator", RequireArticleConfigServiceToken(articleConfigServiceToken))
		internal.GET("/llm-config", aiConfigH.RuntimeConfig)
		internal.GET("/config-tests/:test_id", aiConfigH.TestCandidate)
	}

	return e
}
