// Package pipeline orchestrates concurrent reading, parsing, and writing of records.
package pipeline

import (
	"bufio"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"sync"
	"sync/atomic"

	"github.com/yourusername/go-data-parser/internal/models"
	"github.com/yourusername/go-data-parser/internal/parser"
)

// Config holds all runtime parameters for the pipeline.
type Config struct {
	InputFile  string
	OutputFile string
	Format     string
	Workers    int
	BatchSize  int
	BufferSize int
	Verbose    bool
}

// Pipeline coordinates the fan-out/fan-in processing stages.
type Pipeline struct {
	cfg    Config
	parser parser.Parser
}

// New creates a ready-to-run Pipeline.
func New(cfg Config, p parser.Parser) *Pipeline {
	return &Pipeline{cfg: cfg, parser: p}
}

// Run executes the full pipeline and returns aggregate stats.
// Stages:
//  1. Reader  – reads lines from file, dispatches to batchCh
//  2. Workers – N goroutines parse batches concurrently
//  3. Writer  – collects results from resultCh, writes JSON output
func (pl *Pipeline) Run() (*models.Stats, error) {
	inFile, err := os.Open(pl.cfg.InputFile)
	if err != nil {
		return nil, fmt.Errorf("open input: %w", err)
	}
	defer inFile.Close()

	outFile, err := os.Create(pl.cfg.OutputFile)
	if err != nil {
		return nil, fmt.Errorf("create output: %w", err)
	}
	defer outFile.Close()

	batchCh := make(chan models.Batch, pl.cfg.Workers*2)
	resultCh := make(chan models.Batch, pl.cfg.Workers*2)

	var (
		wg    sync.WaitGroup
		stats models.Stats
	)

	// ── Stage 1: Reader ───────────────────────────────────────────────────────
	go func() {
		defer close(batchCh)
		scanner := bufio.NewScanner(inFile)
		scanner.Buffer(make([]byte, pl.cfg.BufferSize), pl.cfg.BufferSize)

		var headers []string
		lineNum := 0
		batch := make(models.Batch, 0, pl.cfg.BatchSize)

		for scanner.Scan() {
			line := scanner.Text()
			lineNum++

			// First line: extract headers for positional formats.
			if lineNum == 1 {
				hdrs, err := pl.parser.ParseHeaders(line)
				if err != nil {
					log.Printf("warning: header parse error: %v", err)
				}
				if hdrs != nil {
					headers = hdrs
					continue // header row is not a data record
				}
			}

			rec := models.NewRecord(lineNum, line)
			rec.Fields["_raw"] = line // placeholder; worker will fully parse
			rec.Fields["_headers"] = fmt.Sprintf("%v", headers)
			batch = append(batch, rec)

			if len(batch) >= pl.cfg.BatchSize {
				batchCh <- batch
				batch = make(models.Batch, 0, pl.cfg.BatchSize)
			}
		}
		if len(batch) > 0 {
			batchCh <- batch
		}
		if err := scanner.Err(); err != nil {
			log.Printf("scanner error: %v", err)
		}
	}()

	// ── Stage 2: Workers ──────────────────────────────────────────────────────
	for i := 0; i < pl.cfg.Workers; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			for rawBatch := range batchCh {
				parsed := make(models.Batch, 0, len(rawBatch))
				for _, raw := range rawBatch {
					// Re-parse with full parser to populate Fields properly.
					// (In the reader we stored _raw so we can parse in parallel here.)
					hdrs := parseHeadersFromField(raw.Fields["_headers"])
					rec, err := pl.parser.ParseLine(raw.LineNum, raw.RawLine, hdrs)
					if err != nil {
						atomic.AddInt64(&stats.RecordsFailed, 1)
						if pl.cfg.Verbose {
							log.Printf("[worker %d] parse error: %v", workerID, err)
						}
						raw.Valid = false
						raw.ErrorMsg = err.Error()
						parsed = append(parsed, raw)
						continue
					}
					if rec != nil {
						atomic.AddInt64(&stats.RecordsProcessed, 1)
						parsed = append(parsed, rec)
					}
				}
				atomic.AddInt64(&stats.BatchesRun, 1)
				resultCh <- parsed
			}
		}(i)
	}

	// Close resultCh once all workers are done.
	go func() {
		wg.Wait()
		close(resultCh)
	}()

	// ── Stage 3: Writer ───────────────────────────────────────────────────────
	bw := bufio.NewWriterSize(outFile, pl.cfg.BufferSize)
	enc := json.NewEncoder(bw)
	enc.SetIndent("", "  ")

	// Wrap all records in a JSON array.
	if _, err := fmt.Fprintln(bw, "["); err != nil {
		return nil, err
	}

	first := true
	for batch := range resultCh {
		for _, rec := range batch {
			if !first {
				if _, err := fmt.Fprintln(bw, ","); err != nil {
					return nil, err
				}
			}
			if err := enc.Encode(rec); err != nil {
				log.Printf("encode error: %v", err)
			}
			first = false
		}
	}

	if _, err := fmt.Fprintln(bw, "]"); err != nil {
		return nil, err
	}
	if err := bw.Flush(); err != nil {
		return nil, fmt.Errorf("flush output: %w", err)
	}

	return &stats, nil
}

// parseHeadersFromField reconstructs the []string header slice stored as a
// debugging field by the reader stage. In production you'd pass headers via
// a proper channel message; this keeps the example self-contained.
func parseHeadersFromField(raw string) []string {
	if raw == "" || raw == "[]" {
		return nil
	}
	// Strip brackets and split on space.
	raw = raw[1 : len(raw)-1]
	if raw == "" {
		return nil
	}
	var out []string
	cur := ""
	for _, ch := range raw + " " {
		if ch == ' ' {
			if cur != "" {
				out = append(out, cur)
				cur = ""
			}
		} else {
			cur += string(ch)
		}
	}
	return out
}
