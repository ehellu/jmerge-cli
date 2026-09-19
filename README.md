# jmerge-cli

Small Go CLI for merging JSONL shards. It reads every record, groups by a key field, and writes the record whose timestamp field is newest. I wrote it for environment audit exports that arrive as several `.jsonl` files per host.

## What it does

- Reads files line by line with `bufio.Scanner`; blank lines are skipped.
- Requires the key field to be a non-empty string.
- Requires the timestamp field to be a string that sorts correctly, such as ISO-8601.
- Compares timestamps lexicographically and keeps the greater value.
- On equal timestamps, keeps the first record seen.
- Sorts output by key so repeated runs are stable.
- Accepts flags before or after file paths.
- Fails with a file and line number when a record is malformed.

## Usage

```sh
go run . --key id parts/*.jsonl > merged.jsonl
```

Write to a file instead:

```sh
go run . parts/*.jsonl --key id --newest seen_at --out merged.jsonl
```

Example input:

```json
{"id":"host-1","updated_at":"2024-01-01","state":"old"}
{"id":"host-1","updated_at":"2024-02-01","state":"new"}
```

The second record wins because `2024-02-01` is greater than `2024-01-01`.

## Tests

```sh
go test ./...
```

## Caveats

- Timestamp comparison is plain string comparison, so mixed formats are not normalized.
- The scanner buffer is capped at 2 MiB per line.
- The tool holds the merged set in memory before writing.
