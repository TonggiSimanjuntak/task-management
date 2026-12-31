package handlers

import (
	"errors"
	"log"
	"strconv"

	"github.com/gin-gonic/gin"

	"backend/internal/helpers"
	"backend/internal/models"
	"backend/internal/services"
)

type TaskHandler struct {
	service *services.TaskService
}

func NewTaskHandler(service *services.TaskService) *TaskHandler {
	return &TaskHandler{service: service}
}

// parseTaskID membaca :id dari alamat. Kalau bukan angka, langsung menjawab 400.
func parseTaskID(c *gin.Context) (int, bool) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		helpers.Error(c, 400, "ID task tidak valid")
		return 0, false
	}
	return id, true
}

// List menangani GET /api/tasks.
func (h *TaskHandler) List(c *gin.Context) {
	tasks, err := h.service.GetAll()
	if err != nil {
		log.Println("Ambil daftar task gagal:", err)
		helpers.Error(c, 500, "Terjadi kesalahan pada server")
		return
	}

	helpers.Success(c, 200, "Daftar task berhasil diambil", tasks)
}

// Detail menangani GET /api/tasks/:id.
func (h *TaskHandler) Detail(c *gin.Context) {
	id, ok := parseTaskID(c) // 🔧
	if !ok {
		return
	}

	task, err := h.service.GetByID(id)
	if errors.Is(err, services.ErrTaskNotFound) {
		helpers.Error(c, 404, err.Error())
		return
	}
	if err != nil {
		log.Println("Ambil detail task gagal:", err)
		helpers.Error(c, 500, "Terjadi kesalahan pada server")
		return
	}

	helpers.Success(c, 200, "Detail task berhasil diambil", task)
}

// Create menangani POST /api/tasks.
func (h *TaskHandler) Create(c *gin.Context) {
	var req models.TaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		helpers.Error(c, 400, "Format data tidak valid")
		return
	}

	task, err := h.service.Create(req)
	var validationErr services.ValidationError
	if errors.As(err, &validationErr) {
		helpers.Error(c, 400, validationErr.Message)
		return
	}
	if err != nil {
		log.Println("Tambah task gagal:", err)
		helpers.Error(c, 500, "Terjadi kesalahan pada server")
		return
	}

	helpers.Success(c, 201, "Task berhasil ditambahkan", task)
}

// Update menangani PUT /api/tasks/:id.
func (h *TaskHandler) Update(c *gin.Context) {
	id, ok := parseTaskID(c) // 🔧
	if !ok {
		return
	}

	var req models.TaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		helpers.Error(c, 400, "Format data tidak valid")
		return
	}

	task, err := h.service.Update(id, req)
	var validationErr services.ValidationError
	if errors.As(err, &validationErr) {
		helpers.Error(c, 400, validationErr.Message)
		return
	}
	if errors.Is(err, services.ErrTaskNotFound) {
		helpers.Error(c, 404, err.Error())
		return
	}
	if err != nil {
		log.Println("Ubah task gagal:", err)
		helpers.Error(c, 500, "Terjadi kesalahan pada server")
		return
	}

	helpers.Success(c, 200, "Task berhasil diubah", task)
}

// UpdateStatus menangani PATCH /api/tasks/:id/status.
func (h *TaskHandler) UpdateStatus(c *gin.Context) {
	id, ok := parseTaskID(c)
	if !ok {
		return
	}

	var req models.StatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		helpers.Error(c, 400, "Format data tidak valid")
		return
	}

	task, err := h.service.UpdateStatus(id, req.Status)
	var validationErr services.ValidationError
	if errors.As(err, &validationErr) {
		helpers.Error(c, 400, validationErr.Message)
		return
	}
	if errors.Is(err, services.ErrTaskNotFound) {
		helpers.Error(c, 404, err.Error())
		return
	}
	if err != nil {
		log.Println("Ubah status task gagal:", err)
		helpers.Error(c, 500, "Terjadi kesalahan pada server")
		return
	}

	helpers.Success(c, 200, "Status task berhasil diubah", task)
}

// Delete menangani DELETE /api/tasks/:id.
func (h *TaskHandler) Delete(c *gin.Context) {
	id, ok := parseTaskID(c)
	if !ok {
		return
	}

	err := h.service.Delete(id)
	if errors.Is(err, services.ErrTaskNotFound) {
		helpers.Error(c, 404, err.Error())
		return
	}
	if err != nil {
		log.Println("Hapus task gagal:", err)
		helpers.Error(c, 500, "Terjadi kesalahan pada server")
		return
	}

	helpers.Success(c, 200, "Task berhasil dihapus", nil)
}
