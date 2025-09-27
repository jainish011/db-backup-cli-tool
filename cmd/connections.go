package cmd

import (
	"github.com/spf13/cobra"
)

// connectionsCmd represents the parent "connections" command
var connectionsCommand = &cobra.Command{
	Use:   "connections",
	Short: "Manage database connections",
	Long:  `Commands for managing database connections (list, remove, etc.).`,
}

func init() {
	rootCommand.AddCommand(connectionsCommand)
}
