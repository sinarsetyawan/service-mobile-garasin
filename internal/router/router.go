package router

import (
	"mitra-bengkel/internal/config"
	"mitra-bengkel/internal/controller"
	"mitra-bengkel/internal/middleware"
	"mitra-bengkel/internal/repository"
	"mitra-bengkel/internal/service"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/swagger"
)

func Setup(app *fiber.App) {
	// Log every request/response (must be the first middleware so it wraps all).
	app.Use(middleware.RequestLogger())

	app.Get("/swagger/*", swagger.HandlerDefault)

	pelangganRepo := repository.NewPelangganRepository()
	perusahaanRepo := repository.NewPerusahaanRepository()
	ppRepo := repository.NewPelangganPerusahaanRepository()
	cabangRepo := repository.NewCabangRepository()
	bookingRepo := repository.NewBookingRepository()
	bookingLayananRepo := repository.NewBookingServiceLayananRepository()
	kuotaRepo := repository.NewKuotaAntrianRepository()
	antrianRepo := repository.NewAntrianRepository()
	transaksiRepo := repository.NewTransaksiRepository()
	penjualanRepo := repository.NewPenjualanRepository()
	reminderRepo := repository.NewReminderRepository()
	promoRepo := repository.NewPromoRepository()
	operasionalRepo := repository.NewOperasionalRepository()
	operasionalKhususRepo := repository.NewOperasionalKhususRepository()
	notificationRepo := repository.NewNotificationRepository()
	feedbackRepo := repository.NewFeedbackRepository()
	layananRepo := repository.NewLayananRepository()
	nomorTransaksiRepo := repository.NewNomorTransaksiRepository()
	kendaraanRepo := repository.NewKendaraanRepository()
	mekanikRepo := repository.NewMekanikRepository()

	loginAttemptService := service.NewLoginAttemptService()
	otpAttemptService := service.NewOtpAttemptService()
	emailService := service.NewEmailService(config.App.ResendAPIKey, config.App.ResendFrom)
	authService := service.NewAuthService(pelangganRepo, perusahaanRepo, ppRepo, loginAttemptService, otpAttemptService, emailService)
	googleService := service.NewGoogleOAuthService(pelangganRepo, ppRepo)
	bookingService := service.NewBookingService(bookingRepo, bookingLayananRepo, kuotaRepo, cabangRepo, pelangganRepo, ppRepo, antrianRepo, operasionalRepo, operasionalKhususRepo, layananRepo, nomorTransaksiRepo)
	queueEstimationService := service.NewQueueEstimationService(antrianRepo, bookingLayananRepo, mekanikRepo, operasionalRepo)
	antrianService := service.NewAntrianService(antrianRepo, cabangRepo, pelangganRepo, ppRepo, bookingLayananRepo, queueEstimationService)
	transaksiService := service.NewTransaksiService(transaksiRepo, pelangganRepo, ppRepo)
	penjualanService := service.NewPenjualanService(penjualanRepo, pelangganRepo, ppRepo)
	reminderService := service.NewReminderService(reminderRepo, pelangganRepo, ppRepo)
	promoService := service.NewPromoService(promoRepo, cabangRepo, pelangganRepo, ppRepo)
	notificationService := service.NewNotificationService(notificationRepo, pelangganRepo)
	feedbackService := service.NewFeedbackService(feedbackRepo, transaksiRepo, pelangganRepo, ppRepo)
	vehicleService := service.NewVehicleService(kendaraanRepo, pelangganRepo, ppRepo)

	authController := controller.NewAuthController(authService, googleService)
	bookingController := controller.NewBookingController(bookingService)
	antrianController := controller.NewAntrianController(antrianService)
	transaksiController := controller.NewTransaksiController(transaksiService)
	penjualanController := controller.NewPenjualanController(penjualanService)
	reminderController := controller.NewReminderController(reminderService)
	promoController := controller.NewPromoController(promoService)
	notificationController := controller.NewNotificationController(notificationService)
	feedbackController := controller.NewFeedbackController(feedbackService)
	vehicleController := controller.NewVehicleController(vehicleService)

	app.Use(middleware.JwtAuth())

	api := app.Group("/api")
	authGroup := api.Group("/auth")

	authGroup.Post("/login", authController.Login)
	authGroup.Post("/register", authController.Register)
	authGroup.Post("/google-auth", authController.GoogleAuth)
	authGroup.Post("/refresh", authController.RefreshToken)
	authGroup.Post("/forgot-password", authController.ForgotPassword)
	authGroup.Post("/reset-password", authController.ResetPassword)

	authGroup.Get("/profile", middleware.JwtRequired(), authController.GetProfile)
	authGroup.Put("/profile", middleware.JwtRequired(), authController.UpdateProfile)
	authGroup.Post("/logout", middleware.JwtRequired(), authController.Logout)
	authGroup.Post("/select-perusahaan", middleware.JwtRequired(), authController.SelectPerusahaan)

	bookingGroup := api.Group("/booking", middleware.JwtRequired())
	bookingGroup.Get("/bengkel", bookingController.ListBengkel)
	bookingGroup.Get("/bengkel/nearby", bookingController.ListBengkelNearby)
	bookingGroup.Get("/bengkel/:id/layanan", bookingController.ListPublishedLayanan)
	bookingGroup.Get("/bengkel/:id/operasional", bookingController.GetOperasionalBengkel)
	bookingGroup.Get("/bengkel/:id/operasional-khusus", bookingController.GetOperasionalKhususBengkel)
	bookingGroup.Get("/", bookingController.ListBookings)
	bookingGroup.Post("/", bookingController.CreateBooking)
	bookingGroup.Post("/:id/cancel", bookingController.CancelBooking)
	bookingGroup.Post("/:id/checkin", bookingController.CheckinBooking)

	antrianGroup := api.Group("/antrian", middleware.JwtRequired())
	antrianGroup.Get("/current", antrianController.GetCurrentAntrian)
	antrianGroup.Get("/history", antrianController.GetAntrianHistory)
	antrianGroup.Post("/", antrianController.CreateAntrian)

	transaksiGroup := api.Group("/transaksi", middleware.JwtRequired())
	transaksiGroup.Get("/", transaksiController.ListTransaksi)
	transaksiGroup.Get("/:id", transaksiController.GetTransaksiByID)

	penjualanGroup := api.Group("/penjualan", middleware.JwtRequired())
	penjualanGroup.Get("/", penjualanController.ListPenjualan)

	promoGroup := api.Group("/promo", middleware.JwtRequired())
	promoGroup.Get("/", promoController.ListPromo)

	feedbackGroup := api.Group("/feedback", middleware.JwtRequired())
	feedbackGroup.Post("/", feedbackController.SubmitFeedback)
	feedbackGroup.Get("/exists", feedbackController.FeedbackExists)
	feedbackGroup.Get("/:transaksiId", feedbackController.GetFeedback)

	reminderGroup := api.Group("/reminder", middleware.JwtRequired())
	reminderGroup.Get("/", reminderController.ListReminders)
	reminderGroup.Post("/:id/done", reminderController.MarkDone)
	reminderGroup.Post("/:id/dismiss", reminderController.Dismiss)

	kendaraanGroup := api.Group("/kendaraan", middleware.JwtRequired())
	kendaraanGroup.Get("/", vehicleController.ListMyVehicles)

	notificationGroup := api.Group("/notification", middleware.JwtRequired())
	notificationGroup.Get("/", notificationController.List)
	notificationGroup.Get("/unread-count", notificationController.UnreadCount)
	notificationGroup.Put("/:id/read", notificationController.MarkRead)
	notificationGroup.Post("/device-token", notificationController.RegisterDeviceToken)
	notificationGroup.Delete("/device-token", notificationController.ClearDeviceToken)
}
