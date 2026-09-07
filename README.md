# fixgen-cli

Small fixture generator for webhook payloads. Point it at a JSON schema
description and it prints deterministic records, so tests and demos can share
the same fake data.

```sh
go run . schema.json --count 20 --seed 9
```

Schema files list a name and a set of fields; supported field types are
string, int, bool, timestamp, enum and uuid. The seed fixes the output, and
count must be between 1 and 1000.

Tests run with `go test ./...`.
