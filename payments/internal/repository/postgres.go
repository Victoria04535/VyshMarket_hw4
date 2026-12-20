package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"vyshmarket/internal/apperror"
	"vyshmarket/internal/events"
	"vyshmarket/internal/outbox"
	"vyshmarket/payments/internal/service"
)

type PaymentStore struct {
	db *pgxpool.Pool
}

func NewPaymentStore(ctx context.Context, db *pgxpool.Pool) (*PaymentStore, error) {
	_, err := db.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS accounts (
			user_id TEXT PRIMARY KEY,
			balance BIGINT NOT NULL DEFAULT 0 CHECK (balance >= 0)
		);
		CREATE TABLE IF NOT EXISTS inbox (
			order_id BIGINT PRIMARY KEY,
			user_id TEXT NOT NULL,
			amount BIGINT NOT NULL CHECK (amount > 0),
			processed BOOLEAN NOT NULL DEFAULT FALSE
		);
		CREATE INDEX IF NOT EXISTS inbox_pending_idx ON inbox (order_id) WHERE NOT processed;
	`+outbox.Schema)
	if err != nil {
		return nil, err
	}
	return &PaymentStore{db: db}, nil
}

func (s *PaymentStore) Create(ctx context.Context, userID string) (service.Account, error) {
	var account service.Account
	err := s.db.QueryRow(ctx, `
		INSERT INTO accounts (user_id) VALUES ($1)
		ON CONFLICT (user_id) DO NOTHING
		RETURNING user_id, balance
	`, userID).Scan(&account.UserID, &account.Balance)
	if errors.Is(err, pgx.ErrNoRows) {
		return service.Account{}, apperror.ErrAccountExists
	}
	return account, err
}

func (s *PaymentStore) TopUp(ctx context.Context, userID string, amount int64) (service.Account, error) {
	var account service.Account
	err := s.db.QueryRow(ctx, `
		UPDATE accounts SET balance = balance + $2
		WHERE user_id = $1 RETURNING user_id, balance
	`, userID, amount).Scan(&account.UserID, &account.Balance)
	if errors.Is(err, pgx.ErrNoRows) {
		return service.Account{}, apperror.ErrNotFound
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "22003" {
		return service.Account{}, apperror.ErrBalanceLimit
	}
	return account, err
}

func (s *PaymentStore) Balance(ctx context.Context, userID string) (service.Account, error) {
	var account service.Account
	err := s.db.QueryRow(ctx, `
		SELECT user_id, balance FROM accounts WHERE user_id = $1
	`, userID).Scan(&account.UserID, &account.Balance)
	if errors.Is(err, pgx.ErrNoRows) {
		return service.Account{}, apperror.ErrNotFound
	}
	return account, err
}

func (s *PaymentStore) SaveRequest(ctx context.Context, request events.PaymentRequest) error {
	_, err := s.db.Exec(ctx, `
		INSERT INTO inbox (order_id, user_id, amount) VALUES ($1, $2, $3)
		ON CONFLICT (order_id) DO NOTHING
	`, request.OrderID, request.UserID, request.Amount)
	return err
}

func (s *PaymentStore) ProcessNext(ctx context.Context, handle service.PaymentHandler) (bool, error) {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer tx.Rollback(ctx)

	var request events.PaymentRequest
	err = tx.QueryRow(ctx, `
		SELECT order_id, user_id, amount FROM inbox
		WHERE NOT processed ORDER BY order_id
		LIMIT 1 FOR UPDATE SKIP LOCKED
	`).Scan(&request.OrderID, &request.UserID, &request.Amount)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}

	debit := func(ctx context.Context, userID string, amount int64) (bool, error) {
		tag, err := tx.Exec(ctx, `
			UPDATE accounts SET balance = balance - $2
			WHERE user_id = $1 AND balance >= $2
		`, userID, amount)
		return tag.RowsAffected() == 1, err
	}

	result, err := handle(ctx, request, debit)
	if err != nil {
		return false, err
	}
	if err := outbox.Add(ctx, tx, request.OrderID, result); err != nil {
		return false, err
	}
	_, err = tx.Exec(ctx, `UPDATE inbox SET processed = TRUE WHERE order_id = $1`, request.OrderID)
	if err != nil {
		return false, err
	}
	if err := tx.Commit(ctx); err != nil {
		return false, err
	}
	return true, nil
}
