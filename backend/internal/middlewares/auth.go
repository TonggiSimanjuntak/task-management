package middlewares

import (
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"

	"backend/internal/helpers"
)

// Auth memeriksa token JWT sebelum request diteruskan ke handler.
func Auth(jwtSecret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 1. Ambil token dari header "Authorization: Bearer <token>"
		header := c.GetHeader("Authorization")
		tokenString, found := strings.CutPrefix(header, "Bearer ")
		if !found || tokenString == "" {
			helpers.Error(c, 401, "Token tidak ditemukan")
			return
		}

		// 2. Periksa tanda tangan dan masa berlaku token
		token, err := jwt.Parse(tokenString, func(t *jwt.Token) (any, error) {
			return []byte(jwtSecret), nil
		}, jwt.WithValidMethods([]string{"HS256"}))
		if err != nil || !token.Valid {
			helpers.Error(c, 401, "Token tidak valid atau kedaluwarsa")
			return
		}

		// 3. Ambil user_id dari isi token
		claims := token.Claims.(jwt.MapClaims)
		userID, ok := claims["user_id"].(float64)
		if !ok {
			helpers.Error(c, 401, "Token tidak valid atau kedaluwarsa")
			return
		}

		// 4. Simpan user_id untuk dipakai handler, lalu lanjutkan
		c.Set("user_id", int(userID))
		c.Next()
	}
}
