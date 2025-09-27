package db

import (
	"database/sql"
	"fmt"

	_ "github.com/go-sql-driver/mysql"
)

type MySQLConnector struct{}

func (m *MySQLConnector) TestConnection(conn *ConnectionInput) error {
	// Example DSN: user:password@tcp(host:port)/dbname
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s",
		conn.User, conn.Password, conn.Host, conn.Port, conn.Database)

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return fmt.Errorf("failed to connect to MySQL: %w", err)
	}
	defer db.Close()

	// Ping checks if connection is valid
	if err := db.Ping(); err != nil {
		return fmt.Errorf("unable to reach MySQL: %w", err)
	}

	return nil
}
