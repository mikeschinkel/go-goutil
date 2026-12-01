# Repository Guidelines

## Project Structure & Module Organization
- Root module `github.com/mikeschinkel/go-goutil` holds package `goutil`: Go-module knowledge (go.mod parsing, nested module discovery, replace classification, API diffs, verification tool runners). It came from gomion's `gommod/goutils`.
- `test/` is its own module and holds every test, against the exported API. Its `go.mod` replaces go-goutil with `..`.
- `doterr.go` is a copy of go-doterr's, written by `make sync DIR=<go-goutil>` in the go-doterr checkout. Never edit it here, and never require go-doterr as a module.
- `bin/` (created by builds) is disposable and gitignored.

## Build, Test, and Development Commands
- `just work` — write the (uncommitted) `go.work` over the root and `test/` modules; run once before local development. CI uses `GOWORK=off`.
- `just test` — run race-enabled tests in `test/`.
- `just lint` — run golangci-lint (v2.15.0) in every module.
- `just tidy` / `just vet` — `go mod tidy` every module without `go.work`; `go vet`.

## Coding Style & Naming Conventions
- Go 1.27. The root module requires its siblings (go-dt, dtx) by published version and carries no `replace`.
- Always `gofmt`. Use go-dt's domain types (`dt.DirPath`, `dt.Filepath`, `dt.RelDirPath`) for paths, not `string`.
- Functions keep a single return through `goto end`, and build errors with `NewErr(ErrSentinel, "key", value, cause)` against the sentinels in `errors.go`.
- Keep git out of this package: go-gitutil owns git, and goutil requires neither go-gitutil nor gomion.

## Testing Guidelines
- Tests live in `test/`, not in `*_test.go` files beside the code (Endless decision ED-1650). An unexported function that genuinely needs a test gets an exported wrapper in a build-tagged file, never an in-package test.
- Prefer table-driven tests. Filesystem tests build their trees under `t.TempDir()`.

## Commit & Pull Request Guidelines
- Write commit messages in active voice and explain why, not only what.
- Releases come from the Release workflow, never from hand-made tags.
