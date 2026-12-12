package apisec

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"strings"
)

// GuardConfig configures HTTP API defensive controls.
type GuardConfig struct {
	MaxBodyBytes              int64
	RequireJSONContentType    bool
	AllowGraphQLIntrospection bool
}

// DefaultGuardConfig returns strict defaults suitable for JSON REST/GraphQL APIs.
func DefaultGuardConfig() GuardConfig {
	return GuardConfig{
		MaxBodyBytes:              1 << 20, // 1 MiB
		RequireJSONContentType:    true,
		AllowGraphQLIntrospection: false,
	}
}

// NewAPIGuard wraps next with defensive headers, Content-Type enforcement, body-size limits,
// and optional GraphQL introspection blocking.
func NewAPIGuard(cfg GuardConfig, next http.Handler) http.Handler {
	maxBytes := cfg.MaxBodyBytes
	if maxBytes <= 0 {
		maxBytes = 1 << 20
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Cache-Control", "no-store")

		isMutating := r.Method == http.MethodPost || r.Method == http.MethodPut || r.Method == http.MethodPatch
		if cfg.RequireJSONContentType && isMutating {
			mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
			if err != nil || (mediaType != "application/json" && !strings.HasSuffix(mediaType, "+json")) {
				http.Error(w, `{"error":"Content-Type must be application/json"}`, http.StatusUnsupportedMediaType)
				return
			}
		}

		if r.Body != nil {
			r.Body = http.MaxBytesReader(w, r.Body, maxBytes)
			if isMutating && !cfg.AllowGraphQLIntrospection {
				raw, err := io.ReadAll(r.Body)
				if err != nil {
					var maxErr *http.MaxBytesError
					if errors.As(err, &maxErr) {
						http.Error(w, `{"error":"request body too large"}`, http.StatusRequestEntityTooLarge)
						return
					}
					http.Error(w, `{"error":"failed to read request body"}`, http.StatusBadRequest)
					return
				}
				lower := strings.ToLower(string(raw))
				if strings.Contains(lower, "__schema") || strings.Contains(lower, "__type") {
					http.Error(w, `{"error":"GraphQL introspection is disabled"}`, http.StatusForbidden)
					return
				}
				r.Body = io.NopCloser(bytes.NewReader(raw))
			}
		}

		next.ServeHTTP(w, r)
	})
}

// DecodeStrictJSON decodes a single JSON object while rejecting unknown properties
// (mass-assignment mitigation) and trailing tokens.
func DecodeStrictJSON(r *http.Request, dst any) error {
	if r.Body == nil {
		return errors.New("empty request body")
	}
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return err
	}
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return errors.New("request body must contain a single JSON object")
	}
	return nil
}
