package storage

import (
	"db-backup-cli-tool/internal/db"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

type JSONFileStore struct {
	filePath string
}

// Constructor function
func NewJSONFileStore() (*JSONFileStore, error) {
	homeDir, err := os.UserHomeDir() // Get user's current home directory
	if err != nil {
		return nil, fmt.Errorf("cannot get user home dir: %w", err)
	}
	// Builds a path for the config directory by joining homeDir and .dbbackup.
	// filepath.Join uses the OS-specific separator (/ on Unix, \ on Windows) and avoids manual concatenation bugs.
	dir := filepath.Join(homeDir, ".dbbackup")
	if err := os.MkdirAll(dir, 0700); err != nil { //0700 for the directory makes it accessible only to the owner
		return nil, fmt.Errorf("cannot create config dir: %w", err)
	}
	return &JSONFileStore{
		// Set the filePath field to the full path <home>/.dbbackup/connections.json.
		// Note: this does not create the file yet; it only stores the path for future read/write operations.
		filePath: filepath.Join(dir, "connections.json"),
	}, nil
}

// load is one type of method
// That (s *JSONFileStore) part is the receiver — it means load is bound to the JSONFileStore type.
/*
Example:
store := &JSONFileStore{filePath: "..."}
connections, err := store.load()

store is passed into the method as s.
*/

func (s *JSONFileStore) load() ([]db.ConnectionInput, error) {
	// os.Stat(path) checks if a file exists and retrieves its metadata.
	// If os.Stat returns an error that is specifically “file does not exist”, then we know there is no connections file yet.
	if _, err := os.Stat(s.filePath); errors.Is(err, os.ErrNotExist) {
		return []db.ConnectionInput{}, nil // If the file does not exist, return an empty slice (no connections yet) and nil error.
	}

	// Reads the entire file into memory as a []byte.
	// For larger files, you’d use a streaming decoder.
	data, err := os.ReadFile(s.filePath)
	if err != nil {
		return nil, fmt.Errorf("cannot read file: %w", err)
	}

	var conns []db.ConnectionInput
	// Decodes the JSON file content (data) into the Go slice conns.
	if err := json.Unmarshal(data, &conns); err != nil {
		return nil, fmt.Errorf("cannot unmarshal json: %w", err)
	}
	return conns, nil
}

func (s *JSONFileStore) save(conns []db.ConnectionInput) error {
	// MarshalIndent is like [Marshal] but applies [Indent] to format the output.
	data, err := json.MarshalIndent(conns, "", "  ")
	if err != nil {
		return fmt.Errorf("cannot marshal json: %w", err)
	}
	return os.WriteFile(s.filePath, data, 0600) // 0600: owner can read/write, nobody else can
}

func (s *JSONFileStore) SaveConnection(conn *db.ConnectionInput) error {
	// First fetch all the Connections
	conns, err := s.load()
	if err != nil {
		return err
	}
	// Append the new connection
	conns = append(conns, *conn)
	// Save into file
	return s.save(conns)
}

func (s *JSONFileStore) ListConnections() ([]db.ConnectionInput, error) {
	return s.load()
}

func (s *JSONFileStore) GetConnection(id string) (*db.ConnectionInput, error) {
	// Get all connections
	conns, err := s.load()
	if err != nil {
		return nil, err
	}
	// Range over connection list and find the matched connection id.
	for _, c := range conns {
		if c.ID == id {
			// Return the address of that stored connection
			return &c, nil
		}
	}
	// No connection found, return error
	return nil, fmt.Errorf("connection with id %s not found", id)
}

func (s *JSONFileStore) DeleteConnection(id string) error {
	// Load all connections
	conns, err := s.load()
	if err != nil {
		return err
	}

	// Store filtered DB connections
	filtered := []db.ConnectionInput{}
	found := false

	for _, c := range conns {
		if c.ID == id {
			found = true
			continue
		}
		filtered = append(filtered, c)
	}

	// If no match, throw error
	if !found {
		return fmt.Errorf("no connection found with ID: %s", id)
	}

	// Save updated list
	return s.save(filtered)
}
