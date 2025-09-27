# Database Backup CLI Tool

A powerful command-line utility for backing up and restoring databases. This tool supports MySQL, PostgreSQL, and MongoDB with features like automatic scheduling, compression, local & cloud storage, and comprehensive logging.

## Features

- 🗄️ **Multi-Database Support**: MySQL, PostgreSQL, and MongoDB
- 🔐 **Secure Connection Management**: Interactive connection setup with credential storage
- 📦 **Flexible Backup Options**: Full database or selective table/collection backups
- 🔄 **Restore Capabilities**: Complete database restoration from backup files
- 📋 **Connection Management**: List, test, and remove saved database connections
- 🎯 **Interactive CLI**: User-friendly prompts for connection configuration
- 📊 **Multiple Output Formats**: Table and JSON output for connection listings

## Installation

### Prerequisites

- Go 1.24.5 or higher
- Database clients (optional but recommended):
  - MySQL client (`mysql`)
  - PostgreSQL client (`psql`, `pg_dump`, `pg_restore`)
  - MongoDB tools (`mongodump`, `mongorestore`)

### Build from Source

```bash
git clone <repository-url>
cd db-backup-cli-tool
go mod tidy
go build -o dbbackup
```

## Usage

The tool provides several commands for managing database connections and performing backup/restore operations.

### Basic Command Structure

```bash
dbbackup [command] [flags]
```

## Commands Reference

### 1. Help Command

Display help information for the CLI tool.

```bash
dbbackup --help
dbbackup -h
```

**Example:**

```bash
$ dbbackup --help
dbbackup is a command-line utility to back up and restore databases.
It supports MySQL, PostgreSQL and MongoDB.
Features include:
  • Automatic scheduling
  • Compression
  • Local & cloud storage
  • Logging

Usage:
  dbbackup [command]

Available Commands:
  backup      Take backup of a database connection
  connect     Create a new DB connection profile (interactive)
  connections Manage database connections
  restore     Restore a database from backup
```

### 2. Connection Management

#### Create New Connection (`connect`)

Interactively create and save a new database connection profile.

```bash
dbbackup connect
```

**Description:**

- Prompts for database type (MySQL, PostgreSQL, MongoDB)
- Collects connection details (host, port, username, password, database name)
- Tests the connection before saving
- Generates a unique ID for the connection

**Example:**

```bash
$ dbbackup connect
? Select Database Type: postgres
? Connection Name: Production DB
? Host: localhost
? Port (default 5432): 5432
? User: admin
? Password: [hidden]
? Database Name: myapp_production
✅ Connection "Production DB" saved with ID: 550e8400-e29b-41d4-a716-446655440000
```

**Default Ports:**

- MySQL: 3306
- PostgreSQL: 5432
- MongoDB: 27017

#### List Connections (`connections list`)

Display all saved database connections.

```bash
dbbackup connections list [--json]
```

**Flags:**

- `--json`: Output connections in JSON format

**Examples:**

Table format (default):

```bash
$ dbbackup connections list
ID                                   NAME           TYPE       USER    DB NAME            HOST       PORT
550e8400-e29b-41d4-a716-446655440000 Production DB  postgres   admin   myapp_production   localhost  5432
6ba7b810-9dad-11d1-80b4-00c04fd430c8 Dev MySQL      mysql      root    myapp_dev          localhost  3306
```

JSON format:

```bash
$ dbbackup connections list --json
[
  {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "name": "Production DB",
    "type": "postgres",
    "user": "admin",
    "dbName": "myapp_production",
    "host": "localhost",
    "port": 5432
  }
]
```

#### Test Connection (`connections test`)

Test a saved database connection to verify it's working.

```bash
dbbackup connections test <connection-id>
```

**Example:**

```bash
$ dbbackup connections test 550e8400-e29b-41d4-a716-446655440000
✅ Connection 'Production DB' (postgres) is valid!
```

#### Remove Connection (`connections remove`)

Remove a saved database connection by ID.

```bash
dbbackup connections remove <connection-id>
```

**Example:**

```bash
$ dbbackup connections remove 550e8400-e29b-41d4-a716-446655440000
✅ Connection with ID '550e8400-e29b-41d4-a716-446655440000' removed successfully
```

### 3. Backup Operations

#### Create Backup (`backup`)

Create a backup of a database using a saved connection.

```bash
dbbackup backup <connection-id> [flags]
```

**Required Flags (mutually exclusive):**

- `--all`: Backup the entire database
- `--tables <table1,table2,...>`: Backup specific tables (PostgreSQL/MySQL only)
- `--collections <collection1,collection2,...>`: Backup specific collections (MongoDB only)

**Optional Flags:**

- `--out <directory>`: Output directory for backup files (default: current directory)

**Examples:**

Full database backup:

```bash
$ dbbackup backup 550e8400-e29b-41d4-a716-446655440000 --all
Backup completed successfully in /current/directory
```

Specific tables backup (PostgreSQL/MySQL):

```bash
$ dbbackup backup 550e8400-e29b-41d4-a716-446655440000 --tables users,orders,products
Backup completed successfully in /current/directory
```

Specific collections backup (MongoDB):

```bash
$ dbbackup backup 6ba7b810-9dad-11d1-80b4-00c04fd430c8 --collections users,orders --out /backups/mongodb
Backup completed successfully in /backups/mongodb
```

Custom output directory:

```bash
$ dbbackup backup 550e8400-e29b-41d4-a716-446655440000 --all --out /var/backups/db
Backup completed successfully in /var/backups/db
```

### 4. Restore Operations

#### Restore from Backup (`restore`)

Restore a database from a backup file.

```bash
dbbackup restore <connection-id> <backup-path> [flags]
```

**Flags:**

- `--drop`: Drop existing data before restoring
- `--force`: Ignore errors and continue restoring

**Examples:**

Basic restore:

```bash
$ dbbackup restore 550e8400-e29b-41d4-a716-446655440000 /backups/myapp_backup.sql
```

Restore with drop existing data:

```bash
$ dbbackup restore 550e8400-e29b-41d4-a716-446655440000 /backups/myapp_backup.sql --drop
```

Force restore (ignore errors):

```bash
$ dbbackup restore 550e8400-e29b-41d4-a716-446655440000 /backups/myapp_backup.sql --force
```

Restore with both flags:

```bash
$ dbbackup restore 550e8400-e29b-41d4-a716-446655440000 /backups/myapp_backup.sql --drop --force
```

**Note:** Currently, restore functionality is implemented for PostgreSQL and MongoDB. MySQL restore support may be added in future versions.

## Supported Database Types

### PostgreSQL

- **Connection**: Uses `lib/pq` driver
- **Backup**: Utilizes `pg_dump` for creating backups
- **Restore**: Uses `pg_restore` for restoration
- **Features**: Supports table-specific backups

### MongoDB

- **Connection**: Uses official MongoDB Go driver
- **Backup**: Utilizes `mongodump` for creating backups
- **Restore**: Uses `mongorestore` for restoration
- **Features**: Supports collection-specific backups

### MySQL

- **Connection**: Uses `go-sql-driver/mysql` driver
- **Backup**: Supports table-specific backups
- **Restore**: Implementation in progress
- **Features**: Full database and selective table backups

## Configuration

The tool stores connection configurations in a JSON file located in your system's configuration directory. Connection passwords are stored securely and connections are identified by unique UUIDs.

## Error Handling

The tool provides comprehensive error messages for common scenarios:

- **Connection failures**: Invalid credentials or unreachable database
- **Backup failures**: Insufficient permissions or disk space issues
- **Restore failures**: Invalid backup files or database conflicts
- **Invalid commands**: Unknown flags or missing required parameters

## Examples Workflow

### Complete Backup and Restore Workflow

1. **Create a connection:**

```bash
$ dbbackup connect
# Follow interactive prompts
✅ Connection "My Database" saved with ID: abc123...
```

2. **Test the connection:**

```bash
$ dbbackup connections test abc123...
✅ Connection 'My Database' (postgres) is valid!
```

3. **Create a backup:**

```bash
$ dbbackup backup abc123... --all --out /backups
Backup completed successfully in /backups
```

4. **List all connections:**

```bash
$ dbbackup connections list
ID        NAME         TYPE      USER   DB NAME   HOST      PORT
abc123... My Database  postgres  user   mydb      localhost 5432
```

5. **Restore from backup:**

```bash
$ dbbackup restore abc123... /backups/backup_file.sql --drop
```

## Dependencies

The project uses the following key dependencies:

- **CLI Framework**: `github.com/spf13/cobra` - Command-line interface
- **Configuration**: `github.com/spf13/viper` - Configuration management
- **Interactive Prompts**: `github.com/manifoldco/promptui` - User input prompts
- **Database Drivers**:
  - PostgreSQL: `github.com/lib/pq`
  - MySQL: `github.com/go-sql-driver/mysql`
  - MongoDB: `go.mongodb.org/mongo-driver`
- **UUID Generation**: `github.com/google/uuid`

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests if applicable
5. Submit a pull request

## Support

For issues, questions, or contributions, please refer to the project's issue tracker or documentation.
