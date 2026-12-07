// Command taskcli is a small to-do list manager.
package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"taskcli/store"
	"taskcli/task"
)

const usage = `usage:
  taskcli add "<title>"
  taskcli list [--filter=all|pending|done]
  taskcli complete <id>
  taskcli delete <id>`

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("missing command\n%s", usage)
	}

	path, err := store.DefaultPath()
	if err != nil {
		return err
	}
	tasks, err := store.Load(path)
	if err != nil {
		return err
	}

	cmd, rest := args[0], args[1:]
	switch cmd {
	case "add":
		if len(rest) != 1 {
			return fmt.Errorf("add takes exactly one argument: the title in quotes")
		}
		var t task.Task
		tasks, t, err = task.Add(tasks, rest[0])
		if err != nil {
			return err
		}
		if err := store.Save(path, tasks); err != nil {
			return err
		}
		fmt.Printf("Added task %d: %s\n", t.ID, t.Title)

	case "list":
		filter := "all"
		for _, a := range rest {
			value, ok := strings.CutPrefix(a, "--filter=")
			if !ok {
				return fmt.Errorf("unknown argument %q", a)
			}
			filter = value
		}
		shown, err := task.Filter(tasks, filter)
		if err != nil {
			return err
		}
		printTasks(shown)

	case "complete":
		id, err := parseID(rest)
		if err != nil {
			return err
		}
		if err := task.Complete(tasks, id); err != nil {
			return err
		}
		if err := store.Save(path, tasks); err != nil {
			return err
		}
		fmt.Printf("Completed task %d\n", id)

	case "delete":
		id, err := parseID(rest)
		if err != nil {
			return err
		}
		tasks, err = task.Delete(tasks, id)
		if err != nil {
			return err
		}
		if err := store.Save(path, tasks); err != nil {
			return err
		}
		fmt.Printf("Deleted task %d\n", id)

	default:
		return fmt.Errorf("unknown command %q\n%s", cmd, usage)
	}
	return nil
}

// parseID turns the single argument of complete/delete into an int.
func parseID(args []string) (int, error) {
	if len(args) != 1 {
		return 0, fmt.Errorf("expected exactly one task id")
	}
	id, err := strconv.Atoi(args[0])
	if err != nil {
		return 0, fmt.Errorf("invalid task id %q", args[0])
	}
	return id, nil
}

func printTasks(tasks []task.Task) {
	if len(tasks) == 0 {
		fmt.Println("No tasks.")
		return
	}
	for _, t := range tasks {
		mark := " "
		if t.Done {
			mark = "x"
		}
		fmt.Printf("%d. [%s] %s\n", t.ID, mark, t.Title)
	}
}
