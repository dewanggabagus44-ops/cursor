package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strconv"

	"example.com/go-sample/internal/todo"
)

type handlers struct {
	logger *log.Logger
	store  todo.Store
}

func (h *handlers) healthz(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (h *handlers) listTodos(w http.ResponseWriter, r *http.Request) {
	items, err := h.store.List()
	if err != nil {
		h.internalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"todos": items})
}

func (h *handlers) createTodo(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Title string `json:"title"`
	}
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", err.Error())
		return
	}

	item, err := h.store.Create(req.Title)
	if err != nil {
		if errors.Is(err, todo.ErrInvalid) {
			writeError(w, http.StatusBadRequest, "invalid_input", "title is required")
			return
		}
		h.internalError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

func (h *handlers) getTodo(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_id", "id must be an integer")
		return
	}

	item, err := h.store.Get(id)
	if err != nil {
		if errors.Is(err, todo.ErrNotFound) {
			writeError(w, http.StatusNotFound, "not_found", "todo not found")
			return
		}
		h.internalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (h *handlers) patchTodo(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_id", "id must be an integer")
		return
	}

	var req struct {
		Title *string `json:"title"`
		Done  *bool   `json:"done"`
	}
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", err.Error())
		return
	}
	if req.Title == nil && req.Done == nil {
		writeError(w, http.StatusBadRequest, "invalid_input", "provide at least one of: title, done")
		return
	}

	item, err := h.store.Update(id, todo.Patch{
		Title: req.Title,
		Done:  req.Done,
	})
	if err != nil {
		switch {
		case errors.Is(err, todo.ErrNotFound):
			writeError(w, http.StatusNotFound, "not_found", "todo not found")
		case errors.Is(err, todo.ErrInvalid):
			writeError(w, http.StatusBadRequest, "invalid_input", "invalid patch")
		default:
			h.internalError(w, err)
		}
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (h *handlers) deleteTodo(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_id", "id must be an integer")
		return
	}

	if err := h.store.Delete(id); err != nil {
		if errors.Is(err, todo.ErrNotFound) {
			writeError(w, http.StatusNotFound, "not_found", "todo not found")
			return
		}
		h.internalError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *handlers) internalError(w http.ResponseWriter, err error) {
	if h.logger != nil {
		h.logger.Printf("internal error: %v", err)
	}
	writeError(w, http.StatusInternalServerError, "internal", "internal server error")
}

func parseID(r *http.Request) (int64, error) {
	return strconv.ParseInt(r.PathValue("id"), 10, 64)
}

func readJSON(r *http.Request, dst any) error {
	defer r.Body.Close()

	dec := json.NewDecoder(io.LimitReader(r.Body, 1<<20)) // 1 MiB
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return err
	}
	if dec.More() {
		return errors.New("unexpected extra JSON values")
	}
	return nil
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, map[string]any{
		"error": map[string]any{
			"code":    code,
			"message": message,
		},
	})
}
