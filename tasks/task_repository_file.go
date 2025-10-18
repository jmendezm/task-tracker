package tasks

import (
	"encoding/json"
	"errors"
	"os"
	"time"
)

type TaskRepositoryFile struct {
	filePath string
}

func NewTaskRepositoryFile(filePath string) TaskRepository {
	return &TaskRepositoryFile{
		filePath: filePath,
	}
}

func (r *TaskRepositoryFile) Save(t *Task) (*Task, error) {
	f, err := os.ReadFile(r.filePath)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	var tasks []*Task
	json.Unmarshal(f, &tasks)
	lastId := 0
	taskUpdated := false
	for i, tsk := range tasks {
		if tsk.Id == t.Id {
			tasks[i] = t
			taskUpdated = true
			break
		}
		if tsk.Id > lastId {
			lastId = tsk.Id
		}
	}
	if !taskUpdated {
		t.Id = lastId + 1
	}
	tasks = append(tasks, t)
	f, _ = json.Marshal(tasks)
	if err = os.WriteFile(r.filePath, f, 0644); err != nil {
		return nil, err
	}
	return t, nil
}

func (r *TaskRepositoryFile) GetAll() ([]*Task, error) {
	f, err := os.ReadFile(r.filePath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return []*Task{}, nil
		}
		return nil, err
	}
	var tasks []*Task
	json.Unmarshal(f, &tasks)
	return tasks, nil
}

func (r *TaskRepositoryFile) Update(id int, desc string) error {
	f, err := os.ReadFile(r.filePath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return errors.New("task not exists")
		}
		return err
	}
	var tasks []*Task
	json.Unmarshal(f, &tasks)
	taskUpdated := false
	for i, tsk := range tasks {
		if tsk.Id == id {
			tasks[i].Description = desc
			tasks[i].UpdatedAt = time.Now().Unix()
			taskUpdated = true
			break
		}
	}
	if !taskUpdated {
		return errors.New("task not exists")
	}
	f, _ = json.Marshal(tasks)
	if err = os.WriteFile(r.filePath, f, 0644); err != nil {
		return err
	}
	return nil
}

func (r *TaskRepositoryFile) UpdateStatus(id int, status TaskStatus) error {
	f, err := os.ReadFile(r.filePath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return errors.New("task not exists")
		}
		return err
	}
	var tasks []*Task
	json.Unmarshal(f, &tasks)
	taskUpdated := false
	for i, tsk := range tasks {
		if tsk.Id == id {
			tasks[i].Status = status
			tasks[i].UpdatedAt = time.Now().Unix()
			taskUpdated = true
			break
		}
	}
	if !taskUpdated {
		return errors.New("task not exists")
	}
	f, _ = json.Marshal(tasks)
	if err = os.WriteFile(r.filePath, f, 0644); err != nil {
		return err
	}
	return nil
}

func (r *TaskRepositoryFile) Delete(id int) error {
	f, err := os.ReadFile(r.filePath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return errors.New("task not exists")
		}
		return err
	}
	var tasks []*Task
	json.Unmarshal(f, &tasks)
	newTasks := make([]*Task, 0)
	for _, tsk := range tasks {
		if tsk.Id != id {
			newTasks = append(newTasks, tsk)
		}
	}
	f, _ = json.Marshal(newTasks)
	if err = os.WriteFile(r.filePath, f, 0644); err != nil {
		return err
	}
	return nil
}
