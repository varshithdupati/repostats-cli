# RepoStats CLI (August 2025)

Go CLI showcase that parses service logs and summarizes operational signals.

## Features
- Fast line-by-line parser for repo/application log snapshots.
- Reports total lines, warnings, and errors.
- Clean package split between command and analyzer logic.
- Unit tests and CI pipeline.

## Architecture
```
[CLI Entry] --> [Analyzer Package] --> [Stats Model]
      |              |
      +--> [Input Source] (sample or app.log)
```

## Setup
```bash
go mod tidy
```

## Usage
```bash
go run ./cmd/repostats --sample
```

## Tests
```bash
go test ./...
```

## Demo
```bash
make demo
```

## Future Work
- Add JSON output mode.
- Add commit-author and file-level analytics.
- Add threshold-based exit codes for CI gates.
