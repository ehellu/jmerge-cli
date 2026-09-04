package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMergeFilesKeepsNewest(t *testing.T) {
	dir := t.TempDir()
	a := writeShard(t, dir, "a.jsonl", `{"id":"a","updated_at":"2024-01-01","v":1}
{"id":"b","updated_at":"2024-01-02","v":2}
`)
	b := writeShard(t, dir, "b.jsonl", `{"id":"a","updated_at":"2024-02-01","v":3}
{"id":"c","updated_at":"2024-01-03","v":4}
`)
	var out bytes.Buffer
	if err := mergeFiles([]string{a, b}, "id", "updated_at", &out); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 3 {
		t.Fatalf("got %d lines, want 3: %q", len(lines), out.String())
	}
	got := make(map[string]float64)
	order := make([]string, 0, len(lines))
	for _, line := range lines {
		var row struct {
			ID string  `json:"id"`
			V  float64 `json:"v"`
		}
		if err := json.Unmarshal([]byte(line), &row); err != nil {
			t.Fatal(err)
		}
		got[row.ID] = row.V
		order = append(order, row.ID)
	}
	if strings.Join(order, ",") != "a,b,c" {
		t.Fatalf("order = %v, want a,b,c", order)
	}
	if got["a"] != 3 {
		t.Fatalf("a = %v, want newest value 3", got["a"])
	}
}

func TestMergeFilesSkipsBlankLines(t *testing.T) {
	dir := t.TempDir()
	path := writeShard(t, dir, "blank.jsonl", `
{"id":"a","updated_at":"2024-01-01"}

`)
	var out bytes.Buffer
	if err := mergeFiles([]string{path}, "id", "updated_at", &out); err != nil {
		t.Fatal(err)
	}
	if strings.Count(out.String(), "\n") != 1 {
		t.Fatalf("output = %q, want one record", out.String())
	}
}

func TestMergeFilesRejectsBadJSON(t *testing.T) {
	dir := t.TempDir()
	path := writeShard(t, dir, "bad.jsonl", "{not json}\n")
	var out bytes.Buffer
	err := mergeFiles([]string{path}, "id", "updated_at", &out)
	if err == nil || !strings.Contains(err.Error(), "invalid json") {
		t.Fatalf("err = %v, want invalid json", err)
	}
}

func TestParseArgsAllowsFlagsAfterPaths(t *testing.T) {
	opts, err := parseArgs([]string{"parts/a.jsonl", "--key", "id", "--newest", "seen_at"})
	if err != nil {
		t.Fatal(err)
	}
	if opts.key != "id" || opts.newest != "seen_at" {
		t.Fatalf("opts = %+v", opts)
	}
	if len(opts.paths) != 1 || opts.paths[0] != "parts/a.jsonl" {
		t.Fatalf("paths = %v", opts.paths)
	}
}

func writeShard(t *testing.T, dir, name, body string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}
