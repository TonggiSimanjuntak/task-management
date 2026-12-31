package repositories

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"backend/internal/models"
)

type UserRepository struct {
	db *pgxpool.Pool
}

func NewUserRepository(db *pgxpool.Pool) *UserRepository {
	return &UserRepository{db: db}
}

// ErrNotFound dipakai kalau data yang dicari tidak ada di database.
var ErrNotFound = errors.New("data tidak ditemukan")

// FindByUsername mencari user berdasarkan username.
func (r *UserRepository) FindByUsername(username string) (*models.User, error) {
	var user models.User

	err := r.db.QueryRow(context.Background(),
		"SELECT id, name, username, password_hash FROM users WHERE username = $1",
		username,
	).Scan(&user.ID, &user.Name, &user.Username, &user.PasswordHash)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// FindByID mencari user berdasarkan id.
func (r *UserRepository) FindByID(id int) (*models.User, error) {
	var user models.User

	err := r.db.QueryRow(context.Background(),
		"SELECT id, name, username FROM users WHERE id = $1",
		id,
	).Scan(&user.ID, &user.Name, &user.Username)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// FindAll mengambil semua user, diurutkan berdasarkan nama.
func (r *UserRepository) FindAll() ([]models.User, error) {
	rows, err := r.db.Query(context.Background(),
		"SELECT id, name, username FROM users ORDER BY name",
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	users := []models.User{}
	for rows.Next() {
		var user models.User
		if err := rows.Scan(&user.ID, &user.Name, &user.Username); err != nil {
			return nil, err
		}
		users = append(users, user)
	}

	return users, rows.Err()
}
