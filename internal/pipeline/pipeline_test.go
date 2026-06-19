package pipeline_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/yourusername/go-data-parser/internal/parser"
	"github.com/yourusername/go-data-parser/internal/pipeline"
)

func writeTempFile(t *testing.T, content string) string {
	t.Helper()
	f, err := os.CreateTemp(t.TempDir(), "input-*.csv")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.WriteString(content); err != nil {
		t.Fatal(err)
	}
	f.Close()
	return f.Name()
}

func TestPipeline_CSV_BasicRun(t *testing.T) {
	input := "id,name,value\n1,alpha,100\n2,beta,200\n3,gamma,300\n"
	inPath := writeTempFile(t, input)
	outPath := filepath.Join(t.TempDir(), "out.json")

	p, _ := parser.New("csv")
	cfg := pipeline.Config{
		InputFile:  inPath,
		OutputFile: outPath,
		Format:     "csv",
		Workers:    2,
		BatchSize:  2,
		BufferSize: 4096,
		Verbose:    false,
	}

	stats, err := pipeline.New(cfg, p).Run()
	if err != nil {
		t.Fatalf("pipeline run failed: %v", err)
	}

	if stats.RecordsProcessed != 3 {
		t.Errorf("expected 3 records processed, got %d", stats.RecordsProcessed)
	}
	if stats.RecordsFailed != 0 {
		t.Errorf("expected 0 failures, got %d", stats.RecordsFailed)
	}

	data, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatalf("could not read output: %v", err)
	}

	var records []map[string]interface{}
	if err := json.Unmarshal(data, &records); err != nil {
		t.Fatalf("output is not valid JSON: %v\nraw:\n%s", err, string(data))
	}
}

func TestPipeline_Workers_Parallel(t *testing.T) {
	lines := "ts,level,msg\n"
	for i := 0; i < 500; i++ {
		lines += "2023-01-01T00:00:00Z,INFO,event\n"
	}
	inPath := writeTempFile(t, lines)
	outPath := filepath.Join(t.TempDir(), "out.json")

	p, _ := parser.New("csv")
	cfg := pipeline.Config{
		InputFile:  inPath,
		OutputFile: outPath,
		Format:     "csv",
		Workers:    4,
		BatchSize:  100,
		BufferSize: 65536,
	}

	stats, err := pipeline.New(cfg, p).Run()
	if err != nil {
		t.Fatalf("pipeline error: %v", err)
	}
	if stats.RecordsProcessed != 500 {
		t.Errorf("expected 500 records, got %d", stats.RecordsProcessed)
	}
}
