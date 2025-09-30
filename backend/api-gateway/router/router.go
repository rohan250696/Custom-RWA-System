package router

import (
	"github.com/gin-gonic/gin"
	"github.com/rohanranjan/custom-rwa-system/api-gateway/handlers"
	"github.com/rohanranjan/custom-rwa-system/api-gateway/middleware"
	"github.com/rohanranjan/custom-rwa-system/config"
)

// SetupRouter configures all routes
func SetupRouter(
	cfg *config.Config,
	authHandler *handlers.AuthHandler,
	assetHandler *handlers.AssetHandler,
	transactionHandler *handlers.TransactionHandler,
) *gin.Engine {
	// Set Gin mode
	if cfg.Server.Environment == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.Default()

	// Global middleware
	router.Use(middleware.CORSMiddleware(cfg.CORS.AllowedOrigins))

	// Rate limiting
	rateLimiter := middleware.NewRateLimiter(cfg.RateLimit.Requests, cfg.RateLimit.Duration)
	router.Use(rateLimiter.RateLimitMiddleware())

	// Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "healthy"})
	})

	// API v1
	v1 := router.Group("/api/v1")
	{
		// Public routes
		auth := v1.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
		}

		// Protected routes
		protected := v1.Group("")
		protected.Use(middleware.AuthMiddleware(cfg.JWT.Secret))
		{
			// User profile
			protected.GET("/profile", authHandler.GetProfile)
			protected.PUT("/profile", authHandler.UpdateProfile)

			// Assets
			assets := protected.Group("/assets")
			{
				assets.POST("", assetHandler.CreateAsset)
				assets.GET("/:id", assetHandler.GetAsset)
				assets.GET("", assetHandler.ListUserAssets)
			}

			// Transactions
			transactions := protected.Group("/transactions")
			{
				transactions.POST("/tokenize", transactionHandler.TokenizeAsset)
				transactions.POST("/transfer", transactionHandler.TransferToken)
				transactions.GET("/balance", transactionHandler.GetBalance)
			}

			// Admin routes (simplified - in production, add admin role check)
			admin := protected.Group("/admin")
			{
				admin.POST("/assets/approve", assetHandler.ApproveAsset)
				admin.POST("/assets/reject", assetHandler.RejectAsset)
			}
		}
	}

	return router
}
