package cmd

import (
	"db-backup-cli-tool/internal/db"
	"db-backup-cli-tool/internal/storage"
	"fmt"
	"log"

	"github.com/spf13/cobra"

	_ "github.com/go-sql-driver/mysql" // MySQL driver
	_ "github.com/lib/pq"              // Postgres driver
)

// testCmd represents the "test" command
var testCmd = &cobra.Command{
	Use:   "test [id]",
	Short: "Test a database connection by ID",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		id := args[0]

		// Init store
		st, err := storage.NewJSONFileStore()
		if err != nil {
			log.Fatalf("Error initializing store: %v", err)
		}

		// Get the connection from store
		conn, err := st.GetConnection(id)
		if err != nil {
			return err
		}

		// Choose correct connector based on type
		var connector db.DBConnector
		switch conn.Type {
		case "postgres":
			connector = &db.PostgresConnector{}
		case "mongodb":
			connector = &db.MongoConnector{}
		case "mysql":
			connector = &db.MySQLConnector{}
		default:
			return fmt.Errorf("unsupported DB type: %s", conn.Type)
		}

		// Test the connection
		if err := connector.TestConnection(conn); err != nil {
			return fmt.Errorf("connection test failed: %w", err)
		}

		fmt.Printf("✅ Connection '%s' (%s) is valid!\n", conn.Name, conn.Type)

		return nil
	},
}

func init() {
	connectionsCommand.AddCommand(testCmd)
}
