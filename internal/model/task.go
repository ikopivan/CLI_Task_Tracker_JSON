package model

import (
	"errors"
	"time"
)

type Status string

var ErrInvalidStatus = errors.New("invalid status")

type Task struct {
	ID          int
	Description string
	Status      Status
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

const (
	StatusInProgress Status = "in_progress"
	StatusDone       Status = "done"
	StatusToDo       Status = "to_do"
	StatusInvalid    Status = "invalid"
)

func (t Task) IsValidStatus() error {
	return t.Status.Validate()
}

func (s Status) IsValid() bool {
	switch s {
	case StatusInProgress, StatusDone, StatusToDo:
		return true
	default:
		return false
	}
}

func (s Status) Validate() error {
	if s.IsValid() == false {
		return ErrInvalidStatus
	}
	return nil
}
