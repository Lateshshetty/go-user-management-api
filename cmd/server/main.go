package main

import (
	"database/sql"
	"log"

	"github.com/gofiber/fiber/v2"
	_ "github.com/lib/pq"
	"go.uber.org/zap"

	"go-user-management-api/config"
	"go-user-management-api/internal/handler"
	"go-user-management-api/internal/logger"
	"go-user-management-api/internal/middleware"
	"go-user-management-api/internal/repository"
	"go-user-management-api/internal/routes"
	"go-user-management-api/internal/service"
)

func main() {
	cfg := config.Load()

	appLogger, err := logger.New()
	if err != nil {
		log.Fatalf("failed to create logger: %v", err)
	}
	defer appLogger.Sync()

	db, err := sql.Open("postgres", cfg.Database)
	if err != nil {
		appLogger.Fatal("failed to open database", zap.Error(err))
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		appLogger.Fatal("failed to connect to database", zap.Error(err))
	}

	userRepo := repository.NewUserRepository(db)
	userService := service.NewUserService(userRepo)
	userHandler := handler.NewUserHandler(userService, appLogger)

	app := fiber.New(fiber.Config{
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			appLogger.Error("unhandled error", zap.Error(err))
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": "internal server error",
			})
		},
	})

	app.Use(middleware.RequestID())
	app.Use(middleware.RequestLogger(appLogger))

	routes.Register(app, userHandler)

	appLogger.Info("server started", zap.String("port", cfg.AppPort))
	if err := app.Listen(":" + cfg.AppPort); err != nil {
		appLogger.Fatal("server stopped", zap.Error(err))
	}
}
