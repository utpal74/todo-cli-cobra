/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

// deleteCmd represents the delete command
var deleteCmd = &cobra.Command{
	Use:   "delete",
	Short: "delete tasks from DB",
	Args: cobra.ExactArgs(1),
	Long:  `Delete operation removes a todo task from database based on id.`,
	Run: func(cmd *cobra.Command, args []string) {
		confirmUser, err := cmd.Flags().GetBool("confirm")
		if err != nil{
			fmt.Printf("something wrong with user before confirming: %v\n", err)
		}
		apiURL := viper.GetString("api.url")
		id, err := strconv.Atoi(args[0])
		if err != nil {
			fmt.Printf("error converting user input to int : %v\n", err)
			return
		}
		if confirmUser {
			fmt.Printf("Are you sure you want to delete task %d? (y/n): ", id)
			var response string
			fmt.Scanln(&response)
			if response != "y" && response != "Y" {
				fmt.Println("Deletion cancelled.")
				return
			}
		}
		request, err := http.NewRequest(http.MethodDelete, fmt.Sprintf("%s/tasks/%d", apiURL, id), nil)
		if err != nil {
			fmt.Printf("delete request failed: %v\n", err)
			return
		}
		client := http.Client{
			Timeout: 5*time.Second,
		}
		resp, err := client.Do(request)
		if err != nil {
			fmt.Print("error forming delete request\n")
			return
		}
		defer resp.Body.Close()

		switch resp.StatusCode {
		case http.StatusNoContent:
			fmt.Println("Task deleted successfully")
		case http.StatusNotFound:
			fmt.Println("Task not found")
		default:
			fmt.Printf("unexpected status code: %d\n", resp.StatusCode)
		}
	},
}

func init() {
	rootCmd.AddCommand(deleteCmd)
	deleteCmd.Flags().BoolP("confirm","c",true,"confirm user before delete")
}
