package main

import (
	"log"
	"os"

	"liveness-backend/internal/config"
	"liveness-backend/internal/database"
	"liveness-backend/internal/handlers"
	"liveness-backend/internal/middleware"
	"liveness-backend/internal/services"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/gofiber/websocket/v2"
	"github.com/joho/godotenv"
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	// Load configuration
	cfg := config.Load()

	// Initialize database
	db, err := database.Initialize(cfg.DatabasePath)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()

	// Run migrations
	if err := database.RunMigrations(db); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	// Initialize services
	authService := services.NewAuthService(cfg.JWTSecret)
	userService := services.NewUserService(db)
	detectionService := services.NewDetectionService(db)

	// Initialize handlers
	authHandler := handlers.NewAuthHandler(authService, userService)
	detectionHandler := handlers.NewDetectionHandler(detectionService, authService)

	// Create Fiber app
	app := fiber.New(fiber.Config{
		AppName:      "Liveness Detection API",
		ServerHeader: "Fiber",
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			code := fiber.StatusInternalServerError
			if e, ok := err.(*fiber.Error); ok {
				code = e.Code
			}
			return c.Status(code).JSON(fiber.Map{
				"error": err.Error(),
			})
		},
	})

	// Middleware
	app.Use(recover.New())
	app.Use(logger.New(logger.Config{
		Format: "[${time}] ${status} - ${method} ${path}\n",
	}))
	app.Use(cors.New(cors.Config{
		AllowOrigins:     cfg.CORSOrigin,
		AllowMethods:     "GET,POST,PUT,DELETE,OPTIONS",
		AllowHeaders:     "Origin,Content-Type,Accept,Authorization",
		AllowCredentials: true,
	}))

	// Health check
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status":  "ok",
			"service": "liveness-detection-api",
		})
	})

	// API routes
	api := app.Group("/api/v1")

	// Auth routes
	auth := api.Group("/auth")
	auth.Post("/register", authHandler.Register)
	auth.Post("/login", authHandler.Login)
	auth.Get("/me", middleware.AuthMiddleware(cfg.JWTSecret), authHandler.GetMe)

	// Detection routes
	detection := api.Group("/detection", middleware.AuthMiddleware(cfg.JWTSecret))
	detection.Get("/sessions", detectionHandler.GetSessions)
	detection.Get("/sessions/:id", detectionHandler.GetSession)
	detection.Get("/sessions/:id/logs", detectionHandler.GetSessionLogs)

	// WebSocket route for real-time detection
	app.Get("/ws/detect", middleware.AuthWebSocketMiddleware(cfg.JWTSecret), websocket.New(detectionHandler.HandleWebSocket))

	// Start server
	port := cfg.Port
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on port %s", port)
	if err := app.Listen(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

