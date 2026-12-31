package repositories

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type HealthRepository struct {
	db *pgxpool.Pool
}

func NewHealthRepository(db *pgxpool.Pool) *HealthRepository {
	return &HealthRepository{db: db}
}

// Ping mengecek apakah database bisa dihubungi.
func (r *HealthRepository) Ping() error {
	return r.db.Ping(context.Background())
}
