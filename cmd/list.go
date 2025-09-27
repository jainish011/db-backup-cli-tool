package cmd

import (
	"db-backup-cli-tool/internal/storage"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"text/tabwriter"

	"github.com/spf13/cobra"
)

var outputJSON bool

// listCmd represents the list command
var listCommand = &cobra.Command{
	Use:   "list",
	Short: "List all saved database connections",
	RunE: func(cmd *cobra.Command, args []string) error {
		// Create the store (JSON backend)
		st, err := storage.NewJSONFileStore()
		if err != nil {
			log.Fatalf("Error initializing store: %v", err)
		}

		// Load connections
		conns, err := st.ListConnections()
		if err != nil {
			return fmt.Errorf("failed to load connections: %w", err)
		}

		// No connections case
		if len(conns) == 0 {
			fmt.Println("No connections found.")
			return nil
		}

		// JSON output
		if outputJSON {
			type safeConnection struct {
				ID     string `json:"id"`
				Name   string `json:"name"`
				Type   string `json:"type"`
				User   string `json:"user"`
				DBName string `json:"dbName"`
				Host   string `json:"host"`
				Port   int    `json:"port"`
			}

			safeConns := make([]safeConnection, len(conns))
			for i, c := range conns {
				safeConns[i] = safeConnection{
					ID:     c.ID,
					Name:   c.Name,
					Type:   c.Type,
					User:   c.User,
					DBName: c.Database,
					Host:   c.Host,
					Port:   c.Port,
				}
			}

			data, err := json.MarshalIndent(safeConns, "", "  ")
			if err != nil {
				return fmt.Errorf("failed to encode connections: %w", err)
			}
			fmt.Println(string(data))
			return nil

		}

		// Default: Table output
		w := tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', tabwriter.Debug)
		defer w.Flush()

		// Header row
		fmt.Fprintln(w, "ID\tNAME\tTYPE\tUSER\tDB NAME\tHOST\tPORT")

		// Rows
		for _, c := range conns {
			fmt.Fprintf(
				w,
				"%s\t%s\t%s\t%s\t%s\t%s\t%d\n",
				c.ID, c.Name, c.Type, c.User, c.Database, c.Host, c.Port,
			)
		}

		return nil
	},
}

func init() {
	listCommand.Flags().BoolVar(&outputJSON, "json", false, "Output connections in JSON format")
	connectionsCommand.AddCommand(listCommand)
}
