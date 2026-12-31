package main

import (
	"context"
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

func main() {
	// 1. Baca file .env
	if err := godotenv.Load(); err != nil {
		log.Fatal("File .env tidak ditemukan")
	}

	port := os.Getenv("PORT")
	databaseURL := os.Getenv("DATABASE_URL")
	if port == "" || databaseURL == "" {
		log.Fatal("PORT dan DATABASE_URL wajib diisi di file .env")
	}

	// 2. Hubungkan ke PostgreSQL
	db, err := pgxpool.New(context.Background(), databaseURL)
	if err != nil {
		log.Fatal("Gagal membuat koneksi database: ", err)
	}
	defer db.Close()

	if err := db.Ping(context.Background()); err != nil {
		log.Fatal("Gagal terhubung ke database: ", err)
	}
	log.Println("Berhasil terhubung ke PostgreSQL")

	// 3. Daftarkan route dan jalankan server
	r := gin.Default()

	r.GET("/", func(c *gin.Context) {
		if err := db.Ping(context.Background()); err != nil {
			c.JSON(500, gin.H{"success": false, "message": "Database tidak terhubung", "data": nil})
			return
		}
		c.JSON(200, gin.H{"success": true, "message": "Server dan database berjalan", "data": nil})
	})

	r.Run(":" + port)
}
