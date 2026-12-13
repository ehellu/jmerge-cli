package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestMergeFilesKeepsFirstOnTie(t *testing.T) {
	dir := t.TempDir()
	a := writeShard(t, dir, "a.jsonl", `{"id":"x","updated_at":"2024-01-01","source":"first"}
`)
	b := writeShard(t, dir, "b.jsonl", `{"id":"x","updated_at":"2024-01-01","source":"second"}
`)
	var out bytes.Buffer
	if err := mergeFiles([]string{a, b}, "id", "updated_at", &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), `"source":"first"`) {
		t.Fatalf("tie kept %q, want first record", out.String())
	}
}
