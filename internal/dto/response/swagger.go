package response

import "mitra-bengkel/internal/dto/auth"

// Tipe-tipe berikut hanya dipakai untuk dokumentasi Swagger (swaggo) agar
// schema response yang memakai generics BaseResponse[T] bisa ter-render.

// SwaggerJwtResponse adalah representasi response sukses berisi token JWT.
type SwaggerJwtResponse struct {
	Status  bool             `json:"status" example:"true"`
	Message string           `json:"message" example:"Login berhasil"`
	Data    auth.JwtResponse `json:"data"`
}

// SwaggerUserResponse adalah representasi response sukses berisi data user.
type SwaggerUserResponse struct {
	Status  bool              `json:"status" example:"true"`
	Message string            `json:"message" example:"Berhasil mengambil profil"`
	Data    auth.UserResponse `json:"data"`
}

// SwaggerMessageResponse adalah representasi response sukses tanpa data.
type SwaggerMessageResponse struct {
	Status  bool   `json:"status" example:"true"`
	Message string `json:"message" example:"Logout berhasil"`
}

// SwaggerErrorResponse adalah representasi response error.
type SwaggerErrorResponse struct {
	Status  bool   `json:"status" example:"false"`
	Message string `json:"message" example:"Validasi gagal"`
}
