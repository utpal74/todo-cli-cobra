package repository

import "errors"

// ErrNotFound indicates that the requested task was not found.
var ErrNotFound = errors.New("task not found")
