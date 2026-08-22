package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
)

type shardRecord struct {
	newest string
	raw    string
}

func mergeFiles(paths []string, keyField, newestField string, out io.Writer) error {
	records := make(map[string]shardRecord)
	for _, path := range paths {
		if err := readShard(path, keyField, newestField, records); err != nil {
			return err
		}
	}

	keys := make([]string, 0, len(records))
	for key := range records {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	w := bufio.NewWriter(out)
	for _, key := range keys {
		if _, err := w.WriteString(records[key].raw); err != nil {
			return err
		}
		if err := w.WriteByte('\n'); err != nil {
			return err
		}
	}
	return w.Flush()
}

func readShard(path, keyField, newestField string, records map[string]shardRecord) error {
	f, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("open %s: %w", path, err)
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 64*1024), 2*1024*1024)
	lineNo := 0
	for scanner.Scan() {
		lineNo++
		raw := strings.TrimSpace(scanner.Text())
		if raw == "" {
			continue
		}
		var fields map[string]json.RawMessage
		if err := json.Unmarshal([]byte(raw), &fields); err != nil {
			return fmt.Errorf("%s:%d: invalid json: %w", path, lineNo, err)
		}
		key, err := stringField(fields, keyField)
		if err != nil {
			return fmt.Errorf("%s:%d: %w", path, lineNo, err)
		}
		if key == "" {
			return fmt.Errorf("%s:%d: key %q is empty", path, lineNo, keyField)
		}
		newest, err := stringField(fields, newestField)
		if err != nil {
			return fmt.Errorf("%s:%d: %w", path, lineNo, err)
		}
		prev, ok := records[key]
		if !ok || newest > prev.newest {
			records[key] = shardRecord{newest: newest, raw: raw}
		}
	}
	if err := scanner.Err(); err != nil {
		return fmt.Errorf("read %s: %w", path, err)
	}
	return nil
}

func stringField(fields map[string]json.RawMessage, name string) (string, error) {
	raw, ok := fields[name]
	if !ok {
		return "", fmt.Errorf("missing field %q", name)
	}
	var value string
	if err := json.Unmarshal(raw, &value); err != nil {
		return "", fmt.Errorf("field %q must be a string", name)
	}
	return value, nil
}
