// Package parser provides pluggable format parsers for structured data files.
package parser

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/yourusername/go-data-parser/internal/models"
)

// Parser is the interface all format parsers must implement.
type Parser interface {
	// ParseLine converts a raw input line into a Record.
	// The headers slice provides column names for positional formats (CSV/TSV).
	ParseLine(lineNum int, raw string, headers []string) (*models.Record, error)

	// ParseHeaders extracts column headers from the first line of a file.
	// Returns nil for formats that are self-describing (e.g. JSON Lines).
	ParseHeaders(firstLine string) ([]string, error)
}

// New returns a Parser for the given format name.
func New(format string) (Parser, error) {
	switch strings.ToLower(format) {
	case "csv":
		return &CSVParser{comma: ','}, nil
	case "tsv":
		return &CSVParser{comma: '\t'}, nil
	case "jsonl", "ndjson":
		return &JSONLParser{}, nil
	default:
		return nil, fmt.Errorf("unsupported format %q; valid options: csv, tsv, jsonl", format)
	}
}

// ── CSV / TSV ─────────────────────────────────────────────────────────────────

// CSVParser handles comma- and tab-separated value files.
type CSVParser struct {
	comma rune
}

func (p *CSVParser) ParseHeaders(firstLine string) ([]string, error) {
	r := csv.NewReader(strings.NewReader(firstLine))
	r.Comma = p.comma
	return r.Read()
}

func (p *CSVParser) ParseLine(lineNum int, raw string, headers []string) (*models.Record, error) {
	r := csv.NewReader(strings.NewReader(raw))
	r.Comma = p.comma
	r.FieldsPerRecord = len(headers)

	fields, err := r.Read()
	if err != nil {
		return nil, fmt.Errorf("line %d: csv parse error: %w", lineNum, err)
	}

	rec := models.NewRecord(lineNum, raw)
	for i, h := range headers {
		if i < len(fields) {
			rec.Fields[h] = fields[i]
		}
	}
	return rec, nil
}

// ── JSON Lines ────────────────────────────────────────────────────────────────

// JSONLParser handles newline-delimited JSON (one JSON object per line).
type JSONLParser struct{}

func (p *JSONLParser) ParseHeaders(_ string) ([]string, error) {
	// JSONL is self-describing; headers are extracted per-record.
	return nil, nil
}

func (p *JSONLParser) ParseLine(lineNum int, raw string, _ []string) (*models.Record, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}

	var obj map[string]interface{}
	if err := json.Unmarshal([]byte(raw), &obj); err != nil {
		return nil, fmt.Errorf("line %d: json parse error: %w", lineNum, err)
	}

	rec := models.NewRecord(lineNum, raw)
	for k, v := range obj {
		rec.Fields[k] = fmt.Sprintf("%v", v)
	}
	return rec, nil
}
