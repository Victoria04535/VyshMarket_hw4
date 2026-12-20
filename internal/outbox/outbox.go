package outbox

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const Schema = `
	CREATE TABLE IF NOT EXISTS outbox (
		order_id BIGINT PRIMARY KEY,
		payload JSONB NOT NULL
	);
`

func Add(ctx context.Context, tx pgx.Tx, orderID int64, event any) error {
	payload, err := json.Marshal(event)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `INSERT INTO outbox (order_id, payload) VALUES ($1, $2)`, orderID, payload)
	return err
}

func PublishNext(ctx context.Context, db *pgxpool.Pool, publish func(context.Context, []byte) error) (bool, error) {
	tx, err := db.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer tx.Rollback(ctx)

	var orderID int64
	var payload []byte
	err = tx.QueryRow(ctx, `
		SELECT order_id, payload FROM outbox ORDER BY order_id
		LIMIT 1 FOR UPDATE SKIP LOCKED
	`).Scan(&orderID, &payload)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}

	if err := publish(ctx, payload); err != nil {
		return false, err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM outbox WHERE order_id = $1`, orderID); err != nil {
		return false, err
	}
	if err := tx.Commit(ctx); err != nil {
		return false, err
	}
	return true, nil
}
