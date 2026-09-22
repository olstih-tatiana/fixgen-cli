package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"os"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "fixgen:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	path, rest, err := splitArgs(args)
	if err != nil {
		return err
	}
	fs := flag.NewFlagSet("fixgen", flag.ContinueOnError)
	count := fs.Int("count", 10, "number of records to generate")
	seed := fs.Int64("seed", 1, "seed for the deterministic generator")
	pretty := fs.Bool("pretty", true, "indent the JSON output")
	if err := fs.Parse(rest); err != nil {
		return err
	}
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()
	schema, err := LoadSchema(file)
	if err != nil {
		return err
	}
	records, err := NewGenerator(schema, *seed).Generate(*count)
	if err != nil {
		return err
	}
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()
	encoder := json.NewEncoder(out)
	if *pretty {
		encoder.SetIndent("", "  ")
	}
	return encoder.Encode(records)
}

// splitArgs pulls the schema path out of the argument list.
func splitArgs(args []string) (string, []string, error) {
	rest := make([]string, 0, len(args))
	path := ""
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--count" || arg == "--seed" {
			rest = append(rest, arg)
			if i+1 < len(args) {
				i++
				rest = append(rest, args[i])
			}
			continue
		}
		if len(arg) > 0 && arg[0] == '-' {
			rest = append(rest, arg)
			continue
		}
		if path == "" {
			path = arg
			continue
		}
		return "", nil, fmt.Errorf("unexpected argument %q", arg)
	}
	if path == "" {
		return "", nil, fmt.Errorf("usage: fixgen schema.json --count 20 --seed 9")
	}
	return path, rest, nil
}
