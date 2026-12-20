package events

const (
	PaymentRequested = "payment.requested"
	PaymentCompleted = "payment.completed"
)

type PaymentRequest struct {
	OrderID int64  `json:"order_id"`
	UserID  string `json:"user_id"`
	Amount  int64  `json:"amount"`
}

type PaymentResult struct {
	OrderID int64 `json:"order_id"`
	Success *bool `json:"success"` 
}
