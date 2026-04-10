package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	"example.com/taskservice/internal/domain"
	"example.com/taskservice/internal/usecase/task"
	"github.com/gorilla/mux"
)

// TaskService is the use-case interface consumed by the handler.
type TaskService interface {
	Create(ctx context.Context, input domain.CreateTaskInput) (*domain.Task, error)
	GetByID(ctx context.Context, id int64) (*domain.Task, error)
	List(ctx context.Context, filter domain.ListTasksFilter) ([]*domain.Task, error)
	Update(ctx context.Context, id int64, input domain.UpdateTaskInput) (*domain.Task, error)
	Delete(ctx context.Context, id int64) error
}

// TaskHandler handles HTTP requests for tasks.
type TaskHandler struct {
	svc TaskService
}

// NewTaskHandler constructs a TaskHandler.
func NewTaskHandler(svc TaskService) *TaskHandler {
	return &TaskHandler{svc: svc}
}

// ─── request / response DTOs ──────────────────────────────────────────────────

type recurrenceDTO struct {
	Type         string   `json:"type"`
	IntervalDays int      `json:"interval_days,omitempty"`
	MonthDay     int      `json:"month_day,omitempty"`
	Dates        []string `json:"dates,omitempty"`
	Parity       string   `json:"parity,omitempty"`
}

func recurrenceToDomain(dto *recurrenceDTO) *domain.Recurrence {
	if dto == nil {
		return nil
	}
	return &domain.Recurrence{
		Type:         domain.RecurrenceType(dto.Type),
		IntervalDays: dto.IntervalDays,
		MonthDay:     dto.MonthDay,
		Dates:        dto.Dates,
		Parity:       domain.DayParity(dto.Parity),
	}
}

type createTaskRequest struct {
	Title       string         `json:"title"`
	Description string         `json:"description"`
	Status      string         `json:"status"`
	ScheduledAt *time.Time     `json:"scheduled_at,omitempty"`
	Recurrence  *recurrenceDTO `json:"recurrence,omitempty"`
}

type updateTaskRequest struct {
	Title            *string        `json:"title,omitempty"`
	Description      *string        `json:"description,omitempty"`
	Status           *string        `json:"status,omitempty"`
	ScheduledAt      *time.Time     `json:"scheduled_at,omitempty"`
	ClearScheduledAt bool           `json:"clear_scheduled_at,omitempty"`
	Recurrence       *recurrenceDTO `json:"recurrence,omitempty"`
	ClearRecurrence  bool           `json:"clear_recurrence,omitempty"`
}

// ─── helpers ──────────────────────────────────────────────────────────────────

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func pathID(r *http.Request) (int64, bool) {
	vars := mux.Vars(r)
	id, err := strconv.ParseInt(vars["id"], 10, 64)
	return id, err == nil
}

// ─── handlers ─────────────────────────────────────────────────────────────────

// CreateTask godoc
// @Summary     Create a task
// @Description Creates a new task with optional recurrence settings.
// @Tags        tasks
// @Accept      json
// @Produce     json
// @Param       body body createTaskRequest true "Task payload"
// @Success     201 {object} domain.Task
// @Failure     400 {object} map[string]string
// @Failure     500 {object} map[string]string
// @Router      /api/v1/tasks [post]
func (h *TaskHandler) CreateTask(w http.ResponseWriter, r *http.Request) {
	var req createTaskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
		return
	}

	input := domain.CreateTaskInput{
		Title:       req.Title,
		Description: req.Description,
		Status:      domain.Status(req.Status),
		ScheduledAt: req.ScheduledAt,
		Recurrence:  recurrenceToDomain(req.Recurrence),
	}

	t, err := h.svc.Create(r.Context(), input)
	if err != nil {
		if errors.Is(err, task.ErrInvalidInput) {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusCreated, t)
}

// GetTask godoc
// @Summary     Get a task by ID
// @Tags        tasks
// @Produce     json
// @Param       id path int true "Task ID"
// @Success     200 {object} domain.Task
// @Failure     404 {object} map[string]string
// @Router      /api/v1/tasks/{id} [get]
func (h *TaskHandler) GetTask(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "invalid task id")
		return
	}
	t, err := h.svc.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, task.ErrNotFound) {
			writeError(w, http.StatusNotFound, "task not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, t)
}

// ListTasks godoc
// @Summary     List tasks
// @Tags        tasks
// @Produce     json
// @Param       status query string false "Filter by status"
// @Success     200 {array} domain.Task
// @Router      /api/v1/tasks [get]
func (h *TaskHandler) ListTasks(w http.ResponseWriter, r *http.Request) {
	filter := domain.ListTasksFilter{}
	if s := r.URL.Query().Get("status"); s != "" {
		st := domain.Status(s)
		filter.Status = &st
	}
	tasks, err := h.svc.List(r.Context(), filter)
	if err != nil {
		if errors.Is(err, task.ErrInvalidInput) {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	if tasks == nil {
		tasks = []*domain.Task{}
	}
	writeJSON(w, http.StatusOK, tasks)
}

// UpdateTask godoc
// @Summary     Update a task
// @Tags        tasks
// @Accept      json
// @Produce     json
// @Param       id   path int              true "Task ID"
// @Param       body body updateTaskRequest true "Fields to update"
// @Success     200 {object} domain.Task
// @Failure     400 {object} map[string]string
// @Failure     404 {object} map[string]string
// @Router      /api/v1/tasks/{id} [put]
func (h *TaskHandler) UpdateTask(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "invalid task id")
		return
	}

	var req updateTaskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
		return
	}

	input := domain.UpdateTaskInput{
		ClearScheduledAt: req.ClearScheduledAt,
		ScheduledAt:      req.ScheduledAt,
		ClearRecurrence:  req.ClearRecurrence,
		Recurrence:       recurrenceToDomain(req.Recurrence),
	}
	if req.Title != nil {
		input.Title = req.Title
	}
	if req.Description != nil {
		input.Description = req.Description
	}
	if req.Status != nil {
		st := domain.Status(*req.Status)
		input.Status = &st
	}

	t, err := h.svc.Update(r.Context(), id, input)
	if err != nil {
		switch {
		case errors.Is(err, task.ErrNotFound):
			writeError(w, http.StatusNotFound, "task not found")
		case errors.Is(err, task.ErrInvalidInput):
			writeError(w, http.StatusBadRequest, err.Error())
		default:
			writeError(w, http.StatusInternalServerError, "internal error")
		}
		return
	}
	writeJSON(w, http.StatusOK, t)
}

// DeleteTask godoc
// @Summary     Delete a task
// @Tags        tasks
// @Param       id path int true "Task ID"
// @Success     204
// @Failure     404 {object} map[string]string
// @Router      /api/v1/tasks/{id} [delete]
func (h *TaskHandler) DeleteTask(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "invalid task id")
		return
	}
	err := h.svc.Delete(r.Context(), id)
	if err != nil {
		if errors.Is(err, task.ErrNotFound) {
			writeError(w, http.StatusNotFound, "task not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
