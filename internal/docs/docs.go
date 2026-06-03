package docs

import (
	_ "embed"

	"github.com/gofiber/fiber/v2"
)

//go:embed openapi.yaml
var openAPISpec []byte

// swaggerUI adalah halaman Swagger UI yang dimuat dari CDN dan
// menunjuk ke spesifikasi OpenAPI di /swagger/doc.yaml.
const swaggerUI = `<!DOCTYPE html>
<html lang="id">
<head>
  <meta charset="UTF-8">
  <title>Mitra Bengkel - API Docs</title>
  <link rel="stylesheet" href="https://cdn.jsdelivr.net/npm/swagger-ui-dist@5/swagger-ui.css">
</head>
<body>
  <div id="swagger-ui"></div>
  <script src="https://cdn.jsdelivr.net/npm/swagger-ui-dist@5/swagger-ui-bundle.js"></script>
  <script>
    window.onload = function () {
      window.ui = SwaggerUIBundle({
        url: '/swagger/doc.yaml',
        dom_id: '#swagger-ui',
        deepLinking: true,
        presets: [SwaggerUIBundle.presets.apis],
      });
    };
  </script>
</body>
</html>`

// Register memasang route dokumentasi Swagger pada aplikasi Fiber.
//
//	GET /swagger        -> Swagger UI
//	GET /swagger/doc.yaml -> Spesifikasi OpenAPI (YAML)
func Register(app *fiber.App) {
	app.Get("/swagger", func(c *fiber.Ctx) error {
		c.Type("html")
		return c.SendString(swaggerUI)
	})

	app.Get("/swagger/doc.yaml", func(c *fiber.Ctx) error {
		c.Type("yaml")
		return c.Send(openAPISpec)
	})
}
