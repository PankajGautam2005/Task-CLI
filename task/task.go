// Package task holds the Task type and the business rules for changing a list of tasks.
package task

import (
	"errors"
	"fmt"
	"strings"
)

// Task is a single to-do item.
type Task struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	Done  bool   `json:"done"`
}

// Add appends a new task with the next free ID and returns the updated list
// together with the new task.
func Add(tasks []Task, title string) ([]Task, Task, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return tasks, Task{}, errors.New("title must not be empty")
	}

	// Use max ID + 1 so IDs are never reused after a delete.
	maxID := 0
	for _, t := range tasks {
		if t.ID > maxID {
			maxID = t.ID
		}
	}

	t := Task{ID: maxID + 1, Title: title}
	return append(tasks, t), t, nil
}

// Complete marks the task with the given ID as done.
func Complete(tasks []Task, id int) error {
	for i := range tasks {
		if tasks[i].ID == id {
			tasks[i].Done = true
			return nil
		}
	}
	return fmt.Errorf("task %d not found", id)
}

// Delete removes the task with the given ID and returns the updated list.
func Delete(tasks []Task, id int) ([]Task, error) {
	for i, t := range tasks {
		if t.ID == id {
			return append(tasks[:i], tasks[i+1:]...), nil
		}
	}
	return tasks, fmt.Errorf("task %d not found", id)
}

// Filter returns the tasks matching status: "all", "pending" or "done".
func Filter(tasks []Task, status string) ([]Task, error) {
	var result []Task
	switch status {
	case "all":
		return tasks, nil
	case "pending":
		for _, t := range tasks {
			if !t.Done {
				result = append(result, t)
			}
		}
	case "done":
		for _, t := range tasks {
			if t.Done {
				result = append(result, t)
			}
		}
	default:
		return nil, fmt.Errorf("invalid filter %q (use all, pending or done)", status)
	}
	return result, nil
}
