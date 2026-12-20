package service

import (
	"context"

	"vyshmarket/internal/apperror"
	"vyshmarket/internal/events"
	"vyshmarket/internal/validation"
)

type Account struct {
	UserID  string `json:"user_id"`
	Balance int64  `json:"balance"`
}

type Debit func(context.Context, string, int64) (bool, error)

type PaymentHandler func(context.Context, events.PaymentRequest, Debit) (events.PaymentResult, error)

type Repository interface {
	Create(context.Context, string) (Account, error)
	TopUp(context.Context, string, int64) (Account, error)
	Balance(context.Context, string) (Account, error)
	SaveRequest(context.Context, events.PaymentRequest) error
	ProcessNext(context.Context, PaymentHandler) (bool, error)
}

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(ctx context.Context, userID string) (Account, error) {
	return s.repo.Create(ctx, userID)
}

func (s *Service) TopUp(ctx context.Context, userID string, amount int64) (Account, error) {
	if amount <= 0 {
		return Account{}, apperror.ErrInvalidAmount
	}
	return s.repo.TopUp(ctx, userID, amount)
}

func (s *Service) Balance(ctx context.Context, userID string) (Account, error) {
	return s.repo.Balance(ctx, userID)
}

func (s *Service) ReceivePayment(ctx context.Context, request events.PaymentRequest) error {
	if request.OrderID <= 0 || !validation.UserID(request.UserID) || request.Amount <= 0 {
		return apperror.ErrInvalidEvent
	}
	return s.repo.SaveRequest(ctx, request)
}

func (s *Service) ProcessNext(ctx context.Context) (bool, error) {
	return s.repo.ProcessNext(ctx, func(ctx context.Context, request events.PaymentRequest, debit Debit) (events.PaymentResult, error) {
		success, err := debit(ctx, request.UserID, request.Amount)
		return events.PaymentResult{OrderID: request.OrderID, Success: &success}, err
	})
}
