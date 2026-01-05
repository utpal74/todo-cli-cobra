package model

import "time"

// Task presents the task information.
type Task struct {
	// ID is the unique identifier for the task.
	ID int `json:"id,omitempty"`
	// Title is the title of the task.
	Title string `json:"title"`
	// Description is the detailed description of the task.
	Description string `json:"description"`
	// Assignee is the person assigned to the task.
	Assignee string `json:"assignee"`
	// Priority is the priority level of the task.
	Priority string `json:"priority"`
	// CreatedAt is the timestamp when the task was created.
	CreatedAt time.Time `json:"created_at,omitempty"`
}
