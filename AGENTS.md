# Agent instructions for `protoenum`

Go library (**MIT**): parse/format protobuf enum values by short names
(conventional `ENUM_NAME_` prefix trimmed per value). Generic over
`protoreflect.Enum`; the only dependency is `google.golang.org/protobuf`
(tests use descriptorpb enums to keep it that way — do NOT add heavier
protos just for tests).

Not Spanner-specific; keep it that way. Spanner-flavored conveniences
belong in the consuming tools.

## Commands

`mise.toml` owns tasks/tools; prefer `mise run check`; Makefile delegates.

## Conventions

- Prefix rule: SCREAMING_SNAKE of the enum descriptor's name + "_",
  trimmed per value (handles unprefixed and mixed enums). Parsing accepts
  short and full names case-insensitively.
- Versioning: stay on v0; breaking = minor, otherwise patch. GitHub
  Releases are the per-version truth; never re-tag. English only on
  github.com.
