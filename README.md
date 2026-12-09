# Advent of Code 2026

Solutions are written in Go. Install Go 1.27.5 or later, then add a Go
package for each day's work.

Run a day's main package with `go run ./day01` (using its actual directory
name). Once packages exist, run their tests with `go test ./...`.

## Pre-commit checks

Install [pre-commit](https://pre-commit.com/#installation), then install the
Git hook:

```sh
pre-commit install
```

Pre-commit installs the hook tools on first use. Run all checks manually
with `pre-commit run --all-files`. The hooks format Go code, check module
tidiness, lint Go and GitHub Actions, check spelling and common file issues,
and prevent commits directly to `main`. If a hook changes files, review and
stage the changes before committing again.

AI assistance is limited to Go language questions answered outside the context
of the puzzle, and to bootstrapping or other tasks unrelated to solving it.
See [.github/copilot-instructions.md](.github/copilot-instructions.md) for the
repository's Copilot instructions.
