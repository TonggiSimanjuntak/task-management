package services

import (
	"backend/internal/models"
	"backend/internal/repositories"
)

type UserService struct {
	userRepo *repositories.UserRepository
}

func NewUserService(userRepo *repositories.UserRepository) *UserService {
	return &UserService{userRepo: userRepo}
}

// GetAll mengambil daftar semua user untuk pilihan assignee.
func (s *UserService) GetAll() ([]models.User, error) {
	return s.userRepo.FindAll()
}
