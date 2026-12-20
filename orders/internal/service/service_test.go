package service

import (
	"context"
	"errors"
	"testing"

	"vyshmarket/internal/apperror"
	"vyshmarket/internal/events"
)

type statusRepository struct {
	Repository
	id     int64
	status Status
	calls  int
}

func (r *statusRepository) SetStatus(_ context.Context, id int64, status Status) error {
	r.id, r.status = id, status
	r.calls++
	return nil
}

func TestCompletePayment(t *testing.T) {
	success, failure := true, false
	tests := []struct {
		name   string
		result events.PaymentResult
		want   Status
	}{
		{"missing success", events.PaymentResult{OrderID: 1}, ""},
		{"missing order ID", events.PaymentResult{Success: &success}, ""},
		{"negative order ID", events.PaymentResult{OrderID: -1, Success: &success}, ""},
		{"success", events.PaymentResult{OrderID: 1, Success: &success}, Finished},
		{"failure", events.PaymentResult{OrderID: 1, Success: &failure}, Cancelled},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &statusRepository{}
			service := NewService(repo)
			err := service.CompletePayment(context.Background(), tt.result)
			if tt.want == "" {
				if !errors.Is(err, apperror.ErrInvalidEvent) || repo.calls != 0 {
					t.Fatalf("error = %v, calls = %d; want invalid event without update", err, repo.calls)
				}
				return
			}
			if err != nil || repo.calls != 1 || repo.id != tt.result.OrderID || repo.status != tt.want {
				t.Errorf("error = %v, repository = %+v", err, repo)
			}
		})
	}
}

func TestCreateRejectsInvalidDescription(t *testing.T) {
	service := NewService(&statusRepository{})
	for _, description := range []string{"bad\x00text", "bad\xfftext"} {
		_, err := service.Create(context.Background(), "student-1", 10, description)
		if !errors.Is(err, apperror.ErrInvalidDescription) {
			t.Errorf("description %q: error = %v, want invalid description", description, err)
		}
	}
}
