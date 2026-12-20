package httpx

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"vyshmarket/internal/validation"
)

func TestReadJSON(t *testing.T) {
	valid := `{"amount":10}`
	tests := []struct {
		name string
		body string
		want int
	}{
		{"valid", valid, http.StatusOK},
		{"trailing whitespace", valid + " \n\t", http.StatusOK},
		{"trailing garbage", valid + " garbage", http.StatusBadRequest},
		{"multiple objects", valid + valid, http.StatusBadRequest},
		{"empty", "", http.StatusBadRequest},
		{"invalid amount type", `{"amount":"10"}`, http.StatusBadRequest},
		{"invalid UTF-8", `{"description":"` + "\xff" + `"}`, http.StatusBadRequest},
		{"exact limit", valid + strings.Repeat(" ", maxBodySize-len(valid)), http.StatusOK},
		{"over limit", valid + strings.Repeat(" ", maxBodySize-len(valid)+1), http.StatusRequestEntityTooLarge},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			r := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tt.body))
			var input struct {
				Amount      int64  `json:"amount"`
				Description string `json:"description"`
			}

			if got := ReadJSON(w, r, &input); got != (tt.want == http.StatusOK) {
				t.Fatalf("ReadJSON = %t, want %t", got, tt.want == http.StatusOK)
			}
			if w.Code != tt.want {
				t.Errorf("status = %d, want %d", w.Code, tt.want)
			}
		})
	}
}

func TestWithUser(t *testing.T) {
	tests := []struct {
		name string
		id   string
		want int
	}{
		{"valid", "student-1", http.StatusOK},
		{"trimmed", " student-1 ", http.StatusOK},
		{"exact limit", strings.Repeat("a", validation.MaxUserIDBytes), http.StatusOK},
		{"empty", "", http.StatusBadRequest},
		{"blank", "   ", http.StatusBadRequest},
		{"too long", strings.Repeat("a", validation.MaxUserIDBytes+1), http.StatusBadRequest},
		{"invalid UTF-8", "\xff", http.StatusBadRequest},
		{"NUL", "student\x00", http.StatusBadRequest},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			called := false
			handler := WithUser(func(w http.ResponseWriter, _ *http.Request, id string) {
				called = true
				if id != strings.TrimSpace(tt.id) {
					t.Errorf("user ID = %q", id)
				}
				w.WriteHeader(http.StatusOK)
			})
			r := httptest.NewRequest(http.MethodGet, "/", nil)
			r.Header.Set("X-User-ID", tt.id)
			w := httptest.NewRecorder()
			handler(w, r)

			if w.Code != tt.want || called != (tt.want == http.StatusOK) {
				t.Errorf("status = %d, called = %t, want status %d", w.Code, called, tt.want)
			}
		})
	}
}
