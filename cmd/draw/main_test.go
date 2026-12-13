package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const sun = "bbbbobyyybobbbb\nbbbobyyyyybobbb\nbbbbobyyybobbbb\n"

func do(t *testing.T, h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(method, path, strings.NewReader(body)))
	return rec
}

func TestSaveLoadList(t *testing.T) {
	dir := t.TempDir()
	h := newHandler(dir)

	if rec := do(t, h, http.MethodPut, "/api/drawings/big-sun", sun); rec.Code != http.StatusNoContent {
		t.Fatalf("save: %d %s", rec.Code, rec.Body)
	}
	data, err := os.ReadFile(filepath.Join(dir, "big-sun.txt"))
	if err != nil || string(data) != sun {
		t.Fatalf("file = %q, %v; want the three lines", data, err)
	}

	rec := do(t, h, http.MethodGet, "/api/drawings/big-sun", "")
	if rec.Code != http.StatusOK || rec.Body.String() != sun {
		t.Errorf("load: %d %q", rec.Code, rec.Body)
	}

	do(t, h, http.MethodPut, "/api/drawings/another_one", sun)
	rec = do(t, h, http.MethodGet, "/api/drawings", "")
	var names []string
	if err := json.Unmarshal(rec.Body.Bytes(), &names); err != nil || strings.Join(names, ",") != "another_one,big-sun" {
		t.Errorf("list = %q, %v; want sorted names", rec.Body, err)
	}
}

func TestSaveAcceptsWindowsLineEndingsAndNoTrailingNewline(t *testing.T) {
	dir := t.TempDir()
	h := newHandler(dir)
	body := strings.ReplaceAll(strings.TrimSuffix(sun, "\n"), "\n", "\r\n")
	if rec := do(t, h, http.MethodPut, "/api/drawings/sun", body); rec.Code != http.StatusNoContent {
		t.Fatalf("save: %d %s", rec.Code, rec.Body)
	}
	if data, _ := os.ReadFile(filepath.Join(dir, "sun.txt")); string(data) != sun {
		t.Errorf("file = %q, want normalized lines", data)
	}
}

func TestListEmptyDir(t *testing.T) {
	h := newHandler(filepath.Join(t.TempDir(), "not-yet"))
	rec := do(t, h, http.MethodGet, "/api/drawings", "")
	if rec.Code != http.StatusOK || strings.TrimSpace(rec.Body.String()) != "[]" {
		t.Errorf("list = %d %q, want []", rec.Code, rec.Body)
	}
}

func TestRejects(t *testing.T) {
	h := newHandler(t.TempDir())
	tests := []struct {
		name, method, path, body string
		want                     int
	}{
		{"path traversal", http.MethodPut, "/api/drawings/..%2Fevil", sun, http.StatusBadRequest},
		{"uppercase name", http.MethodPut, "/api/drawings/Sun", sun, http.StatusBadRequest},
		{"two rows", http.MethodPut, "/api/drawings/x", "bbbbbbbbbbbbbbb\nbbbbbbbbbbbbbbb\n", http.StatusBadRequest},
		{"short row", http.MethodPut, "/api/drawings/x", "bbbb\nbbbbbbbbbbbbbbb\nbbbbbbbbbbbbbbb\n", http.StatusBadRequest},
		{"black tile", http.MethodPut, "/api/drawings/x", "kbbbbbbbbbbbbbb\nbbbbbbbbbbbbbbb\nbbbbbbbbbbbbbbb\n", http.StatusBadRequest},
		{"letters", http.MethodPut, "/api/drawings/x", "HIbbbbbbbbbbbbb\nbbbbbbbbbbbbbbb\nbbbbbbbbbbbbbbb\n", http.StatusBadRequest},
		{"missing drawing", http.MethodGet, "/api/drawings/nope", "", http.StatusNotFound},
	}
	for _, tt := range tests {
		if rec := do(t, h, tt.method, tt.path, tt.body); rec.Code != tt.want {
			t.Errorf("%s: got %d, want %d (%s)", tt.name, rec.Code, tt.want, strings.TrimSpace(rec.Body.String()))
		}
	}
}

func TestServesThePage(t *testing.T) {
	rec := do(t, newHandler(t.TempDir()), http.MethodGet, "/", "")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "<!DOCTYPE html>") {
		t.Errorf("index: %d", rec.Code)
	}
}
