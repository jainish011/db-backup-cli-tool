package cmd

import (
	"fmt"
	"log"

	"github.com/spf13/cobra"
)

// Represent the base command
var rootCommand = &cobra.Command{
	Use:   "dbbackup",                        // How command is called in terminal
	Short: "A CLI tool for database backups", //
	Long: `dbbackup is a command-line utility to back up and restore databases.
It supports MySQL, PostgreSQL and MongoDB.
Features include:
  • Automatic scheduling
  • Compression
  • Local & cloud storage
  • Logging`,
	// If no subcommand is provided:
	Run: func(cmd *cobra.Command, args []string) {
		if len(args) != 0 {
			// This means a non-existent subcommand was passed
			fmt.Printf("Command not found: %s\n\n", args[0])
		}
		fmt.Println("Use -h or --help to see available commands.")
	},
	// Prevent cobra from showing usage text on error.
	SilenceUsage: true,
}

func Execute() {
	// Unknown Flag Found
	rootCommand.SetFlagErrorFunc(func(c *cobra.Command, err error) error {
		fmt.Println("Flag not found:", err)
		return nil
	})

	if err := rootCommand.Execute(); err != nil { // Parses CLI arguments, dispatches to the right command, auto-generates help command
		log.Fatal(err)
	}
}
