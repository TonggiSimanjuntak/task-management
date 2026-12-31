package repositories

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"backend/internal/models"
)

type TaskRepository struct {
	db *pgxpool.Pool
}

func NewTaskRepository(db *pgxpool.Pool) *TaskRepository {
	return &TaskRepository{db: db}
}

// FindAll mengambil semua task beserta nama assignee, diurutkan dari deadline terdekat.
func (r *TaskRepository) FindAll() ([]models.Task, error) {
	rows, err := r.db.Query(context.Background(), `
		SELECT t.id, t.title, COALESCE(t.description, ''), t.status,
		       TO_CHAR(t.deadline, 'YYYY-MM-DD'), t.assignee_id, u.name
		FROM tasks t
		JOIN users u ON u.id = t.assignee_id
		ORDER BY t.deadline, t.id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tasks := []models.Task{}
	for rows.Next() {
		var task models.Task
		if err := rows.Scan(&task.ID, &task.Title, &task.Description, &task.Status,
			&task.Deadline, &task.AssigneeID, &task.AssigneeName); err != nil {
			return nil, err
		}
		tasks = append(tasks, task)
	}
	return tasks, rows.Err()
}

// FindByID mengambil satu task berdasarkan id.
func (r *TaskRepository) FindByID(id int) (*models.Task, error) {
	var task models.Task

	err := r.db.QueryRow(context.Background(), `
		SELECT t.id, t.title, COALESCE(t.description, ''), t.status,
		       TO_CHAR(t.deadline, 'YYYY-MM-DD'), t.assignee_id, u.name
		FROM tasks t
		JOIN users u ON u.id = t.assignee_id
		WHERE t.id = $1`, id,
	).Scan(&task.ID, &task.Title, &task.Description, &task.Status,
		&task.Deadline, &task.AssigneeID, &task.AssigneeName)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &task, nil
}

// Create menyimpan task baru dan mengembalikan id-nya.
func (r *TaskRepository) Create(req models.TaskRequest) (int, error) {
	var id int
	err := r.db.QueryRow(context.Background(), `
		INSERT INTO tasks (title, description, status, deadline, assignee_id)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id`,
		req.Title, req.Description, req.Status, req.Deadline, req.AssigneeID,
	).Scan(&id)
	return id, err
}

// Update mengubah seluruh isi task.
func (r *TaskRepository) Update(id int, req models.TaskRequest) error {
	result, err := r.db.Exec(context.Background(), `
		UPDATE tasks
		SET title = $1, description = $2, status = $3, deadline = $4, assignee_id = $5
		WHERE id = $6`,
		req.Title, req.Description, req.Status, req.Deadline, req.AssigneeID, id,
	)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// UpdateStatus mengubah status task saja.
func (r *TaskRepository) UpdateStatus(id int, status string) error {
	result, err := r.db.Exec(context.Background(),
		"UPDATE tasks SET status = $1 WHERE id = $2",
		status, id,
	)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// Delete menghapus task berdasarkan id.
func (r *TaskRepository) Delete(id int) error {
	result, err := r.db.Exec(context.Background(),
		"DELETE FROM tasks WHERE id = $1",
		id,
	)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
