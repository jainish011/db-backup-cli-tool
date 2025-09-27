package db

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

func RestoreMongo(conn *ConnectionInput, dir string, drop bool, force bool) error {
	// Ensure dir exists
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		return fmt.Errorf("backup directory not found: %s", dir)
	}

	// Try to find subdirectory matching database name
	restorePath := dir
	subDir := filepath.Join(dir, conn.Database)
	if _, err := os.Stat(subDir); err == nil {
		restorePath = subDir
	}

	args := []string{
		"--host", conn.Host,
		"--port", fmt.Sprintf("%d", conn.Port),
		"--db", conn.Database,
		restorePath, // path to dump (either dir or dir/<dbName>)
	}

	if conn.User != "" {
		args = append(args, "-u", conn.User)
	}
	if conn.Password != "" {
		args = append(args, "-p", conn.Password)
	}
	if drop {
		args = append(args, "--drop")
	}

	cmd := exec.Command("mongorestore", args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		if !force {
			return fmt.Errorf("restore failed: %w", err)
		}
		fmt.Printf("⚠️ Restore failed but continuing because --force flag was used.\n")
	}
	return nil
}
