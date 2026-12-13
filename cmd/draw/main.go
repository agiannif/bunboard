// Command draw is a small local web app for prototyping board pictures.
//
// It serves a 3x15 drawing grid in the browser and saves each drawing as a
// text file of three 15-letter lines, in the same legend as
// internal/art/pictures.go: r o y g b v w for colors and '.' for an empty
// tile. There is no black: the board shows a black tile as an empty one.
//
// Run it with `make draw`, or:
//
//	go run ./cmd/draw -dir art/drafts -addr localhost:8787
package main

import (
	_ "embed"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

//go:embed index.html
var indexHTML []byte

const (
	rows, cols = 3, 15
	legend     = "roygbvw."
)

var validName = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,63}$`)

func main() {
	dir := flag.String("dir", "art/drafts", "folder to save drawings in")
	addr := flag.String("addr", "localhost:8787", "address to serve on")
	flag.Parse()

	fmt.Printf("Drawing app: http://%s  (saving to %s)\n", *addr, *dir)
	log.Fatal(http.ListenAndServe(*addr, newHandler(*dir)))
}

// newHandler serves the drawing page and a small API for drawings in dir.
func newHandler(dir string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(indexHTML)
	})
	mux.HandleFunc("GET /api/drawings", func(w http.ResponseWriter, r *http.Request) {
		names, err := list(dir)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(names)
	})
	mux.HandleFunc("GET /api/drawings/{name}", func(w http.ResponseWriter, r *http.Request) {
		path, ok := drawingPath(w, dir, r.PathValue("name"))
		if !ok {
			return
		}
		data, err := os.ReadFile(path)
		if errors.Is(err, fs.ErrNotExist) {
			http.Error(w, "no drawing with that name", http.StatusNotFound)
			return
		}
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Write(data)
	})
	mux.HandleFunc("PUT /api/drawings/{name}", func(w http.ResponseWriter, r *http.Request) {
		path, ok := drawingPath(w, dir, r.PathValue("name"))
		if !ok {
			return
		}
		body, err := io.ReadAll(io.LimitReader(r.Body, 1024))
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		lines, err := parseDrawing(string(body))
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if err := os.MkdirAll(dir, 0o755); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")+"\n"), 0o644); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	return mux
}

// drawingPath maps a drawing name to its file, writing a 400 for names that
// could escape dir or that aren't simple lowercase words.
func drawingPath(w http.ResponseWriter, dir, name string) (string, bool) {
	if !validName.MatchString(name) {
		http.Error(w, "names use lowercase letters, digits, - and _", http.StatusBadRequest)
		return "", false
	}
	return filepath.Join(dir, name+".txt"), true
}

// parseDrawing checks a drawing is three 15-tile lines in the legend.
func parseDrawing(text string) ([]string, error) {
	text = strings.TrimRight(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	lines := strings.Split(text, "\n")
	if len(lines) != rows {
		return nil, fmt.Errorf("want %d lines, got %d", rows, len(lines))
	}
	for i, line := range lines {
		if len(line) != cols {
			return nil, fmt.Errorf("line %d has %d tiles, want %d", i+1, len(line), cols)
		}
		if j := strings.IndexFunc(line, func(c rune) bool { return !strings.ContainsRune(legend, c) }); j >= 0 {
			return nil, fmt.Errorf("line %d: %q is not one of %s", i+1, line[j], legend)
		}
	}
	return lines, nil
}

// list returns the saved drawing names, sorted. A missing folder is empty.
func list(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return []string{}, nil
	}
	if err != nil {
		return nil, err
	}
	names := []string{}
	for _, e := range entries {
		if name, ok := strings.CutSuffix(e.Name(), ".txt"); ok && !e.IsDir() && validName.MatchString(name) {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	return names, nil
}
