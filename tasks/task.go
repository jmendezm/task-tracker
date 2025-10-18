package tasks

import (
	"fmt"
	"time"
)

type Task struct {
	Id          int        `json:"id"`          //A unique identifier for the task
	Description string     `json:"description"` // A short description of the task
	Status      TaskStatus `json:"status"`      // The status of the task (todo, in-progress, done)
	CreatedAt   int64      `json:"created_at"`  // The date and time when the task was created
	UpdatedAt   int64      `json:"updated_at"`  // The date and time when the task was last updated
}

func (t *Task) String() string {
	return fmt.Sprintf("Id: %d | Description: %s | Status: %s | CreatedAt: %s | UpdatedAt: %s ",
		t.Id, t.Description, t.Status,
		time.Unix(t.CreatedAt, 0).Format(time.DateTime), time.Unix(t.UpdatedAt, 0).Format(time.DateTime))
}
