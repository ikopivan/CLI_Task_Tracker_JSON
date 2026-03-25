package main

import (
	"CLI-Task-Tracker/internal/commands"
	"CLI-Task-Tracker/internal/model"
	"CLI-Task-Tracker/internal/store"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

const filename = "tasks.json"

func main() {
	args := os.Args

	if len(args) < 2 {
		os.Exit(1)
	}

	cmd := args[1]

	switch cmd {
	case "createFile":
		store.CreateFile("tasks.json")
		fmt.Println("Created tasks.json")

	case "createTask":
		if len(args) < 3 {
			fmt.Println("Not enough arguments")
			break
		}
		description := strings.Join(args[2:], " ")
		if err := commands.CreateTask(filename, description); err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
		fmt.Println("task created")

	case "updateDescription":
		if len(args) < 3 {
			fmt.Println("Not enough arguments")
			break
		}
		ID, err := strconv.Atoi(args[2])
		if err != nil {
			fmt.Println(err)
		}
		description := strings.Join(args[3:], " ")
		if err := commands.EditDescription(filename, ID, description); err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
		fmt.Println("description updated")

	case "updateStatus":
		if len(args) < 3 {
			fmt.Println("Not enough arguments")
			break
		}
		status, err := parseStatus(args[3])
		if err != nil {
			fmt.Println(err)
		}
		if status == model.StatusInvalid {
			fmt.Println("Invalid status")
			break
		}
		ID, err := strconv.Atoi(args[2])
		if err != nil {
			fmt.Println(err)
		}
		if err := commands.UpdateStatus(filename, ID, status); err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
		fmt.Println("status updated")

	case "deleteTask":
		if len(args) < 3 {
			fmt.Println("Not enough arguments")
			break
		}
		ID, err := strconv.Atoi(args[2])
		if err != nil {
			fmt.Println(err)
		}
		if err := commands.DeleteTask(filename, ID); err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
		fmt.Println("task deleted")

	case "printTasks":
		if len(args) < 2 {
			fmt.Println("Not enough arguments")
			break
		}
		if err := commands.PrintTasks(filename); err != nil {
			fmt.Println(err)
			os.Exit(1)
		}

	case "printTasksByStatus":
		if len(args) < 3 {
			fmt.Println("Not enough arguments")
		}
		status, err := parseStatus(args[2])
		if err != nil {
			fmt.Println(err)
		}

		if err := commands.PrintTasksByStatus(filename, status); err != nil {
			fmt.Println(err)
			os.Exit(1)
		}

	case "deleteFile":
		if len(args) < 3 {
			fmt.Println("Not enough arguments")
		}
		store.DeleteFile("tasks.json")
		fmt.Println("file deleted")
	}

}

func parseStatus(status string) (model.Status, error) {
	switch status {
	case "todo":
		return model.StatusToDo, nil
	case "inprogress":
		return model.StatusInProgress, nil
	case "done":
		return model.StatusDone, nil
	default:
		return model.StatusInvalid, errors.New("Invalid status")
	}
}
