package broker

import (
	"context"
	"errors"
	"testing"

	"vyshmarket/internal/apperror"
	"vyshmarket/internal/events"
)

func TestDecodeAndHandle(t *testing.T) {
	temporary := errors.New("database unavailable")
	tests := []struct {
		name       string
		payload    string
		handlerErr error
		want       error
		called     bool
	}{
		{"valid", `{"order_id":1,"success":true}`, nil, nil, true},
		{"invalid JSON", `{"order_id":`, nil, apperror.ErrInvalidEvent, false},
		{"invalid UTF-8", `{"order_id":1,"success":"` + "\xff" + `"}`, nil, apperror.ErrInvalidEvent, false},
		{"wrong type", `{"order_id":1,"success":"true"}`, nil, apperror.ErrInvalidEvent, false},
		{"invalid event", `{"order_id":1}`, apperror.ErrInvalidEvent, apperror.ErrInvalidEvent, true},
		{"temporary error", `{"order_id":1,"success":false}`, temporary, temporary, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			called := false
			err := decodeAndHandle(context.Background(), []byte(tt.payload), func(_ context.Context, _ events.PaymentResult) error {
				called = true
				return tt.handlerErr
			})
			if !errors.Is(err, tt.want) || called != tt.called {
				t.Errorf("error = %v, called = %t; want %v, %t", err, called, tt.want, tt.called)
			}
		})
	}
}
