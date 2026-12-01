package api_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"eatme/internal/api"
	"eatme/internal/config"
	"eatme/internal/store"
)

type env struct {
	t   *testing.T
	srv *httptest.Server
}

func newEnv(t *testing.T) *env {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	s, err := store.NewStore(context.Background(), url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Close)
	srv := httptest.NewServer(api.NewRouter(config.Config{JWTSecret: "test-secret"}, s))
	t.Cleanup(srv.Close)
	return &env{t, srv}
}

// do sends a request and returns the status and the decoded JSON body (nil for plain-text errors).
func (e *env) do(method, path, token string, body any) (int, any) {
	e.t.Helper()
	var buf bytes.Buffer
	if body != nil {
		_ = json.NewEncoder(&buf).Encode(body)
	}
	req, err := http.NewRequest(method, e.srv.URL+path, &buf)
	if err != nil {
		e.t.Fatal(err)
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		e.t.Fatal(err)
	}
	defer resp.Body.Close()
	var out any
	_ = json.NewDecoder(resp.Body).Decode(&out)
	return resp.StatusCode, out
}

func (e *env) num(v any, key string) int {
	e.t.Helper()
	m, ok := v.(map[string]any)
	if !ok {
		e.t.Fatalf("want JSON object, got %v", v)
	}
	f, ok := m[key].(float64)
	if !ok {
		e.t.Fatalf("missing numeric field %q in %v", key, m)
	}
	return int(f)
}

func (e *env) expect(got, want int, what string) {
	e.t.Helper()
	if got != want {
		e.t.Fatalf("%s: status %d, want %d", what, got, want)
	}
}

func (e *env) signup() string {
	email := fmt.Sprintf("ci_%d@example.com", time.Now().UnixNano())
	code, _ := e.do("POST", "/create", "", map[string]string{
		"first_name": "Ci", "last_name": "Test", "email": email,
		"password": "hunter2", "date_of_birth": "2000-01-01", "gender": "Male",
	})
	e.expect(code, http.StatusCreated, "signup")
	return email
}

func (e *env) login(email, password string) (int, any) {
	return e.do("POST", "/login", "", map[string]string{"email": email, "password": password})
}

func (e *env) token(email string) string {
	code, body := e.login(email, "hunter2")
	e.expect(code, http.StatusOK, "login")
	tok, _ := body.(map[string]any)["token"].(string)
	if tok == "" {
		e.t.Fatal("login returned no token")
	}
	return tok
}

func TestSignupAndLogin(t *testing.T) {
	e := newEnv(t)
	email := e.signup()

	// Duplicate signup is rejected.
	code, _ := e.do("POST", "/create", "", map[string]string{
		"first_name": "Ci", "last_name": "Test", "email": email,
		"password": "hunter2", "date_of_birth": "2000-01-01", "gender": "Male",
	})
	e.expect(code, http.StatusConflict, "duplicate signup")

	tok := e.token(email)

	if code, _ := e.login(email, "wrong-password"); code != http.StatusUnauthorized {
		t.Fatalf("wrong password: status %d, want 401", code)
	}
	if code, _ := e.login("nobody_ci@example.com", "hunter2"); code != http.StatusUnauthorized {
		t.Fatalf("unknown email: status %d, want 401", code)
	}

	if code, _ := e.do("GET", "/me", "", nil); code != http.StatusUnauthorized {
		t.Fatalf("no token: status %d, want 401", code)
	}
	if code, _ := e.do("GET", "/me", "not-a-token", nil); code != http.StatusUnauthorized {
		t.Fatalf("bad token: status %d, want 401", code)
	}
	code, _ = e.do("GET", "/me", tok, nil)
	e.expect(code, http.StatusOK, "me with token")
}

func TestAddGroceriesAndRecordUsage(t *testing.T) {
	e := newEnv(t)
	tok := e.token(e.signup())

	// Add groceries: item, variant, instance.
	code, item := e.do("POST", "/items", tok, map[string]string{"item_name": "Apple"})
	e.expect(code, http.StatusCreated, "add item")
	itemID := e.num(item, "item_id")

	code, _ = e.do("POST", "/items", tok, map[string]string{"item_name": "Apple"})
	e.expect(code, http.StatusConflict, "duplicate item")

	code, variant := e.do("POST", "/variants", tok, map[string]any{
		"item_id": itemID, "variant_name": "Whole Apple",
		"typical_weight_grams": 180, "serving_grams": 180, "default_expiry_days": 14,
	})
	e.expect(code, http.StatusCreated, "add variant")
	variantID := e.num(variant, "variant_id")

	code, _ = e.do("POST", "/instances", tok, map[string]any{
		"variant_id": variantID, "quantity": 3, "unit_weight_grams": 180, "store_mode": "room",
	})
	e.expect(code, http.StatusCreated, "add instance")

	// The stock shows up: 3 x 180 = 540 g.
	listPath := fmt.Sprintf("/variants/%d/instances", variantID)
	code, list := e.do("GET", listPath, tok, nil)
	e.expect(code, http.StatusOK, "list instances")
	rows, _ := list.([]any)
	if len(rows) != 1 {
		t.Fatalf("want 1 instance, got %d", len(rows))
	}
	instanceID := e.num(rows[0], "instance_id")
	if got := e.num(rows[0], "grams_remaining"); got != 540 {
		t.Fatalf("grams_remaining %d, want 540", got)
	}

	// Record usage.
	code, used := e.do("POST", "/instances/use", tok, map[string]int{"instance_id": instanceID, "grams": 100})
	e.expect(code, http.StatusOK, "use 100 g")
	if got := e.num(used, "grams_remaining"); got != 440 {
		t.Fatalf("grams_remaining %d, want 440", got)
	}

	// Rejected uses change nothing.
	code, _ = e.do("POST", "/instances/use", tok, map[string]int{"instance_id": instanceID, "grams": 9999})
	e.expect(code, http.StatusBadRequest, "use more than remains")
	code, _ = e.do("POST", "/instances/use", tok, map[string]int{"instance_id": instanceID, "grams": 0})
	e.expect(code, http.StatusBadRequest, "use 0 g")
	code, _ = e.do("POST", "/instances/use", tok, map[string]int{"instance_id": 999999999, "grams": 10})
	e.expect(code, http.StatusNotFound, "use missing instance")
	code, _ = e.do("POST", "/instances/use", "", map[string]int{"instance_id": instanceID, "grams": 10})
	e.expect(code, http.StatusUnauthorized, "use without token")

	_, list = e.do("GET", listPath, tok, nil)
	rows, _ = list.([]any)
	if got := e.num(rows[0], "grams_remaining"); got != 440 {
		t.Fatalf("a rejected use changed the stock: %d, want 440", got)
	}

	// Another user can't use this stock.
	other := e.token(e.signup())
	code, _ = e.do("POST", "/instances/use", other, map[string]int{"instance_id": instanceID, "grams": 10})
	e.expect(code, http.StatusNotFound, "use someone else's instance")

	// Using exactly what's left empties the instance, and it drops off the list.
	code, used = e.do("POST", "/instances/use", tok, map[string]int{"instance_id": instanceID, "grams": 440})
	e.expect(code, http.StatusOK, "use the rest")
	if got := e.num(used, "grams_remaining"); got != 0 {
		t.Fatalf("grams_remaining %d, want 0", got)
	}
	_, list = e.do("GET", listPath, tok, nil)
	if rows, _ := list.([]any); len(rows) != 0 {
		t.Fatalf("used-up instance still listed: %v", rows)
	}
}