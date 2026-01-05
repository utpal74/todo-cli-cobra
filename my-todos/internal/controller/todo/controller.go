package todo

import (
	"context"
	"errors"

	"github.com/utpal74/my-todos/model"
)

// ErrNotFound indicates that the requested task was not found.
var ErrNotFound = errors.New("not found")

type todoRepository interface {
	ListTask(context.Context) ([]*model.Task, error)
	CreateTask(context.Context, string, string) error
	DeleteTask(context.Context, int) error
}

// Controller handles business logic for todo operations.
type Controller struct {
	repo todoRepository
}

// New creates a new Controller instance.
func New(repo todoRepository) *Controller {
	return &Controller{repo}
}

// ListTask retrieves all tasks through the controller.
func (ctrl *Controller) ListTask(ctx context.Context) ([]*model.Task, error) {
	return ctrl.repo.ListTask(ctx)
}

// CreateTask creates a new task through the controller.
func (ctrl *Controller) CreateTask(ctx context.Context, title, description string) error {
	return ctrl.repo.CreateTask(ctx, title, description)
}

func (ctrl *Controller) DeleteTask(ctx context.Context, id int) error {
	return ctrl.repo.DeleteTask(ctx, id)
}
