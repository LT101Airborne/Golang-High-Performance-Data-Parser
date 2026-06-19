// Package models defines the core data structures used throughout the parser pipeline.
package models

import "time"

// Record represents a single parsed data entry from an input file.
type Record struct {
	ID        int               `json:"id"`
	Fields    map[string]string `json:"fields"`
	RawLine   string            `json:"-"`
	ParsedAt  time.Time         `json:"parsed_at"`
	LineNum   int               `json:"line_num"`
	Valid     bool              `json:"valid"`
	ErrorMsg  string            `json:"error,omitempty"`
}

// Batch is a slice of records processed together as a unit.
type Batch []*Record

// Stats holds pipeline execution metrics.
type Stats struct {
	RecordsProcessed int64
	RecordsFailed    int64
	BatchesRun       int64
}

// NewRecord constructs a Record with defaults populated.
func NewRecord(lineNum int, raw string) *Record {
	return &Record{
		LineNum:  lineNum,
		RawLine:  raw,
		ParsedAt: time.Now(),
		Fields:   make(map[string]string),
		Valid:    true,
	}
}
