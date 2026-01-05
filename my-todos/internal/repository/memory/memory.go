package memory

import (
	"context"
	"encoding/json"
	"log"
	"os"
	"time"

	fsdata "github.com/utpal74/my-todos/internal/data"
	"github.com/utpal74/my-todos/model"
)

const runtimeDir = "./data"
const runtimeFile = runtimeDir + "/runtime.json"

// Repository is an in-memory implementation of the task repository.
type Repository struct {
	data []*model.Task
}

// New creates a new in-memory repository instance.
func New() *Repository {
	data := make([]*model.Task, 0)

	if f, err := os.Open(runtimeFile); err == nil {
		defer f.Close()
		_ = json.NewDecoder(f).Decode(&data)
		return &Repository{data}
	}

	b, err := fsdata.FS.ReadFile("api/data.json")
	if err == nil {
		_ = json.Unmarshal(b, &data)
	}

	return &Repository{data}
}

// ListTask retrieves all tasks from the repository.
func (r *Repository) ListTask(ctx context.Context) ([]*model.Task, error) {
	return r.data, nil
}

// CreateTask adds a new task to the repository.
func (r *Repository) CreateTask(ctx context.Context, title, description string) error {
	var task = &model.Task{
		ID:          len(r.data) + 1,
		Title:       title,
		Description: description,
		CreatedAt:   time.Now(),
	}

	r.data = append(r.data, task)
	if err := r.save(); err != nil {
		log.Printf("failed to persist data: %v", err)
		return err
	}
	return nil
}

// DeleteTask removes a task based on id.
func (r *Repository) DeleteTask(ctx context.Context, id int) error {
	log.Printf("request received for id %d\n",id)
	for i, task := range r.data {
		log.Printf("checking for task id %d\n",task.ID)
		if task.ID == id {
			r.data = append(r.data[:i], r.data[i+1:]...)
			log.Printf("matches!!!, updated tasks %v\n",r.data)
			return r.save()
		}
	}
	return nil
}

func (r *Repository) save() error {
	if err := os.MkdirAll("data", 0755); err != nil {
		return err
	}
	f, err := os.Create(runtimeFile)
	if err != nil {
		return err
	}
	defer f.Close()
	return json.NewEncoder(f).Encode(r.data)
}
