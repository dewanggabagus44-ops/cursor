package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"example.com/go-sample/internal/todo"
)

func TestHandler_CreateAndListTodos(t *testing.T) {
	store := todo.NewMemoryStore(func() time.Time { return time.Date(2026, 1, 5, 0, 0, 0, 0, time.UTC) })
	h := NewHandler(Config{Store: store})

	// Create
	createReq := httptest.NewRequest(http.MethodPost, "/todos", bytes.NewBufferString(`{"title":"write tests"}`))
	createReq.Header.Set("Content-Type", "application/json")
	createRec := httptest.NewRecorder()
	h.ServeHTTP(createRec, createReq)
	if createRec.Code != http.StatusCreated {
		t.Fatalf("POST /todos: expected %d, got %d, body=%s", http.StatusCreated, createRec.Code, createRec.Body.String())
	}
	var created todo.Todo
	if err := json.NewDecoder(createRec.Body).Decode(&created); err != nil {
		t.Fatalf("decode created: %v", err)
	}
	if created.ID == 0 || created.Title != "write tests" {
		t.Fatalf("unexpected created: %+v", created)
	}

	// List
	listReq := httptest.NewRequest(http.MethodGet, "/todos", nil)
	listRec := httptest.NewRecorder()
	h.ServeHTTP(listRec, listReq)
	if listRec.Code != http.StatusOK {
		t.Fatalf("GET /todos: expected %d, got %d, body=%s", http.StatusOK, listRec.Code, listRec.Body.String())
	}
	var listResp struct {
		Todos []todo.Todo `json:"todos"`
	}
	if err := json.NewDecoder(listRec.Body).Decode(&listResp); err != nil {
		t.Fatalf("decode list: %v", err)
	}
	if len(listResp.Todos) != 1 {
		t.Fatalf("expected 1 todo, got %d", len(listResp.Todos))
	}
	if listResp.Todos[0].ID != created.ID {
		t.Fatalf("expected ID %d, got %d", created.ID, listResp.Todos[0].ID)
	}
}

func TestHandler_Healthz(t *testing.T) {
	h := NewHandler(Config{Store: todo.NewMemoryStore(time.Now)})

	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /healthz: expected %d, got %d", http.StatusOK, rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct == "" {
		t.Fatalf("expected Content-Type to be set")
	}
}
