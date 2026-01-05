package http

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/utpal74/my-todos/internal/controller/todo"
	"github.com/utpal74/my-todos/model"
)

// Handler manages HTTP requests for todo operations.
type Handler struct {
	ctrl *todo.Controller
}

// New creates a new Handler instance.
func New(ctrl *todo.Controller) *Handler {
	return &Handler{ctrl}
}

// ListHandler handles requests to list all tasks.
func (h *Handler) ListHandler(w http.ResponseWriter, r *http.Request) {
	tasks, err := h.ctrl.ListTask(r.Context())
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	if err := json.NewEncoder(w).Encode(&tasks); err != nil {
		log.Printf("error in json encoding: %v\n", err)
	}
}

// SaveHandler handles requests to save a new task.
func (h *Handler) SaveHandler(w http.ResponseWriter, r *http.Request) {
	var t model.Task
	if err := json.NewDecoder(r.Body).Decode(&t); err != nil {
		fmt.Printf("error decoding : %v\n", err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	if err := h.ctrl.CreateTask(r.Context(), t.Title, t.Description); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusCreated)
	w.Write([]byte("content created"))
}

// DeleteHandler handles the delete request for a todo.
func (h *Handler) DeleteHandler(w http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodDelete {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	parts := strings.Split(strings.Trim(req.URL.Path,"/"),"/")
	if len(parts)!=2 || parts[0] != "tasks" {
		http.Error(w, "invalid path", http.StatusBadRequest)
		return
	}
	id, err := strconv.Atoi(parts[1])
	if err != nil {
		http.Error(w, "invalid task id", http.StatusBadRequest)
		return
	}
	if err := h.ctrl.DeleteTask(req.Context(), id); err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
