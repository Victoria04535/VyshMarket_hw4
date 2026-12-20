package service

import (
	"context"

	"vyshmarket/internal/apperror"
	"vyshmarket/internal/events"
	"vyshmarket/internal/validation"
)

type Status string

const (
	New       Status = "NEW"
	Finished  Status = "FINISHED"
	Cancelled Status = "CANCELLED"
)

type Order struct {
	ID          int64  `json:"id"`
	UserID      string `json:"user_id"`
	Amount      int64  `json:"amount"`
	Description string `json:"description"`
	Status      Status `json:"status"`
}

type Repository interface {
	Create(context.Context, Order) (Order, error)
	List(context.Context, string) ([]Order, error)
	Get(context.Context, string, int64) (Order, error)
	SetStatus(context.Context, int64, Status) error
}

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(ctx context.Context, userID string, amount int64, description string) (Order, error) {
	if amount <= 0 {
		return Order{}, apperror.ErrInvalidAmount
	}
	if !validation.Text(description) {
		return Order{}, apperror.ErrInvalidDescription
	}
	return s.repo.Create(ctx, Order{
		UserID: userID, Amount: amount, Description: description, Status: New,
	})
}

func (s *Service) List(ctx context.Context, userID string) ([]Order, error) {
	return s.repo.List(ctx, userID)
}

func (s *Service) Get(ctx context.Context, userID string, id int64) (Order, error) {
	return s.repo.Get(ctx, userID, id)
}

func (s *Service) CompletePayment(ctx context.Context, result events.PaymentResult) error {
	if result.OrderID <= 0 || result.Success == nil {
		return apperror.ErrInvalidEvent
	}

	status := Cancelled
	if *result.Success {
		status = Finished
	}
	return s.repo.SetStatus(ctx, result.OrderID, status)
}
