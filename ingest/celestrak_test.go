package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

// CelesTrak serves gp.php gzip-encoded. The fetch client must hand decoded
// bytes back to decodeOMM, not the raw gzip stream (which starts \x1f\x8b and
// fails the "not a JSON array" guard).
func TestGet_DecompressesGzipResponse(t *testing.T) {
	const payload = `[{"OBJECT_NAME":"ISS (ZARYA)","NORAD_CAT_ID":25544}]`

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var buf bytes.Buffer
		zw := gzip.NewWriter(&buf)
		if _, err := zw.Write([]byte(payload)); err != nil {
			t.Errorf("gzip write: %v", err)
			return
		}
		if err := zw.Close(); err != nil {
			t.Errorf("gzip close: %v", err)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Content-Encoding", "gzip")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(buf.Bytes())
	}))
	defer srv.Close()

	body, err := newFetchClient().get(context.Background(), srv.URL)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if string(body) != payload {
		t.Fatalf("body = %q, want %q", firstN(body, 80), payload)
	}
	if _, err := decodeOMM(body); err != nil {
		t.Fatalf("decodeOMM on fetched body: %v", err)
	}
}

// An uncompressed response must still come back byte-for-byte.
func TestGet_PassesThroughIdentityResponse(t *testing.T) {
	const payload = `[{"OBJECT_NAME":"ISS (ZARYA)","NORAD_CAT_ID":25544}]`

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(payload))
	}))
	defer srv.Close()

	body, err := newFetchClient().get(context.Background(), srv.URL)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if string(body) != payload {
		t.Fatalf("body = %q, want %q", firstN(body, 80), payload)
	}
}
