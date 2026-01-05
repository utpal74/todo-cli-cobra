package cmd

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var createCmd = &cobra.Command{
	Use:   "create",
	Short: "create a todo",
	Long:  "This command will create a todo",
	Run: func(cmd *cobra.Command, args []string) {
		taskTitle, err := cmd.Flags().GetString("title")
		if err != nil {
			fmt.Printf("task title not provided: %v\n", err)
		}
		taskDesc, err := cmd.Flags().GetString("description")
		if err != nil {
			fmt.Printf("task description not provided: %v\n", err)
		}

		task := map[string]string{"title": taskTitle, "description": taskDesc}
		data, _ := json.Marshal(task)
		apiURL := viper.GetString("api.url")
		_, err = http.Post(fmt.Sprintf("%s/save", apiURL), "application/json", bytes.NewBuffer(data))
		if err != nil {
			log.Printf("error creating a new todo: %v\n", err)
			return
		}
		log.Println("todo created successfully")
	},
}

func init() {
	rootCmd.AddCommand(createCmd)
	createCmd.Flags().StringP("title", "t", "", "specify tasks title / heading")
	createCmd.Flags().StringP("description", "d", "", "specify task description")
}
