package services

import (
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"backend/internal/models"
	"backend/internal/repositories"
)

var ErrTaskNotFound = errors.New("Task tidak ditemukan")

// ValidationError dipakai untuk data yang dikirim user tidak valid (400).
type ValidationError struct {
	Message string
}

func (e ValidationError) Error() string {
	return e.Message
}

type TaskService struct {
	taskRepo *repositories.TaskRepository
	userRepo *repositories.UserRepository
}

func NewTaskService(taskRepo *repositories.TaskRepository, userRepo *repositories.UserRepository) *TaskService {
	return &TaskService{taskRepo: taskRepo, userRepo: userRepo}
}

// GetAll mengambil daftar semua task.
func (s *TaskService) GetAll() ([]models.Task, error) {
	return s.taskRepo.FindAll()
}

// GetByID mengambil satu task berdasarkan id.
func (s *TaskService) GetByID(id int) (*models.Task, error) {
	task, err := s.taskRepo.FindByID(id)
	if errors.Is(err, repositories.ErrNotFound) {
		return nil, ErrTaskNotFound
	}
	if err != nil {
		return nil, err
	}
	return task, nil
}

// isValidStatus mengecek apakah status termasuk nilai yang diizinkan.
func isValidStatus(status string) bool {
	return status == "todo" || status == "in_progress" || status == "done"
}

// isPastDate mengecek apakah tanggal (YYYY-MM-DD) sudah lewat dari hari ini.
func isPastDate(date string) bool {
	today := time.Now().Format("2006-01-02")
	return date < today
}

// validateTaskRequest memeriksa data task dari user sebelum disimpan.
func (s *TaskService) validateTaskRequest(req *models.TaskRequest) error {
	// 1. Judul wajib, maksimal 150 karakter
	req.Title = strings.TrimSpace(req.Title)
	if req.Title == "" {
		return ValidationError{"Judul wajib diisi"}
	}
	if utf8.RuneCountInString(req.Title) > 150 {
		return ValidationError{"Judul maksimal 150 karakter"}
	}

	// 2. Status: kosong berarti todo, selain itu harus salah satu dari tiga nilai
	if req.Status == "" {
		req.Status = "todo"
	}
	if !isValidStatus(req.Status) {
		return ValidationError{"Status harus todo, in_progress, atau done"}
	}

	// 3. Deadline wajib dengan format YYYY-MM-DD
	if _, err := time.Parse("2006-01-02", req.Deadline); err != nil {
		return ValidationError{"Deadline wajib diisi dengan format YYYY-MM-DD"}
	}

	// 4. Assignee wajib dan harus user yang ada
	if req.AssigneeID == 0 {
		return ValidationError{"Assignee wajib dipilih"}
	}
	if _, err := s.userRepo.FindByID(req.AssigneeID); err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return ValidationError{"Assignee tidak ditemukan"}
		}
		return err
	}

	return nil
}

// Create memvalidasi data, lalu menyimpan task baru.
func (s *TaskService) Create(req models.TaskRequest) (*models.Task, error) {
	if err := s.validateTaskRequest(&req); err != nil {
		return nil, err
	}

	if isPastDate(req.Deadline) {
		return nil, ValidationError{"Deadline tidak boleh tanggal yang sudah lewat"}
	}

	id, err := s.taskRepo.Create(req)
	if err != nil {
		return nil, err
	}
	return s.taskRepo.FindByID(id)
}

// Update memvalidasi data, lalu mengubah task.
func (s *TaskService) Update(id int, req models.TaskRequest) (*models.Task, error) {
	if err := s.validateTaskRequest(&req); err != nil {
		return nil, err
	}

	oldTask, err := s.taskRepo.FindByID(id)
	if errors.Is(err, repositories.ErrNotFound) {
		return nil, ErrTaskNotFound
	}
	if err != nil {
		return nil, err
	}

	if req.Deadline != oldTask.Deadline && isPastDate(req.Deadline) {
		return nil, ValidationError{"Deadline tidak boleh tanggal yang sudah lewat"}
	}

	err = s.taskRepo.Update(id, req)
	if errors.Is(err, repositories.ErrNotFound) {
		return nil, ErrTaskNotFound
	}
	if err != nil {
		return nil, err
	}
	return s.taskRepo.FindByID(id)
}

// UpdateStatus memvalidasi status, lalu mengubah status task.
func (s *TaskService) UpdateStatus(id int, status string) (*models.Task, error) {
	if !isValidStatus(status) { //
		return nil, ValidationError{"Status harus todo, in_progress, atau done"}
	}

	err := s.taskRepo.UpdateStatus(id, status)
	if errors.Is(err, repositories.ErrNotFound) {
		return nil, ErrTaskNotFound
	}
	if err != nil {
		return nil, err
	}
	return s.taskRepo.FindByID(id)
}

// Delete menghapus task berdasarkan id.
func (s *TaskService) Delete(id int) error {
	err := s.taskRepo.Delete(id)
	if errors.Is(err, repositories.ErrNotFound) {
		return ErrTaskNotFound
	}
	return err
}
