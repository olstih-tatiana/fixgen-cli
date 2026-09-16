package main

import (
	"fmt"
	"math/rand"
	"sort"
	"time"
)

var words = []string{
	"alpha", "bravo", "cobalt", "delta", "ember", "flint",
	"garnet", "harbor", "indigo", "juniper", "kestrel", "lumen",
}

// Generator produces deterministic fixture values for a schema.
type Generator struct {
	schema *Schema
	rng    *rand.Rand
}

// NewGenerator seeds a generator. The same seed always yields the same output.
func NewGenerator(s *Schema, seed int64) *Generator {
	return &Generator{schema: s, rng: rand.New(rand.NewSource(seed))}
}

// Generate builds count records in schema field order.
func (g *Generator) Generate(count int) ([]map[string]any, error) {
	if count < 1 || count > 1000 {
		return nil, fmt.Errorf("count must be between 1 and 1000, got %d", count)
	}
	records := make([]map[string]any, 0, count)
	for i := 0; i < count; i++ {
		record := make(map[string]any, len(g.schema.Fields))
		for _, f := range g.schema.Fields {
			record[f.Name] = g.value(f)
		}
		records = append(records, record)
	}
	return records, nil
}

func (g *Generator) value(f Field) any {
	switch f.Type {
	case "string":
		return g.text()
	case "int":
		low, high := 0, 1000
		if f.Min != nil {
			low = *f.Min
		}
		if f.Max != nil {
			high = *f.Max
		}
		if high < low {
			high = low
		}
		return low + g.rng.Intn(high-low+1)
	case "bool":
		return g.rng.Intn(2) == 1
	case "timestamp":
		base := time.Date(2024, time.January, 1, 0, 0, 0, 0, time.UTC)
		offset := time.Duration(g.rng.Intn(60*24*90)) * time.Minute
		return base.Add(offset).Format(time.RFC3339)
	case "enum":
		return f.Values[g.rng.Intn(len(f.Values))]
	case "uuid":
		return g.uuid()
	default:
		return nil
	}
}

func (g *Generator) text() string {
	first := words[g.rng.Intn(len(words))]
	second := words[g.rng.Intn(len(words))]
	return fmt.Sprintf("%s-%s-%02d", first, second, g.rng.Intn(100))
}

func (g *Generator) uuid() string {
	var b [16]byte
	for i := range b {
		b[i] = byte(g.rng.Intn(256))
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

// SortedKeys returns record keys in stable order for printing.
func SortedKeys(record map[string]any) []string {
	keys := make([]string, 0, len(record))
	for k := range record {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
