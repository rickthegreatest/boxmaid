# boxmaid

**Render Mermaid as terminal text in Go and Rust.** Use it as a CLI, embed it in a library, or put it in a Bubble Tea or Ratatui app. No browser, JavaScript runtime, or image protocol required.

![Boxmaid renders Mermaid source through native layout to terminal text, with Go and Rust support.](docs/assets/hero.svg)

[Website](https://rickthegreatest.github.io/boxmaid/) · [Quick start](#how-do-i-try-it) · [Go](#how-do-i-use-the-go-library) · [Rust](#how-do-i-use-the-rust-crate) · [Agent guide](docs/agents.md) · [Syntax coverage](docs/syntax.md) · [Architecture](docs/architecture.md)

[![CI](https://github.com/rickthegreatest/boxmaid/actions/workflows/ci.yml/badge.svg)](https://github.com/rickthegreatest/boxmaid/actions/workflows/ci.yml)
[![GitHub release](https://img.shields.io/github/v/release/rickthegreatest/boxmaid)](https://github.com/rickthegreatest/boxmaid/releases/latest)
[![Go Reference](https://pkg.go.dev/badge/github.com/rickthegreatest/boxmaid.svg)](https://pkg.go.dev/github.com/rickthegreatest/boxmaid)
[![crates.io](https://img.shields.io/crates/v/boxmaid.svg)](https://crates.io/crates/boxmaid)
[![Rust docs](https://docs.rs/boxmaid/badge.svg)](https://docs.rs/boxmaid)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

## What does it do?

Boxmaid turns Mermaid source into Unicode box-drawing characters or plain ASCII. It provides:

- **22 diagram families**, with explicitly documented syntax coverage.
- **Width-aware layout:** label wrapping and alternate directions when diagrams are too wide.
- **Cells with semantic roles:** style nodes, edges, labels, and clusters in your own UI.
- **Native integrations:** a pannable Bubble Tea model and a Ratatui widget.
- **Shared output fixtures:** the Go and Rust implementations are checked against the same text.

The Go core has no third-party dependencies. The Rust core depends on `regex`; Ratatui is optional. The CLI and rendering libraries work offline. `-live` only constructs a URL; opening it is up to you.

## What does it look like inside a real TUI?

![The Boxmaid service runbook switches diagrams and toggles between rendered output and Mermaid source inside Bubble Tea.](docs/assets/runbook.gif)

Run `go run ./tui/examples/runbook` from a checkout with Go 1.26+. Select a diagram with **1–3**, toggle its Mermaid source with **s**, and pan with arrows or **hjkl**. See the [walkthrough, static screenshots, and Ratatui capture](docs/demo.md) or the [complete example](tui/examples/runbook).

## How do I try it?

Install the Go CLI:

```sh
go install github.com/rickthegreatest/boxmaid/cmd/boxmaid@latest
```

Or install the Rust CLI:

```sh
cargo install boxmaid --locked
```

You can also download a [prebuilt binary](https://github.com/rickthegreatest/boxmaid/releases/latest) for Linux, macOS, or Windows.

From a checkout, use `go run ./cmd/boxmaid docs/examples/pipeline.mmd` or `cargo run --manifest-path rust/Cargo.toml -- docs/examples/pipeline.mmd`.

Both install a command named `boxmaid` and use the same flags. Go core/CLI requires Go 1.22+, Bubble Tea v2 integration Go 1.26+, and Rust 1.88+.

```sh
printf 'flowchart LR\n  A[Source] --> B[Layout] --> C[Text]\n' | boxmaid
```

```text
┌────────┐    ┌────────┐    ┌──────┐
│ Source ├───►│ Layout ├───►│ Text │
└────────┘    └────────┘    └──────┘
```

## How do I render files, Markdown, or CI output?

Flags can go before or after filenames. Without a filename, the CLI reads piped stdin. Use `-` for stdin explicitly, or `--` before a filename beginning with `-`.

```sh
boxmaid diagram.mmd                         # fit to an interactive terminal
boxmaid -w 80 -ascii diagram.mmd             # plain ASCII, 80-column budget
boxmaid -theme nord diagram.mmd              # default, mono, dracula, nord
boxmaid -md README.md                        # replace fenced Mermaid with fenced text
boxmaid -w 80 -color never diagram.mmd        # reproducible log output
boxmaid -w 80 -require-fit diagram.mmd        # fail instead of printing an oversized diagram
boxmaid -strict diagram.mmd                  # fail if any statement was not understood
boxmaid -json -strict -w 80 diagram.mmd      # one JSON object, for agents and scripts
boxmaid -live diagram.mmd                    # print a mermaid.live fallback URL
boxmaid -list                               # supported header spellings
boxmaid -version
boxmaid -help
```

Colour defaults to interactive terminals only. Non-empty `NO_COLOR` disables automatic colour; `-color always|never` overrides it. Markdown replacement always emits plain text and preserves blocks it cannot render.

| Exit code | Meaning |
|---|---|
| `0` | Success; width fitting may still be best-effort |
| `1` | A diagram could not render, or output could not be written |
| `2` | Invalid arguments or unreadable input |
| `3` | A diagram exceeded the budget with `-require-fit`; that diagram is not printed |
| `4` | A statement was not understood with `-strict`; that diagram is not printed |

Drawings go to stdout; diagnostics go to stderr. A statement Boxmaid can't draw is reported with its line number:

```text
boxmaid: diagram.mmd:3: not understood: foo bar
```

With several files, processing continues after input/render errors and the highest exit code is returned. Already-rendered files remain on stdout if a later file fails.

## How do I use the Go library?

```sh
go get github.com/rickthegreatest/boxmaid
```

```go
import (
    "fmt"
    "github.com/rickthegreatest/boxmaid"
)

func draw(src string) error {
    pic, err := boxmaid.Render(src, boxmaid.Options{Width: 80})
    if err != nil {
        return err
    }
    fmt.Println(pic)                         // plain text; title is in pic.Title
    fmt.Println(pic.ANSI(boxmaid.NordTheme))  // optional ANSI styling
    return nil
}
```

`Picture` exposes `W`, `H`, and `Cells`. Each cell has a `Role`, `Color`, and `Bold` flag. `Theme.CellStyle` resolves styling for custom adapters. `ReplaceMermaid` transforms Markdown; `LiveURL` creates a fallback link. An unknown header returns `*UnsupportedError`; empty content returns `ErrEmpty`; malformed source encoding returns `ErrInvalidUTF8`.

For **Bubble Tea v2**, add `github.com/rickthegreatest/boxmaid/tui`:

```go
m := tui.New(src)
m.SetSize(width, height)                     // call when allocated space changes
// In Init:   return m.Init()                // picks dark or light styles
// In Update: m, cmd = m.Update(msg)
// In View:   tea.NewView(m.View())
```

The model supports arrows, `hjkl`, page keys, Home/End, and mouse-wheel panning. Its view keeps the allocated height. See the [runnable viewer](tui/examples/viewer/main.go).

## How do I use the Rust crate?

```sh
cargo add boxmaid
# For a Ratatui widget:
cargo add boxmaid --features ratatui
```

```rust
let pic = boxmaid::render(src, &boxmaid::Options { width: 80, ascii: false })?;
println!("{pic}");                           // plain text; title is in pic.title
println!("{}", pic.ansi(&boxmaid::Theme::nord()));
```

With the `ratatui` feature, `&Picture` is a `Widget`. Use `Diagram` for themes and scrolling:

```rust
frame.render_widget(
    boxmaid::Diagram::new(&pic).theme(boxmaid::Theme::nord()).scroll(0, top),
    area,
);
```

See the [runnable Ratatui viewer](rust/examples/ratatui_viewer.rs). Call `render` again when the column budget changes; scrolling a widget does not repeat layout.

## Which diagrams can I render?

| Family | Mermaid header |
|---|---|
| Flowchart | `flowchart`, `graph`, `flowchart-elk` |
| Sequence | `sequenceDiagram` |
| Class | `classDiagram`, `classDiagram-v2` |
| State | `stateDiagram`, `stateDiagram-v2` |
| Entity relationship | `erDiagram` |
| C4 | `C4Context`, `C4Container`, `C4Component`, `C4Dynamic`, `C4Deployment` |
| Gantt, pie, journey | `gantt`, `pie`, `journey` |
| Timeline, mindmap, git graph | `timeline`, `mindmap`, `gitGraph` |
| Quadrant, XY chart | `quadrantChart`, `xychart-beta`, `xychart` |
| Kanban, packet | `kanban`, `packet-beta`, `packet` |
| Sankey, radar, treemap | `sankey-beta`, `radar-beta`, `treemap-beta` (also without `-beta`) |
| Requirement | `requirementDiagram` |
| Architecture, block | `architecture-beta`, `block-beta` (also without `-beta`) |

![Actual Boxmaid output: a sequence diagram and a class diagram, rendered with a high-contrast Nord-based palette.](docs/assets/gallery.svg)

Images are generated from [these Mermaid examples](docs/examples/) by `go run ./internal/artwork`. They show actual diagram geometry and text, with presentation styling for this page.

## What are the compatibility limits?

**This is a selective Mermaid renderer, not a Mermaid validator or a pixel-equivalent replacement.** Read [the syntax reference](docs/syntax.md) before relying on a particular construct.

- Statements Boxmaid doesn't understand are left out of the drawing and listed in `pic.Skipped` / `pic.skipped`, or on stderr in the CLI. Use `-strict` to fail instead. Styling and accessibility statements may have no effect and are not listed.
- Some visual charts use terminal-friendly representations: pie, radar, and Sankey data become bars or lists. Architecture edge-side hints influence overall direction, not exact attachment sides.
- Width fitting is best-effort. If nothing fits, the narrowest attempt is returned. Compare `pic.W` / `pic.w` with your budget, or use CLI `-require-fit`.
- `Width: 0` / `width: 0` means unlimited in the library. In the CLI, zero uses detected terminal width when interactive and unlimited width when piped.
- Width measurements cover common CJK, emoji, ZWJ sequences, flags, and combining marks. Terminal/font Unicode behavior can differ.
- Markdown transformation handles backtick and tilde fences, including longer outer fences and CRLF. It is not a complete Markdown parser; blockquote-prefixed fences are left alone.

## How should an agent use this repository?

To draw diagrams, use the JSON output. It contains the drawing, or the lines to fix:

```sh
boxmaid -json -strict -w 80 diagram.mmd
```

The [agent guide](docs/agents.md) describes every field, exit code and library call. In Claude Code, install the [skill](skills/boxmaid/SKILL.md) with `/plugin marketplace add rickthegreatest/boxmaid` and `/plugin install boxmaid@boxmaid`.

To change Boxmaid itself, start with [AGENTS.md](AGENTS.md). [llms.txt](docs/llms.txt) is an index of the documentation, also served at [rickthegreatest.github.io/boxmaid/llms.txt](https://rickthegreatest.github.io/boxmaid/llms.txt).

## How is the project tested and maintained?

The root Go package contains the public API and styling. Parsing, layout, drawing, and implementation tests live in `internal/renderer/`; the CLI is in `cmd/boxmaid/`, the Bubble Tea module in `tui/`, and the Rust crate in `rust/`.

The graph-based renderers share a graph model, layered layout, and drawing canvas. Both languages use shared fixtures; CI also compares their CLI output at several widths. See [architecture](docs/architecture.md) for the module map and [CONTRIBUTING.md](CONTRIBUTING.md) for the full check sequence.

```sh
scripts/check.sh
```

Release procedure and package ordering are documented in [docs/releasing.md](docs/releasing.md). Changes are listed in [CHANGELOG.md](CHANGELOG.md).

## What is the license?

[MIT](LICENSE).
