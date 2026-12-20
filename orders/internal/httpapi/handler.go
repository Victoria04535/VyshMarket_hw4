package httpapi

import (
	"net/http"
	"strconv"

	"vyshmarket/internal/httpx"
	"vyshmarket/orders/internal/service"
)

func NewHandler(svc *service.Service) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /orders", httpx.WithUser(func(w http.ResponseWriter, r *http.Request, userID string) {
		var input struct {
			Amount      int64  `json:"amount"`
			Description string `json:"description"`
		}
		if !httpx.ReadJSON(w, r, &input) {
			return
		}
		order, err := svc.Create(r.Context(), userID, input.Amount, input.Description)
		httpx.Respond(w, http.StatusCreated, order, err)
	}))

	mux.HandleFunc("GET /orders", httpx.WithUser(func(w http.ResponseWriter, r *http.Request, userID string) {
		result, err := svc.List(r.Context(), userID)
		httpx.Respond(w, http.StatusOK, result, err)
	}))

	mux.HandleFunc("GET /orders/{id}", httpx.WithUser(func(w http.ResponseWriter, r *http.Request, userID string) {
		id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
		if err != nil || id <= 0 {
			httpx.WriteError(w, http.StatusBadRequest, "invalid order id")
			return
		}
		order, err := svc.Get(r.Context(), userID, id)
		httpx.Respond(w, http.StatusOK, order, err)
	}))

	return mux
}
