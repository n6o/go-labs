# go-labs 🧪

[**日本語 (Japanese)**](./README.ja.md)

**go-labs** is a sandbox repository for experimenting with and verifying the behaviors of Go's standard and third-party libraries.
It focuses on understanding internal mechanics, concurrency patterns, and edge cases through proof-of-concept codes and tests.

## 📂 Project Layout

This repository follows the [Organizing a Go module](https://go.dev/doc/modules/layout) concepts.

```text
go-labs/
├── cmd/           # Main applications (entry points) for larger experiments.
├── internal/      # Private library code and shared test utilities.
├── std/           # Experiments with Go Standard Libraries (net, context, sync, etc.).
└── third_party/   # Experiments with Third-party Libraries.

```

## 🚀 How to Run

Most experiments are written as Go tests to ensure reproducibility.

### Run all tests

```bash
go test ./...

```

### Run specific experiments (verbose mode)

```bash
go test -v ./std/net/dialer/...

```

### Detect Data Races

Since many experiments involve concurrency, using the race detector is highly recommended.

```bash
go test -race ./std/sync/...

```
