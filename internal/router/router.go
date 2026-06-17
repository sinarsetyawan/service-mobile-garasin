package router

import (
	"mitra-bengkel/internal/controller"
	"mitra-bengkel/internal/middleware"
	"mitra-bengkel/internal/repository"
	"mitra-bengkel/internal/service"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/swagger"
)

func Setup(app *fiber.App) {
	app.Get("/swagger/*", swagger.HandlerDefault)

	pelangganRepo := repository.NewPelangganRepository()
	perusahaanRepo := repository.NewPerusahaanRepository()
	ppRepo := repository.NewPelangganPerusahaanRepository()

	loginAttemptService := service.NewLoginAttemptService()
	authService := service.NewAuthService(pelangganRepo, perusahaanRepo, ppRepo, loginAttemptService)
	googleService := service.NewGoogleOAuthService(pelangganRepo, ppRepo)

	authController := controller.NewAuthController(authService, googleService)

	app.Use(middleware.JwtAuth())

	api := app.Group("/api")
	authGroup := api.Group("/auth")

	authGroup.Post("/login", authController.Login)
	authGroup.Post("/register", authController.Register)
	authGroup.Post("/google-auth", authController.GoogleAuth)
	authGroup.Post("/refresh", authController.RefreshToken)

	authGroup.Get("/profile", middleware.JwtRequired(), authController.GetProfile)
	authGroup.Put("/profile", middleware.JwtRequired(), authController.UpdateProfile)
	authGroup.Post("/logout", middleware.JwtRequired(), authController.Logout)
}
