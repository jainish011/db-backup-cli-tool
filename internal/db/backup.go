package db

import (
	"fmt"
	"path/filepath"
	"time"
)

// timestampedFilename returns a filename like "base_20060102_150405.ext"
func timestampedFilename(base, ext string) string {
	ts := time.Now().Format("20060102_150405")
	return filepath.Join("", fmt.Sprintf("%s_%s.%s", base, ts, ext))
}

// RunBackup dispatches backup work depending on DB type and requested options.
// - conn: your connection object (assumed to be db.ConnectionInput)
// - outDir: directory to place backups
// - all: when true request full backup
// - tables: list of tables for Postgres partial backup (used when len(tables)>0)
// - collections: list of collections for MongoDB partial backup (used when len(collections)>0)
func RunBackup(conn *ConnectionInput, outDir string, all bool, tables []string, collections []string) error {
	switch conn.Type {
	case "postgres":
		p := &PostgresBackup{
			Host:     conn.Host,
			Port:     conn.Port,
			User:     conn.User,
			Password: conn.Password,
			Database: conn.Database,
		}
		if all {
			return p.BackupAll(outDir)
		}
		if len(tables) > 0 {
			return p.BackupTables(tables, outDir)
		}
		return fmt.Errorf("no backup option provided for postgres (use --all or --tables)")

	case "mongodb":
		m := &MongoBackup{
			Host:     conn.Host,
			Port:     conn.Port,
			User:     conn.User,
			Password: conn.Password,
			Database: conn.Database,
		}
		if all {
			return m.BackupAll(outDir)
		}
		if len(collections) > 0 {
			return m.BackupCollections(collections, outDir)
		}
		return fmt.Errorf("no backup option provided for mongodb (use --all or --collections)")

	default:
		return fmt.Errorf("backup not implemented for type: %s", conn.Type)
	}
}
