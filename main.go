package main

import (
	"fmt"
	"os"
	"strconv"

	"github.com/jmendezm/task-tracker/tasks"
)

func main() {

	taskRepo := tasks.NewTaskRepositoryFile("./tasks.json")
	taskService := tasks.NewTaskService(taskRepo)

	if len(os.Args) == 1 {
		CliHelp()
		return
	}

	args := os.Args[1:]
	switch args[0] {
	case "add":
		if len(args) < 2 {
			println("error: missing task description")
			return
		}
		t, err := taskService.Add(args[1])
		if err != nil {
			println("error adding task: ", err.Error())
			return
		}
		fmt.Printf("Task added successfully (ID: %d)\n", t.Id)
	case "list":
		if len(args) == 1 {
			tasks, err := taskService.GetAll()
			if err != nil {
				println("error getting tasks: ", err.Error())
				return
			}
			for _, t := range tasks {
				println(t.String())
			}
			return
		}
		status := tasks.TaskStatus(args[1])
		tasks, err := taskService.GetByStatus(status)
		if err != nil {
			println("error getting tasks: ", err.Error())
			return
		}
		for _, t := range tasks {
			println(t.String())
		}
	case "delete":
		if len(args) < 2 {
			println("error: missing task ID")
			return
		}
		idStr := args[1]
		id, err := strconv.ParseInt(idStr, 10, 32)
		if err != nil {
			return
		}
		err = taskService.Delete(int(id))
		if err != nil {
			println("error deleting task: ", err.Error())
			return
		}
	case "mark-done":
		if len(args) < 2 {
			println("error: missing task ID")
			return
		}
		idStr := args[1]
		id, err := strconv.ParseInt(idStr, 10, 32)
		if err != nil {
			return
		}
		err = taskService.MarkAsDone(int(id))
		if err != nil {
			println("error deleting task: ", err.Error())
			return
		}
	case "mark-in-progress":
		if len(args) < 2 {
			println("error: missing task ID")
			return
		}
		idStr := args[1]
		id, err := strconv.ParseInt(idStr, 10, 32)
		if err != nil {
			return
		}
		err = taskService.MarkAsInProgress(int(id))
		if err != nil {
			println("error deleting task: ", err.Error())
			return
		}
	case "update":
		if len(args) < 3 {
			println("error: missing parameters")
			return
		}
		idStr := args[1]
		id, err := strconv.ParseInt(idStr, 10, 32)
		if err != nil {
			println("error: task not found")
			return
		}
		newDesc := args[2]
		err = taskService.Update(int(id), newDesc)
		if err != nil {
			println("error updating task: ", err.Error())
			return
		}
	default:
		CliHelp()
	}
}
