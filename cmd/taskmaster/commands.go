package main

import (
	"cli/internal/task"
	"fmt"
	"strconv"
	"time"

	"github.com/spf13/cobra"
)

var addCmd = &cobra.Command{
	Use:   "add [title]",
	Short: "Add a new task",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		title := args[0]

		project, _ := cmd.Flags().GetString("project")
		desc, _ := cmd.Flags().GetString("description")
		priority, _ := cmd.Flags().GetInt("priority")
		dueStr, _ := cmd.Flags().GetString("due")

		dueDate, err := time.Parse("2006-01-02", dueStr)
		if err != nil {
			return fmt.Errorf("invalid due date format. Use YYYY-MM-DD")
		}

		id := store.GenerateID()

		t := task.NewTask(
			id,
			title,
			desc,
			project,
			task.Priority(priority),
			dueDate)

		if err := store.AddTask(t); err != nil {
			return fmt.Errorf("failed to add task: %v", err)
		}

		fmt.Printf("Added task: %s\n", t)
		return nil
	},
}

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List all tasks",
	RunE: func(cmd *cobra.Command, args []string) error {
		tasks := store.ListTasks()
		project, _ := cmd.Flags().GetString("project")

		for _, t := range tasks {
			if project != "" && t.Project != project {
				continue
			}
			fmt.Println(t)
		}
		return nil
	},
}

var completeCmd = &cobra.Command{
	Use:   "complete [task-id]",
	Short: "Complete a task",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		id := args[0]
		t, exists := store.GetTask(id)
		if !exists {
			return fmt.Errorf("task not found: %s", id)
		}

		t.Complete()
		if err := store.UpdateTask(t); err != nil {
			return fmt.Errorf("failed to update task: %v", err)
		}

		fmt.Printf("Completed task: %s\n", t)
		return nil
	},
}

var deleteCmd = &cobra.Command{
	Use:   "delete [task-id]",
	Short: "Delete task",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		id := args[0]

		t, exists := store.GetTask(id)
		if !exists {
			return fmt.Errorf("task not found: %s", id)
		}

		if err := store.DeleteTask(t.ID); err != nil {
			return fmt.Errorf("failed to add task: %v", err)
		}

		return nil
	},
}

var timeCmd = &cobra.Command{
	Use:   "time [task-id] [minutes]",
	Short: "Add time spent on a task",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		id := args[0]
		minutes, err := strconv.ParseInt(args[1], 10, 64)
		if err != nil {
			return fmt.Errorf("invalid time format")
		}

		t, exists := store.GetTask(id)
		if !exists {
			return fmt.Errorf("task not found: %s", id)
		}

		t.AddTime(minutes)
		if err := store.UpdateTask(t); err != nil {
			return fmt.Errorf("failed to update task: %v", err)
		}

		fmt.Printf("Added %d minutes spent on task: %s\n", minutes, t)
		return nil
	},
}

func init() {
	addCmd.Flags().StringP("project", "p", "", "Project name")
	addCmd.Flags().StringP("description", "d", "", "Task Description")
	addCmd.Flags().IntP("priority", "r", int(task.Medium), "Task Priority")
	addCmd.Flags().StringP("due", "u", time.Now().AddDate(0, 0, 7).Format("2006-01-02"), "Due date (YYYY-MM-DD)")

	listCmd.Flags().StringP("project", "p", "", "Filter by project")
}
