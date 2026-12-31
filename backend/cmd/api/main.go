package main

import (
	"context"
	"log"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"

	"backend/internal/router"
)

func main() {
	// 1. Baca file .env
	if err := godotenv.Load(); err != nil {
		log.Fatal("File .env tidak ditemukan")
	}

	port := os.Getenv("PORT")
	databaseURL := os.Getenv("DATABASE_URL")
	jwtSecret := os.Getenv("JWT_SECRET")
	frontendURL := os.Getenv("FRONTEND_URL")                                     // ⭐ BARU
	if port == "" || databaseURL == "" || jwtSecret == "" || frontendURL == "" { // ✏️ DIUBAH (tambah frontendURL)
		log.Fatal("PORT, DATABASE_URL, JWT_SECRET, dan FRONTEND_URL wajib diisi di file .env") // ✏️ DIUBAH (pesan)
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

	// 3. Siapkan router dan jalankan server
	r := router.Setup(db, jwtSecret, frontendURL)
	r.Run(":" + port)
}
