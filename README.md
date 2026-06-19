# Go High-Performance Data Parser

[![CI](https://github.com/LT101Airborne/Golang-High-Performance-Data-Parser/actions/workflows/ci.yml/badge.svg)](https://github.com/LT101Airborne/Golang-High-Performance-Data-Parser/actions)
[![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?logo=go)](https://go.dev/)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

A concurrent, memory-efficient structured-data parser built in Go. Designed to handle millions of records from CSV, TSV, and JSON Lines files using a fan-out/fan-in worker pipeline — applicable to log ingestion, security data engineering, and ETL automation workflows.

---

## Features

| Feature | Detail |
|---|---|
| **Multi-format support** | CSV, TSV, JSON Lines (NDJSON) |
| **Concurrent processing** | Configurable worker pool with fan-out/fan-in pipeline |
| **Memory efficiency** | Streaming reads with buffered I/O — constant memory regardless of file size |
| **Structured output** | Parsed records emitted as JSON for downstream consumption |
| **Throughput stats** | Optional benchmark flag reports records/sec and elapsed time |
| **Race-condition safe** | Tested with Go's `-race` detector |

---

## Architecture

```
┌─────────────┐     batches     ┌──────────────────────┐    results    ┌──────────────┐
│  File Reader │ ──────────────► │  Worker Pool (N cpu) │ ────────────► │  JSON Writer │
│  (streaming) │                 │  concurrent parsers  │               │  (buffered)  │
└─────────────┘                 └──────────────────────┘               └──────────────┘
       │                                   │
  bufio.Scanner                    goroutine per worker
  64 KB buffer                     sync/atomic stats
```

The pipeline has three stages:

1. **Reader** — scans the input file line by line using `bufio.Scanner`, groups lines into batches, and sends them to `batchCh`.
2. **Workers** — N goroutines read from `batchCh`, call the appropriate format parser on each record, and forward results to `resultCh`.
3. **Writer** — drains `resultCh` and writes a single JSON array to the output file using a buffered writer.

---

## Getting Started

### Prerequisites

- Go 1.21+

### Build

```bash
git clone https://github.com/LT101Airborne/Golang-High-Performance-Data-Parser.git
cd go-data-parser
make build          # produces ./bin/go-data-parser
```

### Run

```bash
# Parse a CSV file with 4 workers
./bin/go-data-parser \
  --input  data/logs.csv \
  --output data/parsed.json \
  --format csv \
  --workers 4 \
  --bench

# Parse JSON Lines with verbose output
./bin/go-data-parser \
  --input  data/events.jsonl \
  --output data/events_out.json \
  --format jsonl \
  --verbose
```

### Quick example with sample data

```bash
make run-example
```

Expected output:

```
--- Benchmark Results ---
Records processed : 5
Records failed    : 0
Elapsed time      : 2ms
Throughput        : 2500 records/sec
Output written to : testdata/output.json
```

---

## CLI Flags

| Flag | Default | Description |
|---|---|---|
| `--input` | *(required)* | Path to input file |
| `--output` | `output.json` | Path to output JSON file |
| `--format` | `csv` | Input format: `csv`, `tsv`, `jsonl` |
| `--workers` | `runtime.NumCPU()` | Number of parallel worker goroutines |
| `--batch` | `1000` | Records per batch sent to workers |
| `--bench` | `false` | Print throughput benchmark summary |
| `--verbose` | `false` | Enable detailed logging |

---

## Testing

```bash
# Run all tests with race detector
make test

# Run parser micro-benchmarks
make bench
```

Sample benchmark output (Apple M2, Go 1.21):

```
BenchmarkCSVParseLine-8   3823447   312.4 ns/op   256 B/op   5 allocs/op
```

---

## Project Structure

```
go-data-parser/
├── cmd/
│   └── parser/
│       └── main.go             # CLI entry point & flag parsing
├── internal/
│   ├── models/
│   │   └── record.go           # Record, Batch, Stats types
│   ├── parser/
│   │   ├── parser.go           # Parser interface + CSV/TSV/JSONL implementations
│   │   └── parser_test.go      # Unit tests & benchmarks
│   └── pipeline/
│       ├── pipeline.go         # Fan-out/fan-in orchestration
│       └── pipeline_test.go    # Integration tests
├── testdata/
│   ├── sample.csv
│   └── sample.jsonl
├── .github/
│   └── workflows/
│       └── ci.yml              # GitHub Actions: test, build, lint
├── Makefile
├── go.mod
└── README.md
```

---

## Design Decisions

**Why a worker pool instead of per-line goroutines?**  
Spawning a goroutine per line at millions of records overwhelms the scheduler. A fixed pool amortizes goroutine overhead and keeps memory bounded.

**Why `bufio.Scanner` with a custom buffer?**  
The default 64KB scanner buffer is too small for wide structured files. Setting an explicit buffer avoids `bufio.ErrTooLong` on data-dense lines without loading the entire file into memory.

**Why `sync/atomic` for stats instead of a mutex?**  
Workers only increment counters — no reads during processing. Atomic increments are faster and avoid lock contention across N workers.

---

## Use Cases

- **Log pipeline tooling** — parse raw syslog / access log exports into structured JSON for SIEM ingestion
- **Security data engineering** — process network flow exports (NetFlow/IPFIX CSV) at high throughput
- **ETL automation** — pre-process large datasets before loading into databases or data lakes

---

## License

MIT — see [LICENSE](LICENSE).
