// Package models holds the domain structs that map to database rows and
// double as the shapes we serialize to/from JSON in the API.
package models

import "time"

// Task is a single to-do item. Struct tags control the JSON key names so
// our Go field naming (PascalCase, required for export) can stay idiomatic
// while the API speaks snake_case, which is the more common REST convention.
type Task struct {
	ID          int       `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description,omitempty"`
	Done        bool      `json:"done"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// CreateTaskInput is the shape we accept on POST /tasks. Keeping input
// shapes separate from the Task model means the API surface (what a client
// is allowed to send) can evolve independently of the DB schema.
type CreateTaskInput struct {
	Title       string `json:"title"`
	Description string `json:"description"`
}

// UpdateTaskInput is the shape we accept on PUT /tasks/{id}. Pointer fields
// let us distinguish "field not sent" (nil) from "field explicitly set to
// its zero value" (e.g. Done=false vs Done not provided at all) for partial
// updates — see note 05 in Go-Notes for why this matters.
type UpdateTaskInput struct {
	Title       *string `json:"title"`
	Description *string `json:"description"`
	Done        *bool   `json:"done"`
}
