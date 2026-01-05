package httpapi

import (
	"log"
	"net/http"

	"example.com/go-sample/internal/todo"
)

type Config struct {
	Logger *log.Logger
	Store  todo.Store
}

func NewHandler(cfg Config) http.Handler {
	h := &handlers{
		logger: cfg.Logger,
		store:  cfg.Store,
	}
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", h.healthz)

	mux.HandleFunc("GET /todos", h.listTodos)
	mux.HandleFunc("POST /todos", h.createTodo)

	mux.HandleFunc("GET /todos/{id}", h.getTodo)
	mux.HandleFunc("PATCH /todos/{id}", h.patchTodo)
	mux.HandleFunc("DELETE /todos/{id}", h.deleteTodo)

	return mux
}
