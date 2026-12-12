package apisec

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type profileUpdate struct {
	DisplayName string `json:"display_name"`
}

func TestAPIGuardControls(t *testing.T) {
	cfg := DefaultGuardConfig()
	cfg.MaxBodyBytes = 128

	handler := NewAPIGuard(cfg, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var payload profileUpdate
		if err := DecodeStrictJSON(r, &payload); err != nil {
			http.Error(w, `{"error":"invalid payload"}`, http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))

	t.Run("rejects non-JSON Content-Type on POST", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/api/profile", strings.NewReader(`{"display_name":"Mo"}`))
		req.Header.Set("Content-Type", "text/plain")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnsupportedMediaType {
			t.Fatalf("expected 415, got %d", rec.Code)
		}
	})

	t.Run("rejects oversized request body with 413", func(t *testing.T) {
		large := `{"display_name":"` + strings.Repeat("A", 256) + `"}`
		req := httptest.NewRequest(http.MethodPost, "/api/profile", strings.NewReader(large))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusRequestEntityTooLarge {
			t.Fatalf("expected 413, got %d", rec.Code)
		}
	})

	t.Run("blocks GraphQL schema introspection when disabled", func(t *testing.T) {
		gql := `{"query":"query { __schema { types { name } } }"}`
		req := httptest.NewRequest(http.MethodPost, "/graphql", strings.NewReader(gql))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("expected 403, got %d", rec.Code)
		}
	})

	t.Run("rejects mass-assignment unknown fields", func(t *testing.T) {
		body := `{"display_name":"Mo","is_admin":true}`
		req := httptest.NewRequest(http.MethodPost, "/api/profile", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("expected 400 on unknown field, got %d", rec.Code)
		}
	})

	t.Run("allows valid strict JSON request and sets security headers", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/api/profile", strings.NewReader(`{"display_name":"Mohamed"}`))
		req.Header.Set("Content-Type", "application/json; charset=utf-8")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", rec.Code)
		}
		if rec.Header().Get("X-Content-Type-Options") != "nosniff" {
			t.Fatalf("missing X-Content-Type-Options: nosniff")
		}
	})
}
