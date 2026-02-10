/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"slices"
	"strconv"
	"todo-cli/todo"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

// deleteCmd represents the delete command
var deleteCmd = &cobra.Command{
	Use:   "delete [id]",
	Short: "Delete a todo",
	Long: `Delete a todo from the list by its ID.

Example:
  todo-cli delete 1`,
	Run: func(cmd *cobra.Command, args []string) {
		if len(args) < 1 {
			color.Red("You must specify a task to delete")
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
		var deletedTodo todo.Todo
		for i, t := range todolist {
			if t.ID == id {
				todolist = slices.Delete(todolist, i, i+1)
				deletedTodo = t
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

		color.Green("Deleted: %s", deletedTodo.Description)
	},
}

func init() {
	rootCmd.AddCommand(deleteCmd)
}
