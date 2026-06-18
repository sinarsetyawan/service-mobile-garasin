package middleware

import (
	"encoding/json"
	"log/slog"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
)

// maxBodyLog caps how many bytes of a request/response body we log so large
// payloads (e.g. base64 images) don't flood the log files.
const maxBodyLog = 4096

// sensitiveKeys are JSON fields masked before logging (case-insensitive).
var sensitiveKeys = map[string]struct{}{
	"password":      {},
	"newpassword":   {},
	"access_token":  {},
	"refresh_token": {},
	"idtoken":       {},
	"token":         {},
	"otpcode":       {},
}

// RequestLogger logs every request/response (method, path, status, latency, IP,
// and sanitized bodies) via slog. Sensitive fields are masked and large bodies
// truncated.
func RequestLogger() fiber.Handler {
	return func(c *fiber.Ctx) error {
		start := time.Now()
		reqContentType := string(c.Request().Header.ContentType())
		reqBody := append([]byte(nil), c.Body()...) // copy before handlers mutate

		chainErr := c.Next()
		// Render the response now (via the app error handler) so we can log the
		// final body/status, then swallow the error to avoid double handling.
		if chainErr != nil {
			if err := c.App().ErrorHandler(c, chainErr); err != nil {
				_ = c.SendStatus(fiber.StatusInternalServerError)
			}
		}

		status := c.Response().StatusCode()
		respContentType := string(c.Response().Header.ContentType())
		respBody := c.Response().Body()

		path := c.OriginalURL()
		logBodies := !strings.HasPrefix(path, "/swagger")

		attrs := []any{
			"method", c.Method(),
			"path", path,
			"status", status,
			"latency_ms", time.Since(start).Milliseconds(),
			"ip", c.IP(),
		}
		if logBodies {
			attrs = append(attrs,
				"request", sanitize(reqBody, reqContentType),
				"response", sanitize(respBody, respContentType),
			)
		}

		msg := "api_request"
		switch {
		case status >= 500:
			slog.Error(msg, attrs...)
		case status >= 400:
			slog.Warn(msg, attrs...)
		default:
			slog.Info(msg, attrs...)
		}
		return nil
	}
}

// sanitize returns a loggable representation of a body: JSON bodies are masked
// (sensitive keys redacted) and returned as a map; everything else is truncated.
func sanitize(body []byte, contentType string) any {
	if len(body) == 0 {
		return ""
	}
	if strings.Contains(strings.ToLower(contentType), "application/json") {
		var parsed any
		if err := json.Unmarshal(body, &parsed); err == nil {
			return maskValue(parsed)
		}
	}
	return truncate(string(body))
}

// maskValue walks a decoded JSON value and redacts sensitive keys recursively.
func maskValue(v any) any {
	switch val := v.(type) {
	case map[string]any:
		for k, child := range val {
			if _, ok := sensitiveKeys[strings.ToLower(k)]; ok {
				val[k] = "***"
				continue
			}
			val[k] = maskValue(child)
		}
		return val
	case []any:
		for i, child := range val {
			val[i] = maskValue(child)
		}
		return val
	case string:
		return truncate(val)
	default:
		return val
	}
}

func truncate(s string) string {
	if len(s) <= maxBodyLog {
		return s
	}
	return s[:maxBodyLog] + "...(truncated)"
}
