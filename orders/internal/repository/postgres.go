package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"vyshmarket/internal/apperror"
	"vyshmarket/internal/events"
	"vyshmarket/internal/outbox"
	"vyshmarket/orders/internal/service"
)

type OrderStore struct {
	db *pgxpool.Pool
}

func NewOrderStore(ctx context.Context, db *pgxpool.Pool) (*OrderStore, error) {
	_, err := db.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS orders (
			id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
			user_id TEXT NOT NULL,
			amount BIGINT NOT NULL CHECK (amount > 0),
			description TEXT NOT NULL,
			status TEXT NOT NULL CHECK (status IN ('NEW', 'FINISHED', 'CANCELLED'))
		);
		CREATE INDEX IF NOT EXISTS orders_user_id_idx ON orders (user_id, id);
	`+outbox.Schema)
	if err != nil {
		return nil, err
	}
	return &OrderStore{db: db}, nil
}

func (s *OrderStore) Create(ctx context.Context, order service.Order) (service.Order, error) {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return service.Order{}, err
	}
	defer tx.Rollback(ctx)

	err = tx.QueryRow(ctx, `
		INSERT INTO orders (user_id, amount, description, status)
		VALUES ($1, $2, $3, $4)
		RETURNING id
	`, order.UserID, order.Amount, order.Description, order.Status).Scan(&order.ID)
	if err != nil {
		return service.Order{}, err
	}

	request := events.PaymentRequest{
		OrderID: order.ID, UserID: order.UserID, Amount: order.Amount,
	}
	if err := outbox.Add(ctx, tx, order.ID, request); err != nil {
		return service.Order{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return service.Order{}, err
	}
	return order, nil
}

func (s *OrderStore) List(ctx context.Context, userID string) ([]service.Order, error) {
	rows, err := s.db.Query(ctx, `
		SELECT id, user_id, amount, description, status
		FROM orders WHERE user_id = $1 ORDER BY id
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make([]service.Order, 0)
	for rows.Next() {
		var order service.Order
		if err := rows.Scan(&order.ID, &order.UserID, &order.Amount, &order.Description, &order.Status); err != nil {
			return nil, err
		}
		result = append(result, order)
	}
	return result, rows.Err()
}

func (s *OrderStore) Get(ctx context.Context, userID string, id int64) (service.Order, error) {
	var order service.Order
	err := s.db.QueryRow(ctx, `
		SELECT id, user_id, amount, description, status
		FROM orders WHERE user_id = $1 AND id = $2
	`, userID, id).Scan(&order.ID, &order.UserID, &order.Amount, &order.Description, &order.Status)
	if errors.Is(err, pgx.ErrNoRows) {
		return service.Order{}, apperror.ErrNotFound
	}
	return order, err
}

func (s *OrderStore) SetStatus(ctx context.Context, id int64, status service.Status) error {
	_, err := s.db.Exec(ctx, `
		UPDATE orders SET status = $1 WHERE id = $2 AND status = 'NEW'
	`, status, id)
	return err
}
