package httpapi

import (
	"net/http"

	"vyshmarket/internal/httpx"
	"vyshmarket/payments/internal/service"
)

func NewHandler(svc *service.Service) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /accounts", httpx.WithUser(func(w http.ResponseWriter, r *http.Request, userID string) {
		account, err := svc.Create(r.Context(), userID)
		httpx.Respond(w, http.StatusCreated, account, err)
	}))

	mux.HandleFunc("POST /accounts/top-up", httpx.WithUser(func(w http.ResponseWriter, r *http.Request, userID string) {
		var input struct {
			Amount int64 `json:"amount"`
		}
		if !httpx.ReadJSON(w, r, &input) {
			return
		}
		account, err := svc.TopUp(r.Context(), userID, input.Amount)
		httpx.Respond(w, http.StatusOK, account, err)
	}))

	mux.HandleFunc("GET /accounts/balance", httpx.WithUser(func(w http.ResponseWriter, r *http.Request, userID string) {
		account, err := svc.Balance(r.Context(), userID)
		httpx.Respond(w, http.StatusOK, account, err)
	}))

	return mux
}
