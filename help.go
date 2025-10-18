package main

import "fmt"

var arguments = []struct {
	Argument    string
	Description string
}{
	{
		Argument:    "help",
		Description: "Show this help",
	},
	{
		Argument:    "add \"<task description>\"",
		Description: "Add a new task with a description",
	},
	{
		Argument:    "delete <task_id>",
		Description: "Delete a task",
	},
	{
		Argument:    "update <task_id> \"<task new description>\"",
		Description: "Update a task description",
	},
	{
		Argument:    "mark-done <task_id>",
		Description: "Update a task to status done",
	},
	{
		Argument:    "mark-in-progress <task_id>",
		Description: "Update a task to status in-progress",
	},
	{
		Argument:    "list",
		Description: "List all tasks",
	},
	{
		Argument:    "list <task_status>",
		Description: "List all tasks by status",
	},
}

func CliHelp() {
	for _, arg := range arguments {
		fmt.Printf("task-cli %s\n	%s\n\n", arg.Argument, arg.Description)
	}
}
