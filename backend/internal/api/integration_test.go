Integration test
 · GO
package api_test
 
import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"
 
	"eatme/internal/api"
	"eatme/internal/config"
	"eatme/internal/store"
 
	"github.com/jackc/pgx/v5"
)
 
// TestGroceryFlow runs the main user journey against the real router and PostgreSQL:
// signup -> login -> add item -> add variant -> add instance -> record usage.
// It is skipped when TEST_DATABASE_URL is not set.
func TestGroceryFlow(t *testing.T) {
	dbURL := os.Getenv("TEST_DATABASE_URL")
	if dbURL == "" {
		t.Skip("TEST_DATABASE_URL not set; skipping integration test")
	}
 
	// Start from an empty database.
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	conn, err := pgx.Connect(ctx, dbURL)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	if _, err := conn.Exec(ctx, "TRUNCATE kitchen.users RESTART IDENTITY CASCADE"); err != nil {
		t.Fatalf("truncate (is the schema applied?): %v", err)
	}
	conn.Close(ctx)
 
	s, err := store.NewStore(context.Background(), dbURL)
	if err != nil {
		t.Fatalf("store: %v", err)
	}
	t.Cleanup(s.Close)
 
	srv := httptest.NewServer(api.NewRouter(config.Config{JWTSecret: "integration-test-secret"}, s))
	t.Cleanup(srv.Close)
 
	// call sends a JSON request, checks the status, and decodes the response into out.
	call := func(method, path, token string, in, out any, wantStatus int) {
		t.Helper()
		var body io.Reader
		if in != nil {
			b, err := json.Marshal(in)
			if err != nil {
				t.Fatal(err)
			}
			body = bytes.NewReader(b)
		}
		req, err := http.NewRequest(method, srv.URL+path, body)
		if err != nil {
			t.Fatal(err)
		}
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		raw, _ := io.ReadAll(resp.Body)
		if resp.StatusCode != wantStatus {
			t.Fatalf("%s %s: expected %d, got %d: %s", method, path, wantStatus, resp.StatusCode, raw)
		}
		if out != nil {
			if err := json.Unmarshal(raw, out); err != nil {
				t.Fatalf("%s %s: decode %q: %v", method, path, raw, err)
			}
		}
	}
 
	// Signup.
	var created struct {
		ID int `json:"id"`
	}
	call("POST", "/create", "", map[string]string{
		"first_name":    "Test",
		"last_name":     "User",
		"email":         "flow@example.com",
		"password":      "correct-horse",
		"date_of_birth": "1990-01-01",
		"gender":        "Others",
	}, &created, http.StatusCreated)
	if created.ID <= 0 {
		t.Fatalf("expected a user id, got %d", created.ID)
	}
 
	// Login.
	var login struct {
		Token string `json:"token"`
	}
	call("POST", "/login", "", map[string]string{
		"email": "flow@example.com", "password": "correct-horse",
	}, &login, http.StatusOK)
	if login.Token == "" {
		t.Fatal("expected a token")
	}
 
	// Add groceries: item -> variant -> instance (2 x 1000 g).
	var item struct {
		ItemID int `json:"item_id"`
	}
	call("POST", "/items", login.Token, map[string]string{"item_name": "Milk"}, &item, http.StatusCreated)
 
	var variant struct {
		VariantID int `json:"variant_id"`
	}
	call("POST", "/variants", login.Token, map[string]any{
		"item_id":              item.ItemID,
		"variant_name":         "Whole",
		"typical_weight_grams": 1000,
		"serving_grams":        250,
		"default_expiry_days":  7,
	}, &variant, http.StatusCreated)
 
	var instance struct {
		InstanceID int `json:"instance_id"`
		TotalGrams int `json:"total_grams"`
	}
	call("POST", "/instances", login.Token, map[string]int{
		"variant_id": variant.VariantID,
		"quantity":   2,
	}, &instance, http.StatusCreated)
	if instance.TotalGrams != 2000 {
		t.Fatalf("total_grams = %d, want 2000", instance.TotalGrams)
	}
 
	// Record usage.
	var used struct {
		GramsUsed      int `json:"grams_used"`
		GramsRemaining int `json:"grams_remaining"`
	}
	call("POST", "/instances/use", login.Token, map[string]any{
		"instance_id": instance.InstanceID,
		"grams":       500,
	}, &used, http.StatusOK)
	if used.GramsUsed != 500 || used.GramsRemaining != 1500 {
		t.Fatalf("unexpected usage result: %+v", used)
	}
}