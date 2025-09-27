package cmd

import (
	"db-backup-cli-tool/internal/storage"
	"fmt"
	"log"

	"github.com/spf13/cobra"
)

// removeCmd represents the remove command
var removeCommand = &cobra.Command{
	Use:   "remove [id]",
	Short: "Remove a database connection by ID",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		id := args[0]

		// Init store
		st, err := storage.NewJSONFileStore()
		if err != nil {
			log.Fatalf("error initializing store: %v", err)
		}

		// Load existing connections
		err = st.DeleteConnection(id)
		if err != nil {
			log.Fatalf("error while deleting connection: %v", err)
		}

		fmt.Printf("✅ Connection with ID '%s' removed successfully\n", id)
		return nil
	},
}

func init() {
	connectionsCommand.AddCommand(removeCommand)
}
