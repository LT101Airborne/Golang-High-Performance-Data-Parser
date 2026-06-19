package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"runtime"
	"time"

	"github.com/yourusername/go-data-parser/internal/parser"
	"github.com/yourusername/go-data-parser/internal/pipeline"
)

const (
	defaultBatchSize  = 1000
	defaultBufferSize = 64 * 1024 // 64KB
)

func main() {
	var (
		inputFile  = flag.String("input", "", "Path to input data file (required)")
		outputFile = flag.String("output", "output.json", "Path to output file")
		format     = flag.String("format", "csv", "Input format: csv, tsv, jsonl")
		workers    = flag.Int("workers", runtime.NumCPU(), "Number of parallel workers")
		batchSize  = flag.Int("batch", defaultBatchSize, "Records per processing batch")
		verbose    = flag.Bool("verbose", false, "Enable verbose logging")
		benchmark  = flag.Bool("bench", false, "Print throughput benchmark stats")
	)
	flag.Parse()

	if *inputFile == "" {
		fmt.Fprintln(os.Stderr, "error: --input flag is required")
		flag.Usage()
		os.Exit(1)
	}

	cfg := pipeline.Config{
		InputFile:  *inputFile,
		OutputFile: *outputFile,
		Format:     *format,
		Workers:    *workers,
		BatchSize:  *batchSize,
		BufferSize: defaultBufferSize,
		Verbose:    *verbose,
	}

	if *verbose {
		log.Printf("Starting parser: workers=%d, batch=%d, format=%s", cfg.Workers, cfg.BatchSize, cfg.Format)
	}

	start := time.Now()

	p, err := parser.New(cfg.Format)
	if err != nil {
		log.Fatalf("failed to create parser: %v", err)
	}

	pl := pipeline.New(cfg, p)
	stats, err := pl.Run()
	if err != nil {
		log.Fatalf("pipeline error: %v", err)
	}

	elapsed := time.Since(start)

	if *benchmark || *verbose {
		fmt.Printf("\n--- Benchmark Results ---\n")
		fmt.Printf("Records processed : %d\n", stats.RecordsProcessed)
		fmt.Printf("Records failed    : %d\n", stats.RecordsFailed)
		fmt.Printf("Elapsed time      : %s\n", elapsed.Round(time.Millisecond))
		if elapsed.Seconds() > 0 {
			throughput := float64(stats.RecordsProcessed) / elapsed.Seconds()
			fmt.Printf("Throughput        : %.0f records/sec\n", throughput)
		}
		fmt.Printf("Output written to : %s\n", cfg.OutputFile)
	}
}
