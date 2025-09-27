package db

type ConnectionInput struct {
	ID       string
	Name     string
	Type     string
	Host     string
	Port     int
	User     string
	Password string
	Database string
}

type DBConnector interface {
	TestConnection(conn *ConnectionInput) error
}
