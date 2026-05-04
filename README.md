# Log Analyzer (Go CLI)

A simple command-line tool written in Go to analyze log files and count occurrences of different log levels like **ERROR**, **WARNING**, and **INFO**.

## Features

- Reads a log file line by line
- Counts:
  - Total lines
  - ERROR logs
  - WARNING logs
  - INFO logs
- Case-insensitive matching
- Lightweight and fast

### Requirements

- Go 1.22+

### Installation & Usage

```bash
git clone https://github.com/ranasthala-dev/go-log-analyzer.git
cd go-log-analyzer
go run main.go --dir=log_folder
```