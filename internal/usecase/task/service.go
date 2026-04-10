package task

import (
	"context"
	"errors"
	"fmt"

	"example.com/taskservice/internal/domain"
)

// ErrNotFound is returned when a task does not exist.
var ErrNotFound = errors.New("task not found")

// ErrInvalidInput is returned for validation failures.
var ErrInvalidInput = errors.New("invalid input")

// Service implements the task use-case logic.
type Service struct {
	repo domain.TaskRepository
}

// NewService constructs a Service.
func NewService(repo domain.TaskRepository) *Service {
	return &Service{repo: repo}
}

// Create validates the input and persists a new task.
// If a recurrence is provided, it is validated and stored.
// The caller supplies the initial scheduled_at; recurrence only controls
// how subsequent occurrences are scheduled when a task is completed.
func (s *Service) Create(ctx context.Context, input domain.CreateTaskInput) (*domain.Task, error) {
	if input.Title == "" {
		return nil, fmt.Errorf("%w: title is required", ErrInvalidInput)
	}
	if !input.Status.Valid() {
		return nil, fmt.Errorf("%w: invalid status %q", ErrInvalidInput, input.Status)
	}
	if input.Recurrence != nil {
		if err := input.Recurrence.Validate(); err != nil {
			return nil, fmt.Errorf("%w: recurrence: %v", ErrInvalidInput, err)
		}
		// Recurrence requires a scheduled_at to anchor the first occurrence.
		if input.ScheduledAt == nil {
			return nil, fmt.Errorf("%w: scheduled_at is required when recurrence is set", ErrInvalidInput)
		}
	}

	return s.repo.Create(ctx, input)
}

// GetByID retrieves a single task.
func (s *Service) GetByID(ctx context.Context, id int64) (*domain.Task, error) {
	task, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if task == nil {
		return nil, ErrNotFound
	}
	return task, nil
}

// List returns tasks, optionally filtered by status.
func (s *Service) List(ctx context.Context, filter domain.ListTasksFilter) ([]*domain.Task, error) {
	if filter.Status != nil && !filter.Status.Valid() {
		return nil, fmt.Errorf("%w: invalid status filter %q", ErrInvalidInput, *filter.Status)
	}
	return s.repo.List(ctx, filter)
}

// Update applies partial changes to a task.
// Special behaviour: when status is set to "done" and the task has a recurrence,
// the service automatically schedules the next occurrence by creating a new task.
func (s *Service) Update(ctx context.Context, id int64, input domain.UpdateTaskInput) (*domain.Task, error) {
	if input.Status != nil && !input.Status.Valid() {
		return nil, fmt.Errorf("%w: invalid status %q", ErrInvalidInput, *input.Status)
	}
	if input.Recurrence != nil {
		if err := input.Recurrence.Validate(); err != nil {
			return nil, fmt.Errorf("%w: recurrence: %v", ErrInvalidInput, err)
		}
	}

	existing, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return nil, ErrNotFound
	}

	updated, err := s.repo.Update(ctx, id, input)
	if err != nil {
		return nil, err
	}

	// Auto-spawn next occurrence when a recurring task is marked done.
	if input.Status != nil && *input.Status == domain.StatusDone && updated.Recurrence != nil && updated.ScheduledAt != nil {
		if err := s.spawnNextOccurrence(ctx, updated); err != nil {
			// Log but don't fail the update — the completion stands.
			_ = err
		}
	}

	return updated, nil
}

// spawnNextOccurrence creates the next task in the recurrence series.
func (s *Service) spawnNextOccurrence(ctx context.Context, completed *domain.Task) error {
	next, ok := completed.Recurrence.NextOccurrence(*completed.ScheduledAt)
	if !ok {
		// Series exhausted (e.g. specific_dates with no future dates).
		return nil
	}

	_, err := s.repo.Create(ctx, domain.CreateTaskInput{
		Title:       completed.Title,
		Description: completed.Description,
		Status:      domain.StatusNew,
		ScheduledAt: &next,
		Recurrence:  completed.Recurrence,
	})
	return err
}

// Delete removes a task by ID.
func (s *Service) Delete(ctx context.Context, id int64) error {
	existing, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if existing == nil {
		return ErrNotFound
	}
	return s.repo.Delete(ctx, id)
}
