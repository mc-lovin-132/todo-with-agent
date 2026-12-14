package domain

import "errors"

type Task struct {
	ID          int64
	OwnerID     int64
	Title       string
	Description string
}

var (
	ErrTaskNotFound       = errors.New("task not found")
	ErrTaskAccessDenied   = errors.New("task access denied")
	ErrInvalidOwnerID     = errors.New("invalid owner id")
	ErrEmptyTitle         = errors.New("title is empty")
	ErrTitleTooLong       = errors.New("title is too long")
	ErrDescriptionTooLong = errors.New("description is too long")
	ErrInternal           = errors.New("internal error")
)
