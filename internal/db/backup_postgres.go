package db

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type PostgresBackup struct {
	Host     string
	Port     int
	User     string
	Password string
	Database string
}

func (p *PostgresBackup) BackupAll(outDir string) error {
	timestamp := time.Now().Format("20060102_150405")

	// Create filename with timestamp
	filename := fmt.Sprintf("%s_postgres_backup_%s.sql", p.Database, timestamp)

	file := filepath.Join(outDir, filename)
	cmd := exec.Command("pg_dump",
		"-h", p.Host,
		"-p", strconv.Itoa(p.Port),
		"-U", p.User,
		"-F", "c", // custom format (compressed)
		"-f", file,
		p.Database,
	)

	cmd.Env = append(cmd.Env, fmt.Sprintf("PGPASSWORD=%s", p.Password))

	return cmd.Run()
}

// BackupTables performs a pg_dump but includes only the provided tables.
// Produces a single dump file with the requested tables.
// Output file: <database>_partial_TIMESTAMP.sql
func (p *PostgresBackup) BackupTables(tables []string, outDir string) error {
	timestamp := time.Now().Format("20060102_150405")

	// sanitize table names (trim spaces)
	for i := range tables {
		tables[i] = strings.TrimSpace(tables[i])
	}

	fileName := fmt.Sprintf("%s_partial_%s.sql", p.Database, timestamp)
	file := filepath.Join(outDir, fileName)

	args := []string{
		"-h", p.Host,
		"-p", strconv.Itoa(p.Port),
		"-U", p.User,
		"-F", "c", // custom format
		"-f", file,
	}
	// add -t for each table
	for _, t := range tables {
		if t == "" {
			continue
		}
		args = append(args, "-t", t)
	}
	args = append(args, p.Database)

	cmd := exec.Command("pg_dump", args...)
	cmd.Env = append(os.Environ(), "PGPASSWORD="+p.Password)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	return cmd.Run()
}
