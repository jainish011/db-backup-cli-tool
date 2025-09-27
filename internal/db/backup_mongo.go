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

type MongoBackup struct {
	Host     string
	Port     int
	User     string
	Password string
	Database string
}

func (m *MongoBackup) BackupAll(outDir string) error {
	timestamp := time.Now().Format("20060102_150405")
	dirName := fmt.Sprintf("%s_%s.dump", m.Database, timestamp)

	outPath := filepath.Join(outDir, dirName)

	cmd := exec.Command("mongodump",
		"--host", m.Host,
		"--port", strconv.Itoa(m.Port),
		"--username", m.User,
		"--password", m.Password,
		"--db", m.Database,
		"--out", outPath,
	)

	return cmd.Run()
}

// BackupCollections runs mongodump per collection, producing a separate output dir per collection.
// Example directories: <db>_<collection>_TIMESTAMP.dump
func (m *MongoBackup) BackupCollections(collections []string, outDir string) error {
	for _, c := range collections {
		c = strings.TrimSpace(c)
		if c == "" {
			continue
		}
		timestamp := time.Now().Format("20060102_150405")
		dirName := fmt.Sprintf("%s_%s_%s.dump", m.Database, c, timestamp)
		outPath := filepath.Join(outDir, dirName)

		args := []string{
			"--host", m.Host,
			"--port", strconv.Itoa(m.Port),
			"--username", m.User,
			"--password", m.Password,
			"--db", m.Database,
			"--collection", c,
			"--out", outPath,
		}

		cmd := exec.Command("mongodump", args...)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr

		if err := cmd.Run(); err != nil {
			return fmt.Errorf("failed to dump collection %s: %w", c, err)
		}
	}
	return nil
}
