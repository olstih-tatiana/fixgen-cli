package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"regexp"
	"strings"
)

var namePattern = regexp.MustCompile(`^[a-z][a-z0-9_]{1,31}$`)

// Field describes one property in a fixture schema.
type Field struct {
	Name   string   `json:"name"`
	Type   string   `json:"type"`
	Values []string `json:"values,omitempty"`
	Min    *int     `json:"min,omitempty"`
	Max    *int     `json:"max,omitempty"`
}

// Schema is the top level document read from disk.
type Schema struct {
	Name   string  `json:"name"`
	Fields []Field `json:"fields"`
}

var allowedTypes = map[string]bool{
	"string":    true,
	"int":       true,
	"bool":      true,
	"timestamp": true,
	"enum":      true,
	"uuid":      true,
}

// LoadSchema reads JSON from r, skipping blank lines and // comments.
func LoadSchema(r io.Reader) (*Schema, error) {
	var raw strings.Builder
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "//") {
			continue
		}
		raw.WriteString(line)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read schema: %w", err)
	}
	if raw.Len() == 0 {
		return nil, fmt.Errorf("schema is empty")
	}
	var s Schema
	dec := json.NewDecoder(strings.NewReader(raw.String()))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&s); err != nil {
		return nil, fmt.Errorf("parse schema: %w", err)
	}
	if err := s.validate(); err != nil {
		return nil, err
	}
	return &s, nil
}

func (s *Schema) validate() error {
	if s.Name == "" {
		return fmt.Errorf("schema name is required")
	}
	if len(s.Fields) == 0 || len(s.Fields) > 32 {
		return fmt.Errorf("schema needs 1..32 fields, got %d", len(s.Fields))
	}
	seen := make(map[string]bool, len(s.Fields))
	for i, f := range s.Fields {
		if !namePattern.MatchString(f.Name) {
			return fmt.Errorf("field %d: invalid name %q", i, f.Name)
		}
		if seen[f.Name] {
			return fmt.Errorf("field %q is duplicated", f.Name)
		}
		seen[f.Name] = true
		if !allowedTypes[f.Type] {
			return fmt.Errorf("field %q: unsupported type %q", f.Name, f.Type)
		}
		if f.Type == "enum" && len(f.Values) == 0 {
			return fmt.Errorf("field %q: enum needs values", f.Name)
		}
		if f.Min != nil && f.Max != nil && *f.Min > *f.Max {
			return fmt.Errorf("field %q: min is greater than max", f.Name)
		}
	}
	return nil
}
