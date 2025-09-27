package cmd

import (
	"db-backup-cli-tool/internal/db"
	"db-backup-cli-tool/internal/storage"
	"fmt"

	"github.com/spf13/cobra"
)

var (
	dropFlag  bool
	forceFlag bool
)

var restoreCommand = &cobra.Command{
	Use:   "restore <id> <path>",
	Short: "Restore a database from backup",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		id := args[0]
		path := args[1]

		// Load connection
		store, err := storage.NewJSONFileStore()
		if err != nil {
			return fmt.Errorf("failed to load connection: %w", err)
		}
		conn, err := store.GetConnection(id)
		if err != nil {
			return fmt.Errorf("failed to get connection: %w", err)
		}

		// Dispatch restore by type
		switch conn.Type {
		case "postgres":
			return db.RestorePostgres(conn, path, dropFlag, forceFlag)
		case "mongodb":
			return db.RestoreMongo(conn, path, dropFlag, forceFlag)
		default:
			return fmt.Errorf("restore not implemented for type: %s", conn.Type)
		}
	},
}

func init() {
	restoreCommand.Flags().BoolVar(&dropFlag, "drop", false, "Drop existing data before restoring")
	restoreCommand.Flags().BoolVar(&forceFlag, "force", false, "Ignore errors and continue restoring")
	rootCommand.AddCommand(restoreCommand)
}
