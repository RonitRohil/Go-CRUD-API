package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/ronitrohil/go-crud-api/internal/models"
	"github.com/ronitrohil/go-crud-api/internal/repository"
)

// fakeTaskRepository is an in-memory stand-in for PostgresTaskRepository.
// Because TaskHandler depends on the repository.TaskRepository INTERFACE
// (not the concrete Postgres struct), this fake satisfies it with zero
// mocking framework — this is the payoff of the pattern from Go-Notes/02.
type fakeTaskRepository struct {
	tasks  map[int]models.Task
	nextID int
}

func newFakeTaskRepository() *fakeTaskRepository {
	return &fakeTaskRepository{tasks: make(map[int]models.Task), nextID: 1}
}

func (f *fakeTaskRepository) Create(ctx context.Context, input models.CreateTaskInput) (*models.Task, error) {
	t := models.Task{
		ID:          f.nextID,
		Title:       input.Title,
		Description: input.Description,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	f.tasks[t.ID] = t
	f.nextID++
	return &t, nil
}

func (f *fakeTaskRepository) GetByID(ctx context.Context, id int) (*models.Task, error) {
	t, ok := f.tasks[id]
	if !ok {
		return nil, repository.ErrTaskNotFound
	}
	return &t, nil
}

func (f *fakeTaskRepository) List(ctx context.Context) ([]models.Task, error) {
	out := make([]models.Task, 0, len(f.tasks))
	for _, t := range f.tasks {
		out = append(out, t)
	}
	return out, nil
}

func (f *fakeTaskRepository) Update(ctx context.Context, id int, input models.UpdateTaskInput) (*models.Task, error) {
	t, ok := f.tasks[id]
	if !ok {
		return nil, repository.ErrTaskNotFound
	}
	if input.Title != nil {
		t.Title = *input.Title
	}
	if input.Description != nil {
		t.Description = *input.Description
	}
	if input.Done != nil {
		t.Done = *input.Done
	}
	t.UpdatedAt = time.Now()
	f.tasks[id] = t
	return &t, nil
}

func (f *fakeTaskRepository) Delete(ctx context.Context, id int) error {
	if _, ok := f.tasks[id]; !ok {
		return repository.ErrTaskNotFound
	}
	delete(f.tasks, id)
	return nil
}

func TestCreateTaskHandler(t *testing.T) {
	repo := newFakeTaskRepository()
	h := NewTaskHandler(repo)

	body := bytes.NewBufferString(`{"title":"Learn Go","description":"finish the CRUD app"}`)
	req := httptest.NewRequest(http.MethodPost, "/tasks", body)
	w := httptest.NewRecorder()

	h.Create(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("expected status %d, got %d", http.StatusCreated, w.Code)
	}

	var got models.Task
	if err := json.NewDecoder(w.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if got.Title != "Learn Go" {
		t.Errorf("expected title %q, got %q", "Learn Go", got.Title)
	}
}

func TestCreateTaskHandler_MissingTitle(t *testing.T) {
	repo := newFakeTaskRepository()
	h := NewTaskHandler(repo)

	body := bytes.NewBufferString(`{"description":"no title"}`)
	req := httptest.NewRequest(http.MethodPost, "/tasks", body)
	w := httptest.NewRecorder()

	h.Create(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, w.Code)
	}
}

func TestGetTaskHandler_NotFound(t *testing.T) {
	repo := newFakeTaskRepository()
	h := NewTaskHandler(repo)

	req := httptest.NewRequest(http.MethodGet, "/tasks/999", nil)
	req.SetPathValue("id", "999")
	w := httptest.NewRecorder()

	h.Get(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected status %d, got %d", http.StatusNotFound, w.Code)
	}
}

func TestUpdateTaskHandler_PartialUpdate(t *testing.T) {
	repo := newFakeTaskRepository()
	h := NewTaskHandler(repo)

	created, _ := repo.Create(context.Background(), models.CreateTaskInput{Title: "Original", Description: "desc"})

	doneTrue := true
	input := models.UpdateTaskInput{Done: &doneTrue} // only flipping Done — title/description must stay unchanged
	payload, _ := json.Marshal(input)

	req := httptest.NewRequest(http.MethodPut, "/tasks/1", bytes.NewReader(payload))
	req.SetPathValue("id", "1")
	w := httptest.NewRecorder()

	h.Update(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, w.Code)
	}

	var got models.Task
	json.NewDecoder(w.Body).Decode(&got)
	if !got.Done {
		t.Errorf("expected done=true after partial update")
	}
	if got.Title != created.Title {
		t.Errorf("expected title to remain %q, got %q", created.Title, got.Title)
	}
}

func TestDeleteTaskHandler(t *testing.T) {
	repo := newFakeTaskRepository()
	h := NewTaskHandler(repo)

	repo.Create(context.Background(), models.CreateTaskInput{Title: "To delete"})

	req := httptest.NewRequest(http.MethodDelete, "/tasks/1", nil)
	req.SetPathValue("id", "1")
	w := httptest.NewRecorder()

	h.Delete(w, req)

	if w.Code != http.StatusNoContent {
		t.Fatalf("expected status %d, got %d", http.StatusNoContent, w.Code)
	}

	if _, err := repo.GetByID(context.Background(), 1); err == nil {
		t.Errorf("expected task to be deleted")
	}
}
