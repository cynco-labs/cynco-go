package cynco

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestNewUsesDefaultsAndEnvAPIKey(t *testing.T) {
	t.Setenv("CYNCO_API_KEY", "cak_env")

	client := New("")

	if client.BaseURL() != defaultBaseURL {
		t.Fatalf("BaseURL() = %q, want %q", client.BaseURL(), defaultBaseURL)
	}
	if client.apiKey != "cak_env" {
		t.Fatalf("apiKey = %q, want env key", client.apiKey)
	}
	if client.HTTPClient().Timeout != 30*time.Second {
		t.Fatalf("timeout = %s, want 30s", client.HTTPClient().Timeout)
	}
}

func TestDoSendsAuthenticatedJSONRequest(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/customers" {
			t.Fatalf("path = %q, want /api/v1/customers", r.URL.Path)
		}
		if r.URL.Query().Get("limit") != "1" {
			t.Fatalf("limit query = %q, want 1", r.URL.Query().Get("limit"))
		}
		if got := r.Header.Get("Authorization"); got != "Bearer cak_test" {
			t.Fatalf("Authorization = %q", got)
		}
		if got := r.Header.Get("User-Agent"); got != userAgent {
			t.Fatalf("User-Agent = %q", got)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"success":true,"data":[{"id":"cust_1"}]}`))
	}))
	defer server.Close()

	client := New("cak_test", WithBaseURL(server.URL+"/api/v1"))

	var out map[string]any
	if err := client.Do(context.Background(), http.MethodGet, "/customers?limit=1", nil, &out); err != nil {
		t.Fatalf("Do() error = %v", err)
	}

	data, ok := out["data"].([]any)
	if !ok || len(data) != 1 {
		t.Fatalf("decoded data = %#v", out["data"])
	}
}

func TestDoEncodesRequestBody(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Content-Type"); got != "application/json" {
			t.Fatalf("Content-Type = %q", got)
		}

		var body map[string]string
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("decode request body: %v", err)
		}
		if body["name"] != "Acme" {
			t.Fatalf("name = %q, want Acme", body["name"])
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"success":true,"data":{"id":"cust_1"}}`))
	}))
	defer server.Close()

	client := New("cak_test", WithBaseURL(server.URL+"/api/v1"))

	var out map[string]any
	err := client.Do(context.Background(), http.MethodPost, "customers", map[string]string{"name": "Acme"}, &out)
	if err != nil {
		t.Fatalf("Do() error = %v", err)
	}
}

func TestDoParsesAPIError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusUnprocessableEntity)
		_, _ = w.Write([]byte(`{"success":false,"error":{"code":"VALIDATION_ERROR","message":"Invalid input","details":[{"field":"name","message":"Required"}]},"meta":{"requestId":"req_123"}}`))
	}))
	defer server.Close()

	client := New("cak_test", WithBaseURL(server.URL+"/api/v1"))

	err := client.Do(context.Background(), http.MethodPost, "/customers", map[string]string{}, nil)
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("error = %T, want *APIError", err)
	}
	if apiErr.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("StatusCode = %d", apiErr.StatusCode)
	}
	if apiErr.Code != "VALIDATION_ERROR" || apiErr.RequestID != "req_123" {
		t.Fatalf("api error = %#v", apiErr)
	}
	if len(apiErr.Details) != 1 || apiErr.Details[0].Field != "name" {
		t.Fatalf("details = %#v", apiErr.Details)
	}
}

func TestDoRequiresAPIKey(t *testing.T) {
	t.Setenv("CYNCO_API_KEY", "")

	client := New("")
	err := client.Do(context.Background(), http.MethodGet, "/customers", nil, nil)
	if !errors.Is(err, ErrMissingAPIKey) {
		t.Fatalf("error = %v, want ErrMissingAPIKey", err)
	}
}

func TestDoCanWriteRawResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"success":true}`))
	}))
	defer server.Close()

	client := New("cak_test", WithBaseURL(server.URL+"/api/v1"))

	var out strings.Builder
	if err := client.Do(context.Background(), http.MethodGet, "/openapi", nil, &out); err != nil {
		t.Fatalf("Do() error = %v", err)
	}
	if out.String() != `{"success":true}` {
		t.Fatalf("raw response = %q", out.String())
	}
}
