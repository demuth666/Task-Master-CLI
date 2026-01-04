package task

import (
	"fmt"
	"sync"
	"time"
)

type Priority int

const (
	Low Priority = iota + 1
	Medium
	High
)

var (
	counter int
	mu      sync.Mutex
)

type Task struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Project     string    `json:"project"`
	Priority    Priority  `json:"priority"`
	DueDate     time.Time `json:"due_date"`
	CreatedAt   time.Time `json:"created_at"`
	CompletedAt time.Time `json:"completed_at"`
	TimeSpent   int64     `json:"time_spent"`
}

func NewTask(id, title, description, project string, priority Priority, dueDate time.Time) *Task {
	return &Task{
		ID:          id,
		Title:       title,
		Description: description,
		Project:     project,
		Priority:    priority,
		DueDate:     dueDate,
		CreatedAt:   time.Now(),
	}
}

func (t *Task) IsOverDue() bool {
	return !t.CompletedAt.IsZero() && time.Now().After(t.DueDate)
}

func (t *Task) Complete() {
	t.CompletedAt = time.Now()
}

func (t *Task) AddTime(minutes int64) {
	t.TimeSpent += minutes
}

func (t *Task) String() string {
	status := "Pending"
	if !t.CompletedAt.IsZero() {
		status = "Completed"
	} else if t.IsOverDue() {
		status = "Overdue"
	}

	return fmt.Sprintf("%s %s [%s] Due: %s (%d min spent)",
		status,
		t.Title,
		t.Project,
		t.DueDate.Format("2006-01-02"),
		t.TimeSpent)
}
