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

// editCmd represents the edit command
var editCmd = &cobra.Command{
	Use:   "edit [id] [description]",
	Short: "Edit a todo's description",
	Long: `Edit the description of an existing todo by its ID.

Example:
  todo-cli edit 1 "Updated task description"`,
	Run: func(cmd *cobra.Command, args []string) {
		if len(args) < 2 {
			color.Red("You must specify a task to edit and description")
			return
		}
		id, err := strconv.Atoi(args[0])

		if err != nil {
			color.Red("Invalid task number")
			return
		}

		description := args[1]

		if description == "" {
			color.Red("Description is empty")
			return
		}

		todolist, err := todo.Load("todos.json")

		if err != nil {
			color.Red("Error: %s", err)
			return
		}

		found := false
		var oldTodo todo.Todo
		for i, t := range todolist {
			if t.ID == id {
				todolist[i].Description = description
				oldTodo = t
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

		color.Green("Updated: '%s' -> '%s'", oldTodo.Description, description)

	},
}

func init() {
	rootCmd.AddCommand(editCmd)
}
