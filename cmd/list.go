/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"
	"todo-cli/todo"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

var showCompleted bool
var showUncompleted bool

// listCmd represents the list command
var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List all todos",
	Long: `Display all todos in the list.

Use flags to filter:
  -c, --completed    Show only completed todos
  -u, --uncompleted  Show only uncompleted todos`,
	Run: func(cmd *cobra.Command, args []string) {
		todolist, err := todo.Load("todos.json")
		if err != nil {
			color.Red("Error: %s", err)
			return
		}

		if len(todolist) == 0 {
			fmt.Println("No todos yet. Add one with: todo-cli add \"task\"")
			return
		}

		for _, t := range todolist {
			if t.Completed && showUncompleted {
				continue
			}

			if !t.Completed && showCompleted {
				continue
			}

			if t.Completed {
				color.Green("[x] %d: %s", t.ID, t.Description)
			} else {
				color.Yellow("[ ] %d: %s", t.ID, t.Description)
			}
		}

	},
}

func init() {
	rootCmd.AddCommand(listCmd)
	listCmd.Flags().BoolVarP(&showCompleted, "completed", "c", false, "Show only completed todos")
	listCmd.Flags().BoolVarP(&showUncompleted, "uncompleted", "u", false, "Show only uncompleted todos")
}
