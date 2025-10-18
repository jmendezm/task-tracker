package tasks

import (
	"errors"
	"time"
)

type TaskService struct {
	repo TaskRepository
}

func NewTaskService(taskRepo TaskRepository) *TaskService {
	return &TaskService{
		repo: taskRepo,
	}
}

func (s *TaskService) Add(description string) (*Task, error) {
	if description == "" {
		return nil, errors.New("description can not be empty")
	}
	t := &Task{
		Id:          -1,
		Description: description,
		Status:      ToDo,
		CreatedAt:   time.Now().Unix(),
		UpdatedAt:   time.Now().Unix(),
	}
	return s.repo.Save(t)
}

func (s *TaskService) GetAll() ([]*Task, error) {
	return s.repo.GetAll()
}

func (s *TaskService) GetByStatus(status TaskStatus) ([]*Task, error) {
	tasks, err := s.repo.GetAll()
	if err != nil {
		return nil, err
	}
	res := make([]*Task, 0)
	for _, t := range tasks {
		if t.Status == status {
			res = append(res, t)
		}
	}
	return res, nil
}

func (s *TaskService) Update(id int, description string) error {
	return s.repo.Update(id, description)
}

func (s *TaskService) MarkAsDone(id int) error {
	return s.repo.UpdateStatus(id, Done)
}

func (s *TaskService) MarkAsInProgress(id int) error {
	return s.repo.UpdateStatus(id, InProgress)
}

func (s *TaskService) Delete(id int) error {
	return s.repo.Delete(id)
}
