package storage

import (
	"context"
	"fmt"
	"time"

	"github.com/ClickHouse/clickhouse-go/v2"
	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"
	pb "github.com/PeteMadCoder/mr-logger/api/v1"
)

type ClickHouseStore struct {
	conn driver.Conn
}

type LogResult struct {
	Time    time.Time `json:"time"`
	Service string    `json:"service"`
	Message string    `json:"message"`
	Level   string    `json:"level"`
}

func New(addr string) (*ClickHouseStore, error) {
	conn, err := clickhouse.Open(&clickhouse.Options{
		Addr: []string{addr},
		Auth: clickhouse.Auth{Database: "default", Username: "default", Password: ""},
	})
	if err != nil {
		return nil, err
	}
	if err := conn.Ping(context.Background()); err != nil {
		return nil, err
	}
	return &ClickHouseStore{conn: conn}, nil
}

func (s *ClickHouseStore) InitSchema() error {
	ctx := context.Background()

	// Create DB
	if err := s.conn.Exec(ctx, "CREATE DATABASE IF NOT EXISTS logs_db"); err != nil {
		return fmt.Errorf("failed to create database: %w", err)
	}

	// Create Table
	schemaQuery := `
	CREATE TABLE IF NOT EXISTS logs_db.app_logs (
		timestamp DateTime,
		service_name String,
		host_name String,
		level String,
		message String,
		meta String
	) ENGINE = MergeTree()
	ORDER BY timestamp;
	`
	if err := s.conn.Exec(ctx, schemaQuery); err != nil {
		return fmt.Errorf("failed to create table: %w", err)
	}
	return nil
}

func (s *ClickHouseStore) WriteBatch(req *pb.LogBatchRequest) error {
	ctx := context.Background()
	batch, err := s.conn.PrepareBatch(ctx, "INSERT INTO logs_db.app_logs")
	if err != nil {
		return err
	}

	for _, entry := range req.Entries {
		ts, _ := time.Parse("2006-01-02 15:04:05.999999999 -0700 MST", entry.Timestamp)
		if ts.IsZero() {
			ts = time.Now()
		}

		batch.Append(ts, req.ServiceName, req.HostName, entry.Level, entry.Message, fmt.Sprintf("%v", entry.Meta))
	}
	return batch.Send()
}

func (s *ClickHouseStore) QueryLogs(limit int) ([]LogResult, error) {
	rows, err := s.conn.Query(context.Background(),
		"SELECT timestamp, service_name, level, message FROM logs_db.app_logs ORDER BY timestamp DESC LIMIT ?", limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []LogResult
	for rows.Next() {
		var l LogResult
		if err := rows.Scan(&l.Time, &l.Service, &l.Level, &l.Message); err != nil {
			continue
		}
		results = append(results, l)
	}
	return results, nil
}
