/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"time"
	"todo-cli/todo"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

// addCmd represents the add command
var addCmd = &cobra.Command{
	Use:   "add [description]",
	Short: "Add a new todo",
	Long: `Add a new todo to your list.

Example:
  todo-cli add "Buy groceries"`,
	Run: func(cmd *cobra.Command, args []string) {
		filename := "todos.json"
		if len(args) == 0 {
			color.Red("Please provide a todo description")
			return
		}

		description := args[0]

		if description == "" {
			color.Red("Description cannot be empty")
			return
		}

		todolist, err := todo.Load(filename)
		if err != nil {
			color.Red("Error: %s", err)
			return
		}

		newTodo := todo.Todo{
			ID:          len(todolist) + 1,
			Description: description,
			CreatedAt:   time.Now(),
		}

		todolist = append(todolist, newTodo)

		err = todo.Save(filename, todolist)

		if err != nil {
			color.Red("Error: %s", err)
			return
		}

		color.Green("Added: %s", description)
	},
}

func init() {
	rootCmd.AddCommand(addCmd)
}
