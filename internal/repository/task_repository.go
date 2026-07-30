// Package repository defines the data-access boundary for tasks. The
// interface is declared here, next to the consumer's needs, and the
// PostgresTaskRepository is one implementation of it — this is the
// idiomatic Go pattern that lets handlers be unit-tested against a fake
// implementation with no mocking framework (see Go-Notes/02).
package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/ronitrohil/go-crud-api/internal/models"
)

// ErrTaskNotFound is a sentinel error — callers check for it with
// errors.Is, regardless of how many layers of fmt.Errorf("...: %w", err)
// wrapping sit between here and the handler.
var ErrTaskNotFound = errors.New("task not found")

// TaskRepository is the small interface handlers depend on. Keeping it
// narrow (just the operations a task handler actually needs) is what makes
// it easy to satisfy with a fake in tests.
type TaskRepository interface {
	Create(ctx context.Context, input models.CreateTaskInput) (*models.Task, error)
	GetByID(ctx context.Context, id int) (*models.Task, error)
	List(ctx context.Context) ([]models.Task, error)
	Update(ctx context.Context, id int, input models.UpdateTaskInput) (*models.Task, error)
	Delete(ctx context.Context, id int) error
}

// PostgresTaskRepository is the production implementation, backed by
// database/sql + lib/pq.
type PostgresTaskRepository struct {
	db *sql.DB
}

// NewPostgresTaskRepository wires a *sql.DB into a TaskRepository-satisfying
// struct. Returning the concrete type (not the interface) from a
// constructor is the idiomatic Go convention — callers can still assign it
// to a TaskRepository-typed variable.
func NewPostgresTaskRepository(db *sql.DB) *PostgresTaskRepository {
	return &PostgresTaskRepository{db: db}
}

func (r *PostgresTaskRepository) Create(ctx context.Context, input models.CreateTaskInput) (*models.Task, error) {
	const query = `
		INSERT INTO tasks (title, description, done, created_at, updated_at)
		VALUES ($1, $2, false, now(), now())
		RETURNING id, title, description, done, created_at, updated_at`

	var t models.Task
	err := r.db.QueryRowContext(ctx, query, input.Title, input.Description).
		Scan(&t.ID, &t.Title, &t.Description, &t.Done, &t.CreatedAt, &t.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("create task: %w", err)
	}
	return &t, nil
}

func (r *PostgresTaskRepository) GetByID(ctx context.Context, id int) (*models.Task, error) {
	const query = `
		SELECT id, title, description, done, created_at, updated_at
		FROM tasks WHERE id = $1`

	var t models.Task
	err := r.db.QueryRowContext(ctx, query, id).
		Scan(&t.ID, &t.Title, &t.Description, &t.Done, &t.CreatedAt, &t.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("get task %d: %w", id, ErrTaskNotFound)
		}
		return nil, fmt.Errorf("get task %d: %w", id, err)
	}
	return &t, nil
}

func (r *PostgresTaskRepository) List(ctx context.Context) ([]models.Task, error) {
	const query = `
		SELECT id, title, description, done, created_at, updated_at
		FROM tasks ORDER BY id ASC`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list tasks: %w", err)
	}
	defer rows.Close()

	tasks := make([]models.Task, 0)
	for rows.Next() {
		var t models.Task
		if err := rows.Scan(&t.ID, &t.Title, &t.Description, &t.Done, &t.CreatedAt, &t.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan task row: %w", err)
		}
		tasks = append(tasks, t)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate task rows: %w", err)
	}
	return tasks, nil
}

// Update applies a partial update. Only fields explicitly provided in
// input (non-nil pointers) are changed — COALESCE lets Postgres fall back
// to the existing column value when we pass NULL for an unset field.
func (r *PostgresTaskRepository) Update(ctx context.Context, id int, input models.UpdateTaskInput) (*models.Task, error) {
	const query = `
		UPDATE tasks
		SET title = COALESCE($1, title),
		    description = COALESCE($2, description),
		    done = COALESCE($3, done),
		    updated_at = now()
		WHERE id = $4
		RETURNING id, title, description, done, created_at, updated_at`

	var t models.Task
	err := r.db.QueryRowContext(ctx, query, input.Title, input.Description, input.Done, id).
		Scan(&t.ID, &t.Title, &t.Description, &t.Done, &t.CreatedAt, &t.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("update task %d: %w", id, ErrTaskNotFound)
		}
		return nil, fmt.Errorf("update task %d: %w", id, err)
	}
	return &t, nil
}

func (r *PostgresTaskRepository) Delete(ctx context.Context, id int) error {
	const query = `DELETE FROM tasks WHERE id = $1`

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("delete task %d: %w", id, err)
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("delete task %d: rows affected: %w", id, err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("delete task %d: %w", id, ErrTaskNotFound)
	}
	return nil
}
