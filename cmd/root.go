/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"os"

	"github.com/spf13/cobra"
)

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "todo-cli",
	Short: "A simple command-line todo manager",
	Long: `Todo CLI is a lightweight task manager that stores your todos in a local JSON file.

Usage:
  todo-cli add "Buy groceries"    Add a new todo
  todo-cli list                   Show all todos
  todo-cli list -c                Show completed todos only
  todo-cli list -u                Show uncompleted todos only
  todo-cli complete 1             Mark todo #1 as done
  todo-cli edit 1 "New text"      Edit todo #1
  todo-cli delete 1               Remove todo #1`,
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
}
