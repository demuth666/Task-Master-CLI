package main

import (
	"cli/internal/storage"
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
)

var (
	store   *storage.Storage
	rootCmd = &cobra.Command{
		Use:   "taskmaster",
		Short: "TaskMaster is a CLI task management tool",
		Long: `A feature-rich task management application that helps
you organize your tasks, track time, and manage projects from the command line.`,
	}
)

func init() {
	cobra.OnInitialize(initStorage)

	rootCmd.AddCommand(addCmd)
	rootCmd.AddCommand(listCmd)
	rootCmd.AddCommand(completeCmd)
	rootCmd.AddCommand(timeCmd)
	rootCmd.AddCommand(deleteCmd)
}

func initStorage() {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		fmt.Println("Error getting home directory: ", err)
		os.Exit(1)
	}

	storageFile := filepath.Join(homeDir, ".taskmaster", "tasks.json")
	store, err = storage.NewStorage(storageFile)
	if err != nil {
		fmt.Println("Error initializing storage: ", err)
		os.Exit(1)
	}
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
