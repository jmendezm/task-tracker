package tasks

type TaskRepository interface {
	Save(*Task) (*Task, error)
	GetAll() ([]*Task, error)
	Update(id int, description string) error
	UpdateStatus(id int, status TaskStatus) error
	Delete(id int) error
}
