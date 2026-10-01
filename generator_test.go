package main

import (
	"strings"
	"testing"
)

const sampleSchema = `{
  "name": "webhook",
  "fields": [
    {"name": "event_id", "type": "uuid"},
    {"name": "event_type", "type": "enum", "values": ["created", "updated"]},
    {"name": "attempt", "type": "int", "min": 1, "max": 3},
    {"name": "delivered", "type": "bool"}
  ]
}`

func loadSample(t *testing.T) *Schema {
	t.Helper()
	s, err := LoadSchema(strings.NewReader(sampleSchema))
	if err != nil {
		t.Fatalf("load schema: %v", err)
	}
	return s
}

func TestGenerateIsDeterministic(t *testing.T) {
	s := loadSample(t)
	first, err := NewGenerator(s, 9).Generate(3)
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	second, err := NewGenerator(s, 9).Generate(3)
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	for i := range first {
		for _, key := range SortedKeys(first[i]) {
			if first[i][key] != second[i][key] {
				t.Fatalf("record %d field %s differs", i, key)
			}
		}
	}
}

func TestGenerateRespectsCount(t *testing.T) {
	s := loadSample(t)
	records, err := NewGenerator(s, 1).Generate(20)
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	if len(records) != 20 {
		t.Fatalf("want 20 records, got %d", len(records))
	}
}

func TestGenerateBounds(t *testing.T) {
	s := loadSample(t)
	if _, err := NewGenerator(s, 1).Generate(0); err == nil {
		t.Fatal("expected error for zero count")
	}
	if _, err := NewGenerator(s, 1).Generate(1001); err == nil {
		t.Fatal("expected error for oversized count")
	}
}

func TestIntStaysWithinRange(t *testing.T) {
	s := loadSample(t)
	records, err := NewGenerator(s, 42).Generate(50)
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	for _, record := range records {
		attempt := record["attempt"].(int)
		if attempt < 1 || attempt > 3 {
			t.Fatalf("attempt out of range: %d", attempt)
		}
	}
}

func TestLoadSchemaRejectsUnknownType(t *testing.T) {
	bad := `{"name": "x", "fields": [{"name": "a", "type": "float"}]}`
	if _, err := LoadSchema(strings.NewReader(bad)); err == nil {
		t.Fatal("expected error for unknown type")
	}
}

func TestLoadSchemaSkipsComments(t *testing.T) {
	doc := "// header\n" + sampleSchema
	s, err := LoadSchema(strings.NewReader(doc))
	if err != nil {
		t.Fatalf("load schema: %v", err)
	}
	if s.Name != "webhook" {
		t.Fatalf("unexpected schema name %q", s.Name)
	}
}
