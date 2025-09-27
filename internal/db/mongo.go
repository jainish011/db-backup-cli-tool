package db

import (
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type MongoConnector struct{}

func (m *MongoConnector) TestConnection(conn *ConnectionInput) error {
	var uri string
	if conn.User != "" && conn.Password != "" {
		uri = fmt.Sprintf("mongodb://%s:%s@%s:%d",
			conn.User, conn.Password, conn.Host, conn.Port)
	} else {
		uri = fmt.Sprintf("mongodb://%s:%d", conn.Host, conn.Port)
	}

	clientOpts := options.Client().ApplyURI(uri)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	client, err := mongo.Connect(ctx, clientOpts)
	if err != nil {
		return fmt.Errorf("failed to connect to MongoDB: %w", err)
	}
	defer client.Disconnect(ctx)

	if err := client.Ping(ctx, nil); err != nil {
		return fmt.Errorf("unable to reach MongoDB: %w", err)
	}

	// check database exists
	dbs, err := client.ListDatabaseNames(ctx, bson.M{})
	if err != nil {
		return fmt.Errorf("failed to list databases: %w", err)
	}

	found := false
	for _, db := range dbs {
		if db == conn.Database {
			found = true
			break
		}
	}
	if !found {
		return fmt.Errorf("database %q does not exist", conn.Database)
	}

	return nil
}
