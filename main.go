// Package traefik_plugin_request_id_uuidv7 a Traefik plugin to add request ID to incoming HTTP requests.
package traefik_plugin_request_id_uuidv7

import (
	"context"
	"net/http"
	"strings"

	"github.com/google/uuid"
)

const (
	defaultHeader  = "X-Request-ID"
	defaultEnabled = true
)

// Config the plugin configuration.
type Config struct {
	HeaderName string `json:"headerName,omitempty"`
	Enabled    bool   `json:"enabled,omitempty"`
	// PreserveHeaderCase sends HeaderName exactly as configured (e.g. "x-request-id")
	// instead of the canonical form Go would otherwise produce ("X-Request-Id").
	PreserveHeaderCase bool `json:"preserveHeaderCase,omitempty"`
}

// CreateConfig creates the default plugin configuration.
func CreateConfig() *Config {
	return &Config{
		HeaderName: defaultHeader,
		Enabled:    defaultEnabled,
	}
}

// New created a new Request ID plugin.
func New(_ context.Context, next http.Handler, config *Config, _ string) (http.Handler, error) {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if config.Enabled {
			value := uuid.Must(uuid.NewV7()).String()
			if config.PreserveHeaderCase {
				setHeaderExact(request.Header, config.HeaderName, value)
				setHeaderExact(writer.Header(), config.HeaderName, value)
			} else {
				request.Header.Set(config.HeaderName, value)
				writer.Header().Set(config.HeaderName, value)
			}
		}
		next.ServeHTTP(writer, request)
	}), nil
}

// setHeaderExact sets the header using the key exactly as configured.
// http.Header.Set canonicalizes keys (e.g. "x-request-id" becomes "X-Request-Id"),
// so the map is written directly. Any existing case variants of the key are
// removed first to avoid sending the header twice.
func setHeaderExact(header http.Header, key, value string) {
	for existing := range header {
		if strings.EqualFold(existing, key) {
			delete(header, existing)
		}
	}
	header[key] = []string{value}
}
