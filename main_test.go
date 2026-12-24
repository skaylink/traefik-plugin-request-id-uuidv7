package traefik_plugin_request_id_uuidv7

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAddRequestIdInHeaderIfNoneExist(t *testing.T) {
	cfg := CreateConfig()

	ctx := context.Background()
	next := http.HandlerFunc(func(_ http.ResponseWriter, _ *http.Request) {})

	handler, err := New(ctx, next, cfg, "request-id-plugin")
	if err != nil {
		t.Fatal(err)
	}

	recorder := httptest.NewRecorder()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://localhost", nil)
	if err != nil {
		t.Fatal(err)
	}

	handler.ServeHTTP(recorder, req)

	cid := req.Header.Get("X-Request-ID")
	if cid == "" {
		t.Errorf("Request ID has not been generated")
	}
}

func TestOmitRequestIdInHeaderIfNoneExist(t *testing.T) {
	cfg := CreateConfig()
	cfg.Enabled = false

	ctx := context.Background()
	next := http.HandlerFunc(func(_ http.ResponseWriter, _ *http.Request) {})

	handler, err := New(ctx, next, cfg, "request-id-plugin")
	if err != nil {
		t.Fatal(err)
	}

	recorder := httptest.NewRecorder()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://localhost", nil)
	if err != nil {
		t.Fatal(err)
	}

	handler.ServeHTTP(recorder, req)

	cid := req.Header.Get("X-Request-ID")
	if cid != "" {
		t.Errorf("Request ID has been generated")
	}
}

func TestReplaceRequestIdInHeaderIfOneExist(t *testing.T) {
	cfg := CreateConfig()

	ctx := context.Background()
	next := http.HandlerFunc(func(_ http.ResponseWriter, _ *http.Request) {})

	handler, err := New(ctx, next, cfg, "request-id-plugin")
	if err != nil {
		t.Fatal(err)
	}

	recorder := httptest.NewRecorder()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://localhost", nil)
	if err != nil {
		t.Fatal(err)
	}
	existingCid := "some-existing-request-id"
	req.Header.Set("X-Request-ID", existingCid)

	handler.ServeHTTP(recorder, req)

	cid := req.Header.Get("X-Request-ID")
	if cid == existingCid {
		t.Errorf("Existing Request ID has not been replaced")
	}
}

func TestUseHeaderNameVerbatim(t *testing.T) {
	cfg := CreateConfig()
	cfg.HeaderName = "x-request-id"
	cfg.PreserveHeaderCase = true

	ctx := context.Background()
	next := http.HandlerFunc(func(_ http.ResponseWriter, _ *http.Request) {})

	handler, err := New(ctx, next, cfg, "request-id-plugin")
	if err != nil {
		t.Fatal(err)
	}

	recorder := httptest.NewRecorder()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://localhost", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("X-Request-ID", "some-existing-request-id")

	handler.ServeHTTP(recorder, req)

	for name, header := range map[string]http.Header{"request": req.Header, "response": recorder.Header()} {
		if len(header) != 1 {
			t.Errorf("%s: expected exactly one header, got %v", name, header)
		}
		values, ok := header["x-request-id"] //nolint:staticcheck // the non-canonical key is what is under test
		if !ok || len(values) != 1 || values[0] == "" || values[0] == "some-existing-request-id" {
			t.Errorf("%s: lowercase x-request-id not set correctly, got %v", name, header)
		}
	}
}
