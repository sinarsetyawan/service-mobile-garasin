package middleware

import (
	"errors"
	"log"

	"github.com/gofiber/fiber/v2"
	"mitra-bengkel/internal/dto/response"
	"mitra-bengkel/internal/exception"
)

func ErrorHandler(c *fiber.Ctx, err error) error {
	var bizErr *exception.BusinessException
	var notFoundErr *exception.ResourceNotFoundException
	var fiberErr *fiber.Error

	switch {
	case errors.As(err, &bizErr):
		log.Printf("[business] %s", bizErr.Message)
		return c.Status(fiber.StatusBadRequest).
			JSON(response.Error("Kesalahan bisnis", bizErr.Message))

	case errors.As(err, &notFoundErr):
		log.Printf("[not_found] %s", notFoundErr.Message)
		return c.Status(fiber.StatusNotFound).
			JSON(response.Error("Data tidak ditemukan", notFoundErr.Message))

	case errors.As(err, &fiberErr):
		return c.Status(fiberErr.Code).
			JSON(response.Error("Error", fiberErr.Message))

	default:
		log.Printf("[error] %v", err)
		return c.Status(fiber.StatusInternalServerError).
			JSON(response.Error("Terjadi kesalahan sistem", err.Error()))
	}
}
