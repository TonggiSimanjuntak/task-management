package models

// Task adalah satu task beserta nama assignee-nya.
type Task struct {
	ID           int    `json:"id"`
	Title        string `json:"title"`
	Description  string `json:"description"`
	Status       string `json:"status"`
	Deadline     string `json:"deadline"`
	AssigneeID   int    `json:"assignee_id"`
	AssigneeName string `json:"assignee_name"`
}

// TaskRequest adalah isi body saat menambah atau mengubah task.
type TaskRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Status      string `json:"status"`
	Deadline    string `json:"deadline"`
	AssigneeID  int    `json:"assignee_id"`
}

// StatusRequest adalah isi body saat mengubah status task saja.
type StatusRequest struct {
	Status string `json:"status"`
}
