# configurable-alerting-engine

A tiny Go CLI that evaluates rules from a JSON file and prints either OK or ALERT depending on whether each value crosses its threshold.

## Key features

- Simple JSON-driven rule input
- Deterministic line-by-line text output
- Single static Go binary after build

## Project structure

- `main.go` — Parses rule JSON and prints alert states
- `go.mod` — Go module definition

## Requirements

- Go 1.22+

## Setup

```bash
git clone https://github.com/biprajit007/configurable-alerting-engine.git
cd configurable-alerting-engine
go build
```

## Usage

### rules.json

```bash
[{"name":"cpu","value":91,"threshold":80},{"name":"memory","value":55,"threshold":75}]
```

### Run

```bash
go run . rules.json
```

## Sample output

```text
[ALERT] cpu value=91.00 threshold=80.00
[OK] memory value=55.00 threshold=75.00
```

## Limitations / next improvements

- Only greater-than comparisons are supported
- No severity levels, templating, or notification backends
- JSON errors are not surfaced gracefully
