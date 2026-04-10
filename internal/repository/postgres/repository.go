package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"example.com/taskservice/internal/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Repository implements domain.TaskRepository using PostgreSQL.
type Repository struct {
	pool *pgxpool.Pool
}

// New constructs a Repository.
func New(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

// ─── helpers ─────────────────────────────────────────────────────────────────

// scanTask reads a row into a domain.Task.
// Column order: id, title, description, status, scheduled_at, recurrence, created_at, updated_at
func scanTask(row pgx.Row) (*domain.Task, error) {
	var t domain.Task
	var recurrenceJSON []byte
	var scheduledAt *time.Time

	err := row.Scan(
		&t.ID,
		&t.Title,
		&t.Description,
		&t.Status,
		&scheduledAt,
		&recurrenceJSON,
		&t.CreatedAt,
		&t.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("scan task: %w", err)
	}

	t.ScheduledAt = scheduledAt

	if len(recurrenceJSON) > 0 && string(recurrenceJSON) != "null" {
		var r domain.Recurrence
		if err := json.Unmarshal(recurrenceJSON, &r); err != nil {
			return nil, fmt.Errorf("unmarshal recurrence: %w", err)
		}
		t.Recurrence = &r
	}

	return &t, nil
}

const selectCols = `id, title, description, status, scheduled_at, recurrence, created_at, updated_at`

// ─── CRUD ────────────────────────────────────────────────────────────────────

// Create inserts a new task.
func (r *Repository) Create(ctx context.Context, input domain.CreateTaskInput) (*domain.Task, error) {
	var recJSON []byte
	if input.Recurrence != nil {
		b, err := json.Marshal(input.Recurrence)
		if err != nil {
			return nil, fmt.Errorf("marshal recurrence: %w", err)
		}
		recJSON = b
	}

	query := `
		INSERT INTO tasks (title, description, status, scheduled_at, recurrence)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING ` + selectCols

	row := r.pool.QueryRow(ctx, query,
		input.Title,
		input.Description,
		input.Status,
		input.ScheduledAt,
		nullableJSON(recJSON),
	)
	task, err := scanTask(row)
	if err != nil {
		return nil, fmt.Errorf("create task: %w", err)
	}
	return task, nil
}

// GetByID retrieves a task by primary key; returns nil if not found.
func (r *Repository) GetByID(ctx context.Context, id int64) (*domain.Task, error) {
	query := `SELECT ` + selectCols + ` FROM tasks WHERE id = $1`
	row := r.pool.QueryRow(ctx, query, id)
	task, err := scanTask(row)
	if err != nil {
		return nil, fmt.Errorf("get task by id: %w", err)
	}
	return task, nil
}

// List returns tasks with optional status filter, ordered by created_at desc.
func (r *Repository) List(ctx context.Context, filter domain.ListTasksFilter) ([]*domain.Task, error) {
	query := `SELECT ` + selectCols + ` FROM tasks`
	args := []any{}

	if filter.Status != nil {
		query += ` WHERE status = $1`
		args = append(args, *filter.Status)
	}
	query += ` ORDER BY created_at DESC`

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list tasks: %w", err)
	}
	defer rows.Close()

	var tasks []*domain.Task
	for rows.Next() {
		task, err := scanTask(rows)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, task)
	}
	return tasks, rows.Err()
}

// Update applies partial changes and returns the updated task.
func (r *Repository) Update(ctx context.Context, id int64, input domain.UpdateTaskInput) (*domain.Task, error) {
	setClauses := []string{"updated_at = NOW()"}
	args := []any{}
	argIdx := 1

	if input.Title != nil {
		setClauses = append(setClauses, fmt.Sprintf("title = $%d", argIdx))
		args = append(args, *input.Title)
		argIdx++
	}
	if input.Description != nil {
		setClauses = append(setClauses, fmt.Sprintf("description = $%d", argIdx))
		args = append(args, *input.Description)
		argIdx++
	}
	if input.Status != nil {
		setClauses = append(setClauses, fmt.Sprintf("status = $%d", argIdx))
		args = append(args, *input.Status)
		argIdx++
	}
	if input.ClearScheduledAt {
		setClauses = append(setClauses, "scheduled_at = NULL")
	} else if input.ScheduledAt != nil {
		setClauses = append(setClauses, fmt.Sprintf("scheduled_at = $%d", argIdx))
		args = append(args, *input.ScheduledAt)
		argIdx++
	}
	if input.ClearRecurrence {
		setClauses = append(setClauses, "recurrence = NULL")
	} else if input.Recurrence != nil {
		b, err := json.Marshal(input.Recurrence)
		if err != nil {
			return nil, fmt.Errorf("marshal recurrence: %w", err)
		}
		setClauses = append(setClauses, fmt.Sprintf("recurrence = $%d", argIdx))
		args = append(args, b)
		argIdx++
	}

	args = append(args, id)
	query := fmt.Sprintf(
		`UPDATE tasks SET %s WHERE id = $%d RETURNING %s`,
		strings.Join(setClauses, ", "),
		argIdx,
		selectCols,
	)

	row := r.pool.QueryRow(ctx, query, args...)
	task, err := scanTask(row)
	if err != nil {
		return nil, fmt.Errorf("update task: %w", err)
	}
	if task == nil {
		return nil, nil
	}
	return task, nil
}

// Delete removes a task by ID.
func (r *Repository) Delete(ctx context.Context, id int64) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM tasks WHERE id = $1`, id)
	return err
}

// nullableJSON returns nil if b is empty, otherwise b as []byte for pgx.
func nullableJSON(b []byte) any {
	if len(b) == 0 {
		return nil
	}
	return b
}
