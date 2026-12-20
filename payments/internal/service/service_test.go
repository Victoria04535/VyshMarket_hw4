package service

import (
	"context"
	"errors"
	"strings"
	"testing"

	"vyshmarket/internal/apperror"
	"vyshmarket/internal/events"
	"vyshmarket/internal/validation"
)

type inboxRepository struct {
	Repository
	saved []events.PaymentRequest
}

func (r *inboxRepository) SaveRequest(_ context.Context, request events.PaymentRequest) error {
	r.saved = append(r.saved, request)
	return nil
}

func TestReceivePayment(t *testing.T) {
	tests := []struct {
		name    string
		request events.PaymentRequest
		valid   bool
	}{
		{"valid", events.PaymentRequest{OrderID: 1, UserID: "student-1", Amount: 10}, true},
		{"missing order ID", events.PaymentRequest{UserID: "student-1", Amount: 10}, false},
		{"negative order ID", events.PaymentRequest{OrderID: -1, UserID: "student-1", Amount: 10}, false},
		{"missing user ID", events.PaymentRequest{OrderID: 1, Amount: 10}, false},
		{"blank user ID", events.PaymentRequest{OrderID: 1, UserID: " ", Amount: 10}, false},
		{"long user ID", events.PaymentRequest{OrderID: 1, UserID: strings.Repeat("a", validation.MaxUserIDBytes+1), Amount: 10}, false},
		{"invalid user ID", events.PaymentRequest{OrderID: 1, UserID: "bad\x00", Amount: 10}, false},
		{"missing amount", events.PaymentRequest{OrderID: 1, UserID: "student-1"}, false},
		{"negative amount", events.PaymentRequest{OrderID: 1, UserID: "student-1", Amount: -1}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &inboxRepository{}
			service := NewService(repo)
			err := service.ReceivePayment(context.Background(), tt.request)
			if tt.valid {
				if err != nil || len(repo.saved) != 1 || repo.saved[0] != tt.request {
					t.Errorf("error = %v, saved = %+v", err, repo.saved)
				}
			} else if !errors.Is(err, apperror.ErrInvalidEvent) || len(repo.saved) != 0 {
				t.Errorf("error = %v, saved = %+v; want invalid event without insert", err, repo.saved)
			}
		})
	}
}
