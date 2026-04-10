package domain

import (
	"context"
	"errors"
	"time"
)

// Status represents the lifecycle state of a task.
type Status string

const (
	StatusNew       Status = "new"
	StatusInWork    Status = "in_work"
	StatusDone      Status = "done"
	StatusCancelled Status = "cancelled"
)

func (s Status) Valid() bool {
	switch s {
	case StatusNew, StatusInWork, StatusDone, StatusCancelled:
		return true
	}
	return false
}

// RecurrenceType defines how a task repeats.
type RecurrenceType string

const (
	RecurrenceDaily         RecurrenceType = "daily"
	RecurrenceMonthly       RecurrenceType = "monthly"
	RecurrenceSpecificDates RecurrenceType = "specific_dates"
	RecurrenceEvenOdd       RecurrenceType = "even_odd"
)

func (r RecurrenceType) Valid() bool {
	switch r {
	case RecurrenceDaily, RecurrenceMonthly, RecurrenceSpecificDates, RecurrenceEvenOdd:
		return true
	}
	return false
}

// DayParity is used with RecurrenceEvenOdd.
type DayParity string

const (
	ParityEven DayParity = "even"
	ParityOdd  DayParity = "odd"
)

func (p DayParity) Valid() bool {
	return p == ParityEven || p == ParityOdd
}

// Recurrence holds the recurrence configuration for a task.
//
//	daily          -> IntervalDays (>=1)
//	monthly        -> MonthDay (1-30)
//	specific_dates -> Dates (non-empty YYYY-MM-DD strings)
//	even_odd       -> Parity ("even" | "odd")
type Recurrence struct {
	Type         RecurrenceType `json:"type"`
	IntervalDays int            `json:"interval_days,omitempty"`
	MonthDay     int            `json:"month_day,omitempty"`
	Dates        []string       `json:"dates,omitempty"`
	Parity       DayParity      `json:"parity,omitempty"`
}

// Validate checks that the Recurrence is self-consistent.
func (r *Recurrence) Validate() error {
	if !r.Type.Valid() {
		return errors.New("unknown recurrence type")
	}
	switch r.Type {
	case RecurrenceDaily:
		if r.IntervalDays < 1 {
			return errors.New("interval_days must be >= 1 for daily recurrence")
		}
	case RecurrenceMonthly:
		if r.MonthDay < 1 || r.MonthDay > 30 {
			return errors.New("month_day must be between 1 and 30")
		}
	case RecurrenceSpecificDates:
		if len(r.Dates) == 0 {
			return errors.New("dates must not be empty for specific_dates recurrence")
		}
		for _, d := range r.Dates {
			if _, err := time.Parse("2006-01-02", d); err != nil {
				return errors.New("each date must be in YYYY-MM-DD format, got: " + d)
			}
		}
	case RecurrenceEvenOdd:
		if !r.Parity.Valid() {
			return errors.New("parity must be 'even' or 'odd'")
		}
	}
	return nil
}

// NextOccurrence returns the next scheduled_at strictly after `after`.
// Returns (zero, false) if no further occurrences exist.
func (r *Recurrence) NextOccurrence(after time.Time) (time.Time, bool) {
	switch r.Type {
	case RecurrenceDaily:
		return after.AddDate(0, 0, r.IntervalDays), true

	case RecurrenceMonthly:
		next := time.Date(
			after.Year(), after.Month()+1, r.MonthDay,
			after.Hour(), after.Minute(), after.Second(), 0, after.Location(),
		)
		return next, true

	case RecurrenceSpecificDates:
		loc := after.Location()
		h, m, s := after.Hour(), after.Minute(), after.Second()
		var earliest time.Time
		for _, d := range r.Dates {
			parsed, _ := time.ParseInLocation("2006-01-02", d, loc)
			candidate := time.Date(parsed.Year(), parsed.Month(), parsed.Day(), h, m, s, 0, loc)
			if !candidate.After(after) {
				continue
			}
			if earliest.IsZero() || candidate.Before(earliest) {
				earliest = candidate
			}
		}
		if earliest.IsZero() {
			return time.Time{}, false
		}
		return earliest, true

	case RecurrenceEvenOdd:
		candidate := after.AddDate(0, 0, 1)
		for i := 0; i < 60; i++ {
			day := candidate.Day()
			if r.Parity == ParityEven && day%2 == 0 {
				return candidate, true
			}
			if r.Parity == ParityOdd && day%2 != 0 {
				return candidate, true
			}
			candidate = candidate.AddDate(0, 0, 1)
		}
	}
	return time.Time{}, false
}

// Task is the core domain entity.
type Task struct {
	ID          int64       `json:"id"`
	Title       string      `json:"title"`
	Description string      `json:"description"`
	Status      Status      `json:"status"`
	ScheduledAt *time.Time  `json:"scheduled_at,omitempty"`
	Recurrence  *Recurrence `json:"recurrence,omitempty"`
	CreatedAt   time.Time   `json:"created_at"`
	UpdatedAt   time.Time   `json:"updated_at"`
}

// CreateTaskInput carries data for creating a new task.
type CreateTaskInput struct {
	Title       string
	Description string
	Status      Status
	ScheduledAt *time.Time
	Recurrence  *Recurrence
}

// UpdateTaskInput carries fields to be modified.
// Nil pointer means "leave unchanged".
type UpdateTaskInput struct {
	Title            *string
	Description      *string
	Status           *Status
	ScheduledAt      *time.Time
	ClearScheduledAt bool
	Recurrence       *Recurrence
	ClearRecurrence  bool
}

// ListTasksFilter provides optional server-side filtering.
type ListTasksFilter struct {
	Status *Status
}

// TaskRepository is the persistence port.
type TaskRepository interface {
	Create(ctx context.Context, input CreateTaskInput) (*Task, error)
	GetByID(ctx context.Context, id int64) (*Task, error)
	List(ctx context.Context, filter ListTasksFilter) ([]*Task, error)
	Update(ctx context.Context, id int64, input UpdateTaskInput) (*Task, error)
	Delete(ctx context.Context, id int64) error
}
