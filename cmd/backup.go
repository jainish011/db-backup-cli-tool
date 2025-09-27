package cmd

import (
	"db-backup-cli-tool/internal/db"
	"db-backup-cli-tool/internal/storage"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
)

var (
	all             bool
	tablesFlag      string
	collectionsFlag string
	outDir          string
)

var backupCommand = &cobra.Command{
	Use:   "backup <id>",
	Short: "Take backup of a database connection",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		id := args[0]

		connStore, err := storage.NewJSONFileStore()
		if err != nil {
			return err
		}

		conn, err := connStore.GetConnection(id)
		if err != nil {
			return err
		}

		if outDir == "" {
			cwd, _ := os.Getwd()
			if err != nil {
				return fmt.Errorf("failed to get current dir: %w", err)
			}
			outDir = cwd
		}

		// ensure output directory exists
		if err := os.MkdirAll(outDir, 0o755); err != nil {
			return fmt.Errorf("failed to create output dir %s: %w", outDir, err)
		}

		// validate mutually exclusive options
		selected := 0
		if all {
			selected++
		}
		if tablesFlag != "" {
			selected++
		}
		if collectionsFlag != "" {
			selected++
		}
		if selected == 0 {
			return fmt.Errorf("must provide one option: --all or --tables or --collections")
		}
		if selected > 1 {
			return fmt.Errorf("flags --all, --tables and --collections are mutually exclusive")
		}

		var tables []string
		var collections []string
		if tablesFlag != "" {
			tables = splitAndTrim(tablesFlag)
		}
		if collectionsFlag != "" {
			collections = splitAndTrim(collectionsFlag)
		}

		if err := db.RunBackup(conn, outDir, all, tables, collections); err != nil {
			return fmt.Errorf("backup failed: %w", err)
		}

		fmt.Printf("Backup completed successfully in %s\n", filepath.Clean(outDir))
		return nil

	},
}

func init() {
	backupCommand.Flags().BoolVar(&all, "all", false, "Backup full database")
	backupCommand.Flags().StringVar(&tablesFlag, "tables", "", "Backup only specific Postgres and MySQL tables (comma separated)")
	backupCommand.Flags().StringVar(&collectionsFlag, "collections", "", "Backup only specific MongoDB collections (comma separated)")
	backupCommand.Flags().StringVar(&outDir, "out", "", "Full path of output directory (default: current dir,)")
	rootCommand.AddCommand(backupCommand)

}

func splitAndTrim(s string) []string {
	parts := strings.Split(s, ",")
	var out []string
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}
