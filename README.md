# protoenum

[![Go Reference](https://pkg.go.dev/badge/github.com/apstndb/protoenum.svg)](https://pkg.go.dev/github.com/apstndb/protoenum)

Parse and format protobuf enum values by their **short names** — the
conventional `ENUM_NAME_` prefix is trimmed when present — for CLI flags and
interactive commands that expose proto enum choices to humans.

```go
p, err := protoenum.Parse[sppb.RequestOptions_Priority]("HIGH")
// → sppb.RequestOptions_PRIORITY_HIGH (also accepts "high", "PRIORITY_HIGH")

protoenum.Format(sppb.RequestOptions_PRIORITY_HIGH) // "HIGH"
protoenum.Names[sppb.RequestOptions_Priority]()     // ["UNSPECIFIED", "LOW", "MEDIUM", "HIGH"]
```

- Trimming is per value: enums whose values are not prefixed (for example
  `ExecuteSqlRequest.QueryMode`'s `PLAN`/`PROFILE`/`NORMAL`) work unchanged,
  including mixed enums where only the `*_UNSPECIFIED` value carries the
  prefix (for example `TypeCode`).
- Parsing is case-insensitive and accepts both short and full value names.
- Generic over any generated enum type (`protoreflect.Enum` with the
  standard int32 representation); the only dependency is
  `google.golang.org/protobuf`.

Extracted from per-tool enum-name handling in Cloud Spanner CLIs
(spanner-mycli, execspansql), but not Spanner-specific.

**Status: experimental.**

## License

MIT
