package db

import (
	"context"
	"fmt"
	"task_tracker/internal/config"

	"github.com/jackc/pgx/v5"
)

func Connect(ctx *context.Context, cfg *config.AppConfig) (*pgx.Conn, error) {
	dsn := fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=disable",
		cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPassword, cfg.DBName,
	)

	conn, err := pgx.Connect(*ctx, dsn)
	if err != nil {
		return nil, fmt.Errorf("Unable to connect to database: %v", err)
	}

	// defer conn.Close(*ctx)

	fmt.Println("Successfully connected!")

	return conn, nil
}

type Query struct {
	conn *pgx.Conn
}

func NewQuery(conn *pgx.Conn) *Query {
	return &Query{conn: conn}
}
