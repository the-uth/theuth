package main

import (
	"log"

	"backend/config"
	"backend/database"
	"backend/handlers"
	"backend/routes"
	"backend/services"

	"github.com/gofiber/fiber/v2"
	"github.com/robfig/cron/v3"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load configuration: %v", err)
	}

	db, err := database.Connect(cfg.DatabasePath)
	if err != nil {
		log.Fatalf("connect database: %v", err)
	}
	log.Printf("connected to database at %s", cfg.DatabasePath)
	log.Printf("gemini api key: %d", cfg.GeminiAPIKey)
	scraper := services.NewScraper(cfg.FetchTimeout)
	ai := services.NewGeminiClient(cfg.GeminiAPIKey, cfg.GeminiModel, cfg.AITimeout)
	monitor := services.NewMonitor(db, scraper, ai)

	if err := monitor.RecoverInterruptedChanges(); err != nil {
		log.Fatalf("recover interrupted changes: %v", err)
	}
	scheduler := cron.New()
	if _, err := scheduler.AddFunc("@every 1m", monitor.RunOnce); err != nil {
		log.Fatalf("schedule monitor: %v", err)
	}
	scheduler.Start()
	defer scheduler.Stop()

	app := fiber.New(fiber.Config{AppName: "Website Change Tracker"})
	routes.Register(app, handlers.New(db, scraper, ai))
	log.Printf("server listening on :%s", cfg.Port)
	if err := app.Listen(":" + cfg.Port); err != nil {
		log.Fatalf("start server: %v", err)
	}

}
