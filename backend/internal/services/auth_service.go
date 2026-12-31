package services

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"

	"backend/internal/models"
	"backend/internal/repositories"
)

var ErrInvalidLogin = errors.New("Username atau password salah")
var ErrUserNotFound = errors.New("User tidak ditemukan")

type AuthService struct {
	userRepo  *repositories.UserRepository
	jwtSecret string
}

func NewAuthService(userRepo *repositories.UserRepository, jwtSecret string) *AuthService {
	return &AuthService{userRepo: userRepo, jwtSecret: jwtSecret}
}

// Login memeriksa username dan password, lalu membuat token JWT.
func (s *AuthService) Login(username, password string) (string, *models.User, error) {
	// 1. Cari user
	user, err := s.userRepo.FindByUsername(username)
	if errors.Is(err, repositories.ErrNotFound) {
		return "", nil, ErrInvalidLogin
	}
	if err != nil {
		return "", nil, err
	}

	// 2. Cek password dengan hash bcrypt
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return "", nil, ErrInvalidLogin
	}

	// 3. Buat token JWT (berlaku 24 jam)
	claims := jwt.MapClaims{
		"user_id": user.ID,
		"exp":     time.Now().Add(24 * time.Hour).Unix(),
	}
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(s.jwtSecret))
	if err != nil {
		return "", nil, err
	}

	return token, user, nil
}

// GetCurrentUser mengambil data user yang sedang login.
func (s *AuthService) GetCurrentUser(userID int) (*models.User, error) {
	user, err := s.userRepo.FindByID(userID)
	if errors.Is(err, repositories.ErrNotFound) {
		return nil, ErrUserNotFound
	}
	if err != nil {
		return nil, err
	}
	return user, nil
}
