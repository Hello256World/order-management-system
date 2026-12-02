package repository

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"time"

	"github.com/Hello256World/oms/notification-service/internal/model"
	_ "github.com/jackc/pgx/v5/stdlib"
)

func OpenDB(ctx context.Context, dsn string) (*sql.DB, error) {
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, fmt.Errorf("open db: %w", err)
	}

	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(30 * time.Minute)

	const maxAttempts = 10
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		pingCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
		err = db.PingContext(pingCtx)
		cancel()
		if err == nil {
			slog.Info("database connected")
			return db, nil
		}

		slog.Warn("database not ready, retrying", "attempt", attempt, "error", err)
		select {
		case <-time.After(time.Duration(attempt) * time.Second):
		case <-ctx.Done():
			db.Close()
			return nil, ctx.Err()
		}
	}

	db.Close()
	return nil, fmt.Errorf("database not reachable after %d attempts: %w", maxAttempts, err)
}

type PostgresRepository struct {
	db *sql.DB
}

func NewPostgresRepository(db *sql.DB) *PostgresRepository {
	return &PostgresRepository{db: db}
}

func (r *PostgresRepository) Create(ctx context.Context, eventType, message string) (model.Notification, error) {
	n := model.Notification{Type: eventType, Message: message}
	err := r.db.QueryRowContext(ctx,
		`INSERT INTO notifications (type, message) VALUES ($1, $2) RETURNING id, created_at`,
		eventType, message,
	).Scan(&n.ID, &n.CreatedAt)
	if err != nil {
		return model.Notification{}, err
	}
	n.CreatedAt = n.CreatedAt.UTC()
	return n, nil
}

func (r *PostgresRepository) List(ctx context.Context) ([]model.Notification, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, type, message, created_at FROM notifications ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]model.Notification, 0)
	for rows.Next() {
		var n model.Notification
		if err := rows.Scan(&n.ID, &n.Type, &n.Message, &n.CreatedAt); err != nil {
			return nil, err
		}
		n.CreatedAt = n.CreatedAt.UTC()
		items = append(items, n)
	}
	return items, rows.Err()
}
