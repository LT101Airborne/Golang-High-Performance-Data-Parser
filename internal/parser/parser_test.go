package parser_test

import (
	"testing"

	"github.com/yourusername/go-data-parser/internal/parser"
)

func TestNew_InvalidFormat(t *testing.T) {
	_, err := parser.New("xml")
	if err == nil {
		t.Fatal("expected error for unsupported format, got nil")
	}
}

func TestCSVParser_ParseHeaders(t *testing.T) {
	p, _ := parser.New("csv")
	headers, err := p.ParseHeaders("id,name,email")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := []string{"id", "name", "email"}
	for i, h := range want {
		if headers[i] != h {
			t.Errorf("header[%d]: got %q, want %q", i, headers[i], h)
		}
	}
}

func TestCSVParser_ParseLine(t *testing.T) {
	p, _ := parser.New("csv")
	headers := []string{"id", "name", "email"}
	rec, err := p.ParseLine(1, "42,Alice,alice@example.com", headers)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if rec.Fields["name"] != "Alice" {
		t.Errorf("expected name=Alice, got %q", rec.Fields["name"])
	}
	if rec.Fields["email"] != "alice@example.com" {
		t.Errorf("expected email=alice@example.com, got %q", rec.Fields["email"])
	}
}

func TestTSVParser_ParseLine(t *testing.T) {
	p, _ := parser.New("tsv")
	headers := []string{"host", "status", "bytes"}
	rec, err := p.ParseLine(1, "10.0.0.1\t200\t1024", headers)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if rec.Fields["host"] != "10.0.0.1" {
		t.Errorf("expected host=10.0.0.1, got %q", rec.Fields["host"])
	}
}

func TestJSONLParser_ParseLine(t *testing.T) {
	p, _ := parser.New("jsonl")
	rec, err := p.ParseLine(1, `{"id":"1","event":"login","user":"bob"}`, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if rec.Fields["event"] != "login" {
		t.Errorf("expected event=login, got %q", rec.Fields["event"])
	}
}

func TestJSONLParser_EmptyLine(t *testing.T) {
	p, _ := parser.New("jsonl")
	rec, err := p.ParseLine(5, "   ", nil)
	if err != nil {
		t.Fatalf("unexpected error on blank line: %v", err)
	}
	if rec != nil {
		t.Error("expected nil record for blank line")
	}
}

func BenchmarkCSVParseLine(b *testing.B) {
	p, _ := parser.New("csv")
	headers := []string{"id", "timestamp", "src_ip", "dst_ip", "bytes", "proto"}
	line := "1,2023-11-01T12:00:00Z,192.168.1.1,10.0.0.2,4096,TCP"
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = p.ParseLine(i, line, headers)
	}
}
