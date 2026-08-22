package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

const usageText = `usage: jmerge [--key field] [--newest field] [--out file] <file.jsonl>...

Merge JSONL shards by key. When a key appears more than once, the record
with the lexicographically newest timestamp field is kept.

flags:
  --key      key field name (default "id")
  --newest   timestamp field name (default "updated_at")
  --out      output file, or "-" for stdout (default "-")
`

var errHelp = errors.New("help requested")

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "jmerge:", err)
		os.Exit(1)
	}
}

func run(args []string, stdout, stderr io.Writer) error {
	opts, err := parseArgs(args)
	if errors.Is(err, errHelp) {
		fmt.Fprint(stdout, usageText)
		return nil
	}
	if err != nil {
		return err
	}

	out := stdout
	var closeOut io.Closer
	if opts.out != "-" {
		f, err := os.Create(opts.out)
		if err != nil {
			return fmt.Errorf("create output: %w", err)
		}
		out = f
		closeOut = f
	}
	if closeOut != nil {
		defer closeOut.Close()
	}
	return mergeFiles(opts.paths, opts.key, opts.newest, out)
}

type options struct {
	key    string
	newest string
	out    string
	paths  []string
}

func parseArgs(args []string) (options, error) {
	opts := options{key: "id", newest: "updated_at", out: "-"}
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--help" || arg == "-h":
			return opts, errHelp
		case arg == "--key" || arg == "-key":
			if i+1 >= len(args) {
				return opts, fmt.Errorf("%s needs a value", arg)
			}
			i++
			opts.key = args[i]
		case strings.HasPrefix(arg, "--key="):
			opts.key = strings.TrimPrefix(arg, "--key=")
		case arg == "--newest" || arg == "-newest":
			if i+1 >= len(args) {
				return opts, fmt.Errorf("%s needs a value", arg)
			}
			i++
			opts.newest = args[i]
		case strings.HasPrefix(arg, "--newest="):
			opts.newest = strings.TrimPrefix(arg, "--newest=")
		case arg == "--out" || arg == "-out":
			if i+1 >= len(args) {
				return opts, fmt.Errorf("%s needs a value", arg)
			}
			i++
			opts.out = args[i]
		case strings.HasPrefix(arg, "--out="):
			opts.out = strings.TrimPrefix(arg, "--out=")
		case strings.HasPrefix(arg, "-"):
			return opts, fmt.Errorf("unknown flag %q", arg)
		default:
			opts.paths = append(opts.paths, arg)
		}
	}
	if opts.key == "" {
		return opts, errors.New("key field must not be empty")
	}
	if opts.newest == "" {
		return opts, errors.New("newest field must not be empty")
	}
	if len(opts.paths) == 0 {
		return opts, errors.New("at least one input file is required")
	}
	return opts, nil
}
