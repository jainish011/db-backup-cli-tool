package storage

import "db-backup-cli-tool/internal/db"

type ConnectionStore interface {
	SaveConnection(conn *db.ConnectionInput) error
	ListConnections() ([]db.ConnectionInput, error)
	GetConnection(id string) (*db.ConnectionInput, error)
	DeleteConnection(id string) error
}
