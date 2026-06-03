package main

import (
	"log"

	"github.com/gofiber/fiber/v2"
	"mitra-bengkel/internal/config"
	"mitra-bengkel/internal/middleware"
	"mitra-bengkel/internal/router"
)

func main() {
	config.Load()
	config.ConnectDatabase()

	app := fiber.New(fiber.Config{
		ErrorHandler: middleware.ErrorHandler,
	})

	router.Setup(app)

	addr := ":" + config.App.AppPort
	log.Printf("[server] listening osn %s", addr)
	if err := app.Listen(addr); err != nil {
		log.Fatalf("[server] gagal start: %v", err)
	}
}
