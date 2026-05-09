package main

import (
	"log"
	"strings"

	"ats-freelance-backend/config"
	"ats-freelance-backend/model"
	"ats-freelance-backend/repository"
	"ats-freelance-backend/router"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
)

func main() {
	app := fiber.New()
	app.Use(logger.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins: strings.Join(config.GetAllowedOrigins(), ","),
		AllowMethods: "GET,POST,PUT,DELETE,OPTIONS",
		AllowHeaders: "Content-Type, Authorization",
	}))

	config.InitDB()
	if db := config.GetDB(); db != nil {
		if err := db.AutoMigrate(&model.Freelancer{}, &model.Klien{}, &model.Proyek{}, &model.Pembayaran{}); err != nil {
			log.Fatalf("auto migrate gagal: %v", err)
		}
		if err := repository.SeedDemoData(); err != nil {
			log.Fatalf("seed data gagal: %v", err)
		}
	}

	router.SetupRoutes(app)
	log.Fatal(app.Listen(":" + config.GetPort()))
}
