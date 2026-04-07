package routes

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"github.com/rs/zerolog"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"github.com/yourorg/go-boilerplate/internal/auth"
	"github.com/yourorg/go-boilerplate/internal/config"
	"github.com/yourorg/go-boilerplate/internal/handlers"
	"github.com/yourorg/go-boilerplate/internal/middleware"
	"github.com/yourorg/go-boilerplate/internal/models"
	"github.com/yourorg/go-boilerplate/internal/repository"
	"github.com/yourorg/go-boilerplate/pkg/response"
	"github.com/yourorg/go-boilerplate/pkg/validator"
	"gorm.io/gorm"
)

// Setup wires all routes onto the Gin engine.
func Setup(
	engine *gin.Engine,
	cfg *config.Config,
	db *gorm.DB,
	rdb *redis.Client,
	log zerolog.Logger,
) {
	// ── Shared dependencies ───────────────────────────────────────────────────
	validate := validator.New()

	userRepo := repository.NewUserRepository(db)
	authSvc := auth.NewService(cfg.JWT, rdb)

	authHandler := handlers.NewAuthHandler(userRepo, authSvc, validate)
	userHandler := handlers.NewUserHandler(userRepo, validate)

	// ── Global middleware ─────────────────────────────────────────────────────
	engine.Use(
		middleware.RequestID(),
		middleware.Recovery(log),
		middleware.Logger(log),
		middleware.CORS(cfg.CORS),
	)

	// ── Health check ──────────────────────────────────────────────────────────
	engine.GET("/health", func(c *gin.Context) {
		response.Success(c, http.StatusOK, "healthy", gin.H{
			"status": "ok",
			"env":    cfg.Env,
		})
	})

	// ── Swagger docs ──────────────────────────────────────────────────────────
	engine.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// ── API v1 ────────────────────────────────────────────────────────────────
	v1 := engine.Group("/api/v1")

	// Public auth routes (rate-limited)
	authRoutes := v1.Group("/auth")
	authRoutes.Use(middleware.RateLimiter(rdb, 20, time.Minute))
	{
		authRoutes.POST("/register", authHandler.Register)
		authRoutes.POST("/login", authHandler.Login)
		authRoutes.POST("/refresh", authHandler.Refresh)
	}

	// Protected auth routes
	authProtected := v1.Group("/auth")
	authProtected.Use(middleware.Authenticate(authSvc))
	{
		authProtected.POST("/logout", authHandler.Logout)
		authProtected.GET("/me", authHandler.Me)
	}

	// Protected user routes (self)
	userRoutes := v1.Group("/users")
	userRoutes.Use(middleware.Authenticate(authSvc))
	{
		userRoutes.PUT("/me", userHandler.UpdateProfile)
	}

	// Admin-only user routes
	adminRoutes := v1.Group("/users")
	adminRoutes.Use(
		middleware.Authenticate(authSvc),
		middleware.RequireRole(models.RoleAdmin),
	)
	{
		adminRoutes.GET("", userHandler.ListUsers)
		adminRoutes.GET("/:id", userHandler.GetUser)
		adminRoutes.DELETE("/:id", userHandler.DeleteUser)
	}

	// ── 404 / 405 ────────────────────────────────────────────────────────────
	engine.NoRoute(func(c *gin.Context) {
		response.Error(c, http.StatusNotFound, "route not found", nil)
	})
	engine.NoMethod(func(c *gin.Context) {
		response.Error(c, http.StatusMethodNotAllowed, "method not allowed", nil)
	})
}
