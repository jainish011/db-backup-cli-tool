package db

import (
	"fmt"
	"os"
	"os/exec"
)

func RestorePostgres(conn *ConnectionInput, file string, drop bool, force bool) error {
	if _, err := os.Stat(file); os.IsNotExist(err) {
		return fmt.Errorf("backup file not found: %s", file)
	}

	env := os.Environ()
	if conn.Password != "" {
		env = append(env, fmt.Sprintf("PGPASSWORD=%s", conn.Password))
	}

	var cmd *exec.Cmd

	// Custom, tar, or directory dump → use pg_restore
	args := []string{
		"-h", conn.Host,
		"-p", fmt.Sprintf("%d", conn.Port),
		"-U", conn.User,
		"-d", conn.Database,
	}
	if drop {
		args = append(args, "--clean", "--if-exists")
	}
	args = append(args, file)
	cmd = exec.Command("pg_restore", args...)

	cmd.Env = env
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		if !force {
			return fmt.Errorf("restore failed: %w", err)
		}
		fmt.Println("⚠️ Restore failed but continuing because --force flag was used.")
	}
	return nil
}
