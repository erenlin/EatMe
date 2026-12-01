package controller

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
)

// These tests cover the request checks that run before the database is touched,
// so the controller is built with a nil store.

func expiryRequest(method, id, body string, userID any) *http.Request {
	r := httptest.NewRequest(method, "/variants/"+id+"/expiry", strings.NewReader(body))
	r.SetPathValue("id", id)
	if userID != nil {
		r = r.WithContext(context.WithValue(r.Context(), userIDKey, userID))
	}
	return r
}

func TestExpiryRejectsBadRequests(t *testing.T) {
	c := NewExpiryController(nil)

	tests := []struct {
		name       string
		handler    http.HandlerFunc
		method     string
		id         string
		body       string
		userID     any
		wantStatus int
		wantBody   string
	}{
		{"get without login", c.Get, "GET", "1", "", nil, 401, "unauthorized"},
		{"get with zero user id", c.Get, "GET", "1", "", 0, 401, "unauthorized"},
		{"get with non-numeric id", c.Get, "GET", "abc", "", 7, 400, "invalid variant_id"},
		{"get with negative id", c.Get, "GET", "-3", "", 7, 400, "invalid variant_id"},

		{"set with bad json", c.Set, "POST", "1", "{", 7, 400, "invalid request body"},
		{"set with unknown field", c.Set, "POST", "1", `{"store_mode":"fridge","expiry_days":3,"x":1}`, 7, 400, "invalid request body"},
		{"set missing expiry_days", c.Set, "POST", "1", `{"store_mode":"fridge"}`, 7, 400, "missing required fields"},
		{"set missing store_mode", c.Set, "POST", "1", `{"expiry_days":3}`, 7, 400, "missing required fields"},
		{"set with unknown store_mode", c.Set, "POST", "1", `{"store_mode":"pantry","expiry_days":3}`, 7, 400, "invalid store_mode"},
		{"set with 0 days", c.Set, "POST", "1", `{"store_mode":"fridge","expiry_days":0}`, 7, 400, "expiry_days must be between 1 and 3650"},
		{"set with too many days", c.Set, "POST", "1", `{"store_mode":"room","expiry_days":3651}`, 7, 400, "expiry_days must be between 1 and 3650"},

		{"delete with bad json", c.Delete, "DELETE", "1", "", 7, 400, "invalid request body"},
		{"delete missing store_mode", c.Delete, "DELETE", "1", `{}`, 7, 400, "missing store_mode"},
		{"delete with blank store_mode", c.Delete, "DELETE", "1", `{"store_mode":"  "}`, 7, 400, "missing store_mode"},
		{"delete with unknown store_mode", c.Delete, "DELETE", "1", `{"store_mode":"cellar"}`, 7, 400, "invalid store_mode"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			tt.handler(w, expiryRequest(tt.method, tt.id, tt.body, tt.userID))

			if w.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d (body %q)", w.Code, tt.wantStatus, w.Body.String())
			}
			if got := strings.TrimSpace(w.Body.String()); got != tt.wantBody {
				t.Fatalf("body = %q, want %q", got, tt.wantBody)
			}
		})
	}
}

func TestExpiryError(t *testing.T) {
	tests := []struct {
		name       string
		err        error
		operation  string
		wantStatus int
		wantBody   string
	}{
		{"null value", &pgconn.PgError{Code: "23502"}, "set", 400, "invalid expiry data"},
		{"bad text value", &pgconn.PgError{Code: "22P02"}, "set", 400, "invalid expiry data"},
		{"number out of range", &pgconn.PgError{Code: "22003"}, "set", 400, "invalid expiry data"},
		{"check failed on set", &pgconn.PgError{Code: "23514"}, "set", 400, "invalid expiry_days"},
		{"check failed on delete (default mode)", &pgconn.PgError{Code: "23514"}, "delete", 409, "cannot delete default store mode expiry"},
		{"no expiry for that mode", &pgconn.PgError{Code: "P0002", Detail: "store_mode"}, "delete", 404, "expiry not found for store mode"},
		{"missing variant on delete", &pgconn.PgError{Code: "P0002"}, "delete", 404, "variant not found"},
		{"missing variant on get", &pgconn.PgError{Code: "P0002", Detail: "store_mode"}, "get", 404, "variant not found"},
		{"unknown postgres error", &pgconn.PgError{Code: "40001"}, "get", 500, "server error"},
		{"non-postgres error", errors.New("connection reset"), "get", 500, "server error"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			expiryError(w, tt.err, tt.operation)

			if w.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", w.Code, tt.wantStatus)
			}
			if got := strings.TrimSpace(w.Body.String()); got != tt.wantBody {
				t.Fatalf("body = %q, want %q", got, tt.wantBody)
			}
		})
	}
}
