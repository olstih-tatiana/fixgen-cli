package main

import "testing"

func TestSplitArgsRequiresPath(t *testing.T) {
	if _, _, err := splitArgs([]string{"--count", "5"}); err == nil {
		t.Fatal("expected error when schema path is missing")
	}
}

func TestSplitArgsKeepsFlags(t *testing.T) {
	path, rest, err := splitArgs([]string{"schema.json", "--count", "20", "--seed", "9"})
	if err != nil {
		t.Fatalf("split args: %v", err)
	}
	if path != "schema.json" {
		t.Fatalf("unexpected path %q", path)
	}
	if len(rest) != 4 {
		t.Fatalf("want 4 remaining args, got %d", len(rest))
	}
}
