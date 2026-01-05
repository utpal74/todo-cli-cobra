/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"github.com/utpal74/todoctl/pkg/model"
)

// viewCmd represents the view command
var viewCmd = &cobra.Command{
	Use:   "view",
	Short: "views all todos",
	Long:  `It displays all todos created in repository`,
	Run: func(cmd *cobra.Command, args []string) {
		apiURL := viper.GetString("api.url")
		res, err := http.Get(fmt.Sprintf("%s/list", apiURL))
		if err != nil {
			log.Printf("error view todos: %v\n", err)
		}
		defer res.Body.Close()
		var tasks []*model.Task
		if err := json.NewDecoder(res.Body).Decode(&tasks); err != nil {
			log.Fatalf("failed to decode response: %v", err)
		}

		if len(tasks) == 0 {
			fmt.Println("No todos found.")
			return
		}

		title, _ := cmd.Flags().GetBool("title")

		for _, task := range tasks {
			if title {
				fmt.Printf(
					"Title: %s\n",
					task.Title,
				)
			} else {
				fmt.Printf(
					"ID: %d\nTitle: %s\nDescription: %s\nCreatedAt: %s\n\n",
					task.ID,
					task.Title,
					task.Description,
					task.CreatedAt.Format("2006-01-02 15:04:05"),
				)
			}
		}
	},
}

func init() {
	rootCmd.AddCommand(viewCmd)
	viewCmd.Flags().BoolP("title", "t", false, "this filters the task title")
}
