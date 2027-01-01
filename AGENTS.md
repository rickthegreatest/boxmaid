# Boxmaid

Boxmaid draws Mermaid diagrams as terminal text. The same renderer exists twice, in Go (repository root) and in Rust (`rust/`), and both print identical output. `tui/` is a separate Go module for Bubble Tea.

Using Boxmaid rather than changing it? Read [docs/agents.md](docs/agents.md) instead.

## Check a change

```sh
scripts/check.sh
```

It runs what CI runs on one platform (formatting, lint, tests, artwork, Go/Rust parity) in parallel, and prints output only for checks that fail. CI adds Linux, macOS, Windows and the minimum language versions: Go 1.22 for the core, Go 1.24 for `tui/`, Rust 1.88.

For one area while working: `go test ./internal/renderer/`, or `cargo test --manifest-path rust/Cargo.toml --all-features sequence`.

## Find the code

Each diagram type has one file per language with the same name: `internal/renderer/gantt.go` and `rust/src/gantt.rs`. They correspond almost line by line, so the finished side is the best guide for the other. [docs/architecture.md](docs/architecture.md) maps the shared parts: graph model, layout, canvas, text widths.

| To change | Edit |
|---|---|
| How a diagram is parsed or drawn | both language files, then the fixtures below |
| The CLI | `cmd/boxmaid/main.go` and `rust/src/bin/boxmaid.rs`; cover it in `scripts/check-parity.py` |
| The public API | `boxmaid.go`, `style.go` and `rust/src/lib.rs` |
| Supported syntax | the code, plus `docs/syntax.md` |
| README images | `docs/examples/` or `internal/artwork/`, then `go run ./internal/artwork` |

## Fixtures

Go writes the expected files and both languages test against them:

- `testdata/cases/*.mmd` are drawn into `testdata/golden/`.
- `testdata/skipped/*.mmd` hold statements Boxmaid can't draw; the `.txt` beside each lists what must be reported, with line numbers.

After an intended change, run `go test -run Golden -update .` and read the diff of every file it touched. The update accepts whatever the code now draws, so that reading is the actual test.

## What has to stay true

- **Go and Rust change together.** Users switch between them expecting the same text. Only the compressed bytes of a mermaid.live URL may differ.
- **Nothing is dropped silently.** A statement a parser can't use goes to `sk.add`, with its line index, so callers can tell a partial drawing from a complete one. Styling and accessibility statements are the exception; `presentational` in `skips.go` and `skips.rs` lists them.
- **Output is deterministic.** Draw in source order. Go map iteration order is random and must not reach the output.
- **Text is measured in terminal cells.** Use the helpers in `width.go` and `width.rs`; bytes and runes give wrong widths for CJK and emoji.
- **The Go core has no dependencies**, and the Rust core only `regex`. Anything for a terminal or UI framework belongs in `tui/`, the `ratatui` feature or the CLI.
- **Public Go types are declared in the root package**, not aliased from `internal/`, because replacing a named type with an alias breaks callers.
- **`tui/go.mod` names a released core version** without a local `replace`, since users build it outside this workspace. `go.work` handles local development.

Commits, tags, pushes and releases happen when the maintainer asks for them. [docs/releasing.md](docs/releasing.md) has the release steps.
