package main

import (
	"log"

	"github.com/gofiber/fiber/v2"
	"mitra-bengkel/internal/config"
	_ "mitra-bengkel/internal/docs"
	"mitra-bengkel/internal/middleware"
	"mitra-bengkel/internal/router"
)

// @title           Mitra Bengkel - Auth Service API
// @version         1.0.0
// @description     Dokumentasi API untuk service autentikasi Mitra Bengkel.
// @description     Endpoint yang ditandai dengan ikon gembok membutuhkan header Authorization: Bearer <access_token>.
//
// @host            localhost:8082
// @BasePath        /
//
// @securityDefinitions.apikey BearerAuth
// @in                         header
// @name                       Authorization
// @description                Masukkan token dengan format: Bearer <access_token>
func main() {
	config.Load()
	config.InitLogger()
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
