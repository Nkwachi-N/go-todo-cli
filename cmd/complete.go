/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"strconv"
	"todo-cli/todo"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

// completeCmd represents the complete command
var completeCmd = &cobra.Command{
	Use:   "complete [id]",
	Short: "Mark a todo as complete",
	Long: `Mark a todo as complete by its ID.

Example:
  todo-cli complete 1`,
	Run: func(cmd *cobra.Command, args []string) {
		if len(args) < 1 {
			color.Red("You must specify a task to complete")
			return
		}
		id, err := strconv.Atoi(args[0])

		if err != nil {
			color.Red("Invalid task number")
			return
		}

		todolist, err := todo.Load("todos.json")

		if err != nil {
			color.Red("Error: %s", err)
			return
		}

		found := false
		var completedTodo todo.Todo
		for i, t := range todolist {
			if t.ID == id {
				todolist[i].Completed = true
				completedTodo = t
				found = true
				break
			}
		}

		if !found {
			color.Red("Task not found")
			return
		}
		err = todo.Save("todos.json", todolist)
		if err != nil {
			color.Red("Error: %s", err)
			return
		}

		color.Green("Completed: %s", completedTodo.Description)
	},
}

func init() {
	rootCmd.AddCommand(completeCmd)
}
