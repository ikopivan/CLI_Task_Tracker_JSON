package store

import (
	"CLI-Task-Tracker/internal/model"
	"bytes"
	"encoding/json"
	"fmt"
	"os"
)

func IsFileExists(fileName string) (bool, error) {
	_, err := os.Stat(fileName)
	if os.IsNotExist(err) {
		return false, nil
	} else if err == nil {
		return true, nil
	} else {
		return false, err
	}
}

func CreateFile(filename string) error {
	exist, err := IsFileExists(filename)
	if err != nil {
		return err
	}
	if exist {
		return nil
	}

	return os.WriteFile(filename, []byte("[]"), 0644)
}

func ReadFile(filename string) ([]model.Task, error) {
	exist, err := IsFileExists(filename)

	if err != nil {
		return nil, err
	}
	if !exist {
		return []model.Task{}, err
	}

	data, err := os.ReadFile(filename)

	if err != nil {
		return nil, err
	}

	if len(bytes.TrimSpace(data)) == 0 {
		return []model.Task{}, nil
	}
	var tasks []model.Task

	err = json.Unmarshal(data, &tasks)

	if len(data) == 0 {
		return []model.Task{}, err
	}

	if err != nil {
		return nil, err
	}
	return tasks, nil

}

func WriteFile(filename string, t model.Task) error {
	exist, err := IsFileExists(filename)
	if err != nil {
		return err
	}

	if !exist {
		err = CreateFile(filename)
		if err != nil {
			return err
		}
	}

	tasks, err := ReadFile(filename)
	if err != nil {
		return err
	}

	tasks = append(tasks, t)

	data, err := json.MarshalIndent(tasks, "", "  ")

	if err != nil {
		return err
	}

	err = os.WriteFile(filename, data, 0644)
	if err != nil {
		return err
	}
	return nil
}

func DeleteFile(filename string) error {
	exist, err := IsFileExists(filename)
	if err != nil {
		return err
	}
	if !exist {
		return nil
	}
	err = os.Remove(filename)
	if err != nil {
		return err
	}
	return nil
}

func WriteEditTask(filename string, update model.Task) error {
	exist, err := IsFileExists(filename)
	if err != nil {
		return err
	}
	if !exist {
		return nil
	}
	tasks, err := ReadFile(filename)
	if err != nil {
		return err
	}

	found := false
	for i := range tasks {
		if tasks[i].ID == update.ID {
			tasks[i] = update
			found = true
			break
		}

	}

	if !found {
		return fmt.Errorf("Task with ID: %d not found", update.ID)
	}

	data, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		return err
	}
	err = os.WriteFile(filename, data, 0644)
	if err != nil {
		return err
	}
	return nil
}

func WriteAllTasks(filename string, tasks []model.Task) error {
	exist, err := IsFileExists(filename)
	if err != nil {
		return err
	}
	if !exist {
		return nil
	}
	data, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		return err
	}
	err = os.WriteFile(filename, data, 0644)
	if err != nil {
		return err
	}
	return nil
}
