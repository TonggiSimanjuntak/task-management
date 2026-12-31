package services

import "backend/internal/repositories"

type HealthService struct {
	repo *repositories.HealthRepository
}

func NewHealthService(repo *repositories.HealthRepository) *HealthService {
	return &HealthService{repo: repo}
}

// Check mengembalikan error kalau database tidak terhubung.
func (s *HealthService) Check() error {
	return s.repo.Ping()
}
