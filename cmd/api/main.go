package main

import (
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"
	"github.com/priyanshu334/netflix-api/internal/auth"
	catalog "github.com/priyanshu334/netflix-api/internal/catelog"
	"github.com/priyanshu334/netflix-api/internal/common/config"
	"github.com/priyanshu334/netflix-api/internal/common/db"
	"github.com/priyanshu334/netflix-api/internal/common/logger"
	"github.com/priyanshu334/netflix-api/internal/common/metrics"
	"github.com/priyanshu334/netflix-api/internal/common/middleware"
	"github.com/priyanshu334/netflix-api/internal/watch"
)

func main() {
	_ = godotenv.Load()
	cfg := config.Load()
	logger.Init(cfg.AppEnv)
	defer logger.Log.Sync()
	database := db.Connect(
		cfg.DBHost,
		cfg.DBPort,
		cfg.DBUser,
		cfg.DBPass,
		cfg.DBName,
	)
	database.AutoMigrate(
		&auth.User{},
		&catalog.Movie{},
		&catalog.Series{},
		&catalog.Season{},
		&catalog.Episode{},
		&watch.WatchHistory{},
	)

	authRepo := auth.NewRepository(database)
	authService := auth.NewService(authRepo)
	authHandler := auth.NewHandler(authService)

	app := fiber.New()

	app.Use(middleware.RequestID())
	app.Use(middleware.Recovery())
	metrics.Init()
	app.Use(metrics.Middleware())

	api := app.Group("/api")
	api.Post("/auth/register", authHandler.Register)
	api.Post("/auth/login", authHandler.Login)
	protected := api.Group("/", middleware.JWTAuth())

	protected.Get("/me", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"user_id": c.Locals("user_id"),
			"role":    c.Locals("role"),
		})
	})

	// Admin only
	admin := protected.Group("/admin", middleware.RequireRole("admin"))
	admin.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"admin": "ok"})
	})
	catalogRepo := catalog.NewRepository(database)
	catalogService := catalog.NewService(catalogRepo)
	catalogHandler := catalog.NewHandler(catalogService)

	api.Get("/movies", catalogHandler.ListMovies)

	// Public
	api.Get("/series", catalogHandler.ListSeries)

	// Admin
	admin.Post("/series", catalogHandler.AddSeries)
	admin.Post("/series/:seriesId/seasons", catalogHandler.AddSeason)
	admin.Post("/seasons/:seasonId/episodes", catalogHandler.AddEpisode)

	watchRepo := watch.NewRepository(database)
	watchService := watch.NewService(watchRepo)
	watchHandler := watch.NewHandler(watchService)

	protected.Post("/watch", watchHandler.UpdateProgress)
	protected.Get("/profiles/:profileId/continue", watchHandler.ContinueWatching)

	// Admin only
	admin.Post("/movies", catalogHandler.AddMovie)
	app.Get("/health", func(c *fiber.Ctx) error {
		sqlDB, _ := database.DB()
		if err := sqlDB.Ping(); err != nil {
			return c.Status(500).JSON(fiber.Map{
				"status": "db down",
			})
		}
		return c.JSON(fiber.Map{
			"status": "ok",
			"db":     "up",
		})
	})

	log.Fatal(app.Listen(":" + cfg.AppPort))

}
