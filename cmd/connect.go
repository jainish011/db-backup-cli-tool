package cmd

import (
	"db-backup-cli-tool/internal/db"
	"db-backup-cli-tool/internal/storage"
	"fmt"
	"strconv"

	"github.com/google/uuid"
	"github.com/manifoldco/promptui"
	"github.com/spf13/cobra"
)

var connectCommand = &cobra.Command{
	Use:   "connect",
	Short: "Create a new DB connection profile (interactive)",
	Long:  "Interactively collect DB credentials and metadata. Connection is validated & saved in later steps.",
	RunE: func(cmd *cobra.Command, args []string) error {
		// Collect user input
		conn, err := collectConnectionInput()
		if err != nil {
			return err
		}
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
		// Test connection based on provided DB and connections params
		if err := connector.TestConnection(conn); err != nil {
			return fmt.Errorf("connection failed: %w", err)
		}
		// Store creds in JSON File.
		store, err := storage.NewJSONFileStore()
		if err != nil {
			return err
		}

		conn.ID = uuid.New().String() // Generate UUID
		// Save connections in DB
		if err := store.SaveConnection(conn); err != nil {
			return fmt.Errorf("failed to save connection: %w", err)
		}

		fmt.Printf("✅ Connection %q saved with ID: %s\n", conn.Name, conn.ID)

		return nil
	},
}

func init() {
	rootCommand.AddCommand(connectCommand)
}

func collectConnectionInput() (*db.ConnectionInput, error) {
	// 1: Select DB Type
	dbTypes := []string{"mysql", "postgres", "mongodb"}
	dbTypePrompt := promptui.Select{
		Label: "Select Database Type",
		Items: dbTypes,
	}
	_, dbType, err := dbTypePrompt.Run()
	if err != nil {
		return nil, fmt.Errorf("FAILED TO SELECT DB TYPE: %w", err)
	}
	// 2: Common Inputs
	namePrompt := promptui.Prompt{
		Label: "Connection Name",
	}
	name, _ := namePrompt.Run()

	hostPrompt := promptui.Prompt{
		Label:   "Host",
		Default: "localhost",
	}
	host, _ := hostPrompt.Run()

	portPrompt := promptui.Prompt{
		Label:   fmt.Sprintf("Port (default %d)", defaultPort(dbType)),
		Default: fmt.Sprintf("%d", defaultPort(dbType)),
	}
	portStr, _ := portPrompt.Run()
	port, err := strconv.Atoi(portStr)
	if err != nil {
		return nil, fmt.Errorf("invalid port: %w", err)
	}

	userPrompt := promptui.Prompt{
		Label: "User",
	}
	user, _ := userPrompt.Run()

	passPrompt := promptui.Prompt{
		Label: "Password",
		Mask:  '*', // hides input
	}
	pass, _ := passPrompt.Run()

	dbPrompt := promptui.Prompt{
		Label: "Database Name",
	}
	dbName, _ := dbPrompt.Run()

	conn := &db.ConnectionInput{
		Name:     name,
		Type:     dbType,
		Host:     host,
		Port:     port,
		User:     user,
		Password: pass,
		Database: dbName,
	}
	return conn, nil

}

func defaultPort(dbType string) int {
	switch dbType {
	case "mysql":
		return 3306
	case "postgres":
		return 5432
	case "mongodb":
		return 27017
	default:
		return 0
	}
}
