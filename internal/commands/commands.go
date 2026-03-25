package commands

import (
	"CLI-Task-Tracker/internal/model"
	"CLI-Task-Tracker/internal/store"
	"fmt"
	"time"
)

func nextID(filename string) (int, error) {
	tasks, err := store.ReadFile(filename)
	if err != nil {
		return 0, err
	}

	maxID := 0

	for _, task := range tasks {
		if task.ID > maxID {
			maxID = task.ID
		}
	}
	return maxID + 1, nil
}

func CreateTask(filename string, description string) error {

	id, err := nextID(filename)

	if err != nil {
		return err
	}

	task := model.Task{
		ID:          id,
		Description: description,
		Status:      model.StatusToDo,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	return store.WriteFile(filename, task)
}

func EditDescription(filename string, ID int, description string) error {
	tasks, err := store.ReadFile(filename)
	if err != nil {
		return err
	}

	var update model.Task
	found := false

	for i := range tasks {
		if tasks[i].ID == ID {
			tasks[i].Description = description
			tasks[i].UpdatedAt = time.Now()
			update = tasks[i]
			found = true
			break
		}
	}
	if !found {
		return fmt.Errorf("Task with ID: %d not found", ID)
	}
	return store.WriteEditTask(filename, update)
}

func UpdateStatus(filename string, ID int, status model.Status) error {
	tasks, err := store.ReadFile(filename)
	if err != nil {
		return err
	}

	var update model.Task
	found := false

	if err = status.Validate(); err != nil {
		return err
	}

	for i := range tasks {
		if tasks[i].ID == ID {
			tasks[i].Status = status
			tasks[i].UpdatedAt = time.Now()
			update = tasks[i]
			found = true
			break
		}
	}
	if !found {
		return fmt.Errorf("task with ID: %d not found", ID)
	}
	return store.WriteEditTask(filename, update)
}

func DeleteTask(filename string, ID int) error {
	tasks, err := store.ReadFile(filename)
	if err != nil {
		return err
	}
	found := false
	for i := range tasks {
		if tasks[i].ID == ID {
			tasks = append(tasks[:i], tasks[i+1:]...)
			found = true
			break
		}
	}
	if !found {
		return fmt.Errorf("task with ID: %d not found", ID)
	}

	return store.WriteAllTasks(filename, tasks)

}

func PrintTasks(filename string) error {
	tasks, err := store.ReadFile(filename)
	if err != nil {
		return err
	}
	if len(tasks) == 0 {
		fmt.Println("No tasks found")
		return nil
	}
	fmt.Printf("%-7s %-20s %-20s %-20s %s\n", "ID", "STATUS", "CREATED_AT", "UPDATED_AT", "DESCRIPTION")
	fmt.Println("----------------------------------------------" +
		"-----------------------------------------------------------------" +
		"------------------")
	for _, task := range tasks {
		fmt.Printf(
			"%-7d %-20s %-20s %-20s %s\n",
			task.ID,
			task.Status,
			task.CreatedAt.Format("2006-01-02 15:04"),
			task.UpdatedAt.Format("2006-01-02 15:04"),
			task.Description,
		)
	}
	return nil
}

func PrintTasksByStatus(filename string, status model.Status) error {
	tasks, err := store.ReadFile(filename)
	if err != nil {
		return err
	}
	if len(tasks) == 0 {
		fmt.Println("No tasks found")
		return nil
	}

	if err = status.Validate(); err != nil {
		return err
	}

	fmt.Printf("%-7s %-20s %-20s %-20s %s\n", "ID", "STATUS", "CREATED_AT", "UPDATED_AT", "DESCRIPTION")
	fmt.Println("----------------------------------------------" +
		"-----------------------------------------------------------------" +
		"------------------")
	cnt := 0
	for _, task := range tasks {
		if task.Status == status {
			fmt.Printf(
				"%-7d %-20s %-20s %-20s %s\n",
				task.ID,
				task.Status,
				task.CreatedAt.Format("2006-01-02 15:04"),
				task.UpdatedAt.Format("2006-01-02 15:04"),
				task.Description,
			)
			cnt++
		}
	}
	if cnt == 0 {
		fmt.Println("No tasks found")
		return nil
	}
	return nil
}

func DeleteFile(filename string) error {
	return store.DeleteFile(filename)
}
