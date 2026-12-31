package helpers

import "github.com/gin-gonic/gin"

// Success mengirim jawaban berhasil dengan format seragam.
func Success(c *gin.Context, code int, message string, data any) {
	c.JSON(code, gin.H{"success": true, "message": message, "data": data})
}

// Error mengirim jawaban gagal dengan format seragam, lalu menghentikan request.
func Error(c *gin.Context, code int, message string) {
	c.AbortWithStatusJSON(code, gin.H{"success": false, "message": message, "data": nil})
}
