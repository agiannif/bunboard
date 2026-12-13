package vestaboard

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/agiannif/bunboard/internal/board"
)

func sampleGrid() board.Grid {
	var g board.Grid
	g[0] = board.Left("HELLO")
	g[2][14] = board.Blue
	return g
}

func layoutJSON(t *testing.T, rows [][]int) string {
	t.Helper()
	layout, err := json.Marshal(rows)
	if err != nil {
		t.Fatal(err)
	}
	body, err := json.Marshal(map[string]any{
		"currentMessage": map[string]any{"layout": string(layout), "id": "abc"},
	})
	if err != nil {
		t.Fatal(err)
	}
	return string(body)
}

func newTestClient(t *testing.T, h http.HandlerFunc) *Client {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	c := New("secret-token")
	c.BaseURL = srv.URL + "/"
	return c
}

func TestReadParsesLayoutString(t *testing.T) {
	want := sampleGrid()
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/" {
			t.Errorf("got %s %s", r.Method, r.URL.Path)
		}
		if r.Header.Get("X-Vestaboard-Token") != "secret-token" {
			t.Errorf("token header = %q", r.Header.Get("X-Vestaboard-Token"))
		}
		io.WriteString(w, layoutJSON(t, want.Ints()))
	})
	got, err := c.Read(context.Background())
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	if got != want {
		t.Errorf("Read = %v", got)
	}
}

func TestReadRejectsBadLayout(t *testing.T) {
	big := make([][]int, 6)
	for i := range big {
		big[i] = make([]int, 22)
	}
	tests := map[string]string{
		"missing currentMessage": `{}`,
		"empty layout":           `{"currentMessage":{"layout":""}}`,
		"flagship layout":        layoutJSON(t, big),
		"non-JSON layout":        `{"currentMessage":{"layout":"not json"}}`,
		"non-JSON body":          `<html>`,
	}
	for name, body := range tests {
		t.Run(name, func(t *testing.T) {
			c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				io.WriteString(w, body)
			})
			if _, err := c.Read(context.Background()); err == nil {
				t.Error("expected error")
			}
		})
	}
}

func TestReadHTTPError(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "boom", http.StatusInternalServerError)
	})
	_, err := c.Read(context.Background())
	if err == nil || !strings.Contains(err.Error(), "500") {
		t.Errorf("err = %v", err)
	}
}

func TestWriteSendsCharacters(t *testing.T) {
	g := sampleGrid()
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/" {
			t.Errorf("got %s %s", r.Method, r.URL.Path)
		}
		if r.Header.Get("X-Vestaboard-Token") != "secret-token" || r.Header.Get("Content-Type") != "application/json" {
			t.Errorf("headers = %v", r.Header)
		}
		var body map[string]json.RawMessage
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		if _, ok := body["forced"]; ok {
			t.Error("body must not include forced")
		}
		if _, ok := body["text"]; ok {
			t.Error("body must not include text")
		}
		var rows [][]int
		if err := json.Unmarshal(body["characters"], &rows); err != nil {
			t.Fatal(err)
		}
		if got, _ := board.FromInts(rows); got != g {
			t.Errorf("characters = %v", rows)
		}
		io.WriteString(w, `{"status":"ok","id":"x","created":1}`)
	})
	if err := c.Write(context.Background(), g); err != nil {
		t.Fatalf("Write: %v", err)
	}
}

func TestWriteMuted(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusLocked)
		io.WriteString(w, `{"status":"error","type":"SubscriptionMuted"}`)
	})
	if err := c.Write(context.Background(), sampleGrid()); !errors.Is(err, ErrMuted) {
		t.Errorf("err = %v, want ErrMuted", err)
	}
}

func TestWriteServerError(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
		io.WriteString(w, "nope")
	})
	err := c.Write(context.Background(), sampleGrid())
	if err == nil || !strings.Contains(err.Error(), "503") || !strings.Contains(err.Error(), "nope") {
		t.Errorf("err = %v", err)
	}
	if strings.Contains(err.Error(), "secret-token") {
		t.Error("error leaks token")
	}
}

func TestWriteBlank(t *testing.T) {
	called := false
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		called = true
	})
	if err := c.Write(context.Background(), board.Grid{}); !errors.Is(err, ErrBlank) {
		t.Errorf("err = %v, want ErrBlank", err)
	}
	if called {
		t.Error("blank grid was sent")
	}
}
