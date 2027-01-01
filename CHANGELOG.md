# Changelog

## 0.2.0 — 2027-01-01

These can break an upgrade. To stay where you are, pin 0.1.1.

- The Bubble Tea module is for Bubble Tea v2 and Lip Gloss v2, and needs Go 1.26. `DefaultStyles` takes whether the background is dark, and the model picks its styles from the terminal's background if you return its `Init` command from yours.
- The Rust `ratatui` feature is for Ratatui 0.30, through `ratatui-core`.
- The Rust `Picture` has a new public field, `skipped`, so code that builds one must set it.

Everything else:

- Report statements that could not be drawn instead of dropping them silently: with line numbers on stderr, and in the new `Picture.Skipped` (Go) and `Picture.skipped` (Rust). A diagram with nothing drawable in it now names the first line that was not understood.
- Add `-strict`, which exits with status 4 if any statement was not understood.
- Add `-json`, which prints one JSON object per input with the drawing, its size, skipped statements and errors.
- Accept flags after filenames, and print requested `-help` on stdout.
- Fix crashes in the Go implementation on a git graph with `merge` or `branch` and no name, and on a radar chart with an `axis` line after a `curve`.
- Fix class relations written without spaces when a name ends or starts with `o`, such as `Todo-->Item`.
- Honour `autonumber off` in sequence diagrams, and ignore the contents of `accDescr { … }` blocks.
- Entity relationship diagrams: cardinalities in words (`only one to zero or more`), `subgraph`, and `:::class`.
- Class diagrams: names in backquotes, `class A <<interface>>`, and heads at both ends (`<|--|>`).
- Flowcharts: `@{ … }` after a shape. In any diagram, a quoted label can run over several lines.
- Block diagrams: block arrows. Gantt charts: `vert` markers, `weekend friday`, and `until` with several tasks. XY charts: labels on values.
- State diagrams: a comment after a statement. Git graphs: `mainBranchName`. Architecture: `align` is accepted.
- Diagrams embedded in a flowchart node or a state are drawn as that node or state, and reported.
- Draw the ticks of a gantt axis as `+` in ASCII mode instead of `?`, and read only finite decimal numbers in charts. An XY chart series with an unreadable value is left out whole, since its other values moved to the wrong category.
- Add an agent skill and Claude Code plugin, serve `llms.txt` from the website, and add `scripts/check.sh` to run every check at once.
- Add a runnable Bubble Tea service-runbook demo, terminal recordings, and an embedding walkthrough with a Ratatui capture.
- Move Go parsing, layout, canvas, and implementation tests into `internal/renderer/`, leaving the public API, styling, and contract tests at the repository root.
- Preserve public Go named types and method sets, and build the public cell grid directly from the selected canvas after width fitting.
- Update the architecture map and contributor/agent guidance for the new package layout.

## 0.1.1 — 2026-10-18

- Correct the Go module path and best-effort fitting description in Rust's generated API documentation.
- Build docs.rs documentation with all features, including the Ratatui widget.
- Link the published packages, showcase website, and launch discussion from the project documentation.
- Align Go CLI, TUI dependency, and Rust package versions for the patch release.

## 0.1.0 — 2026-10-18

First release of the Go module (`github.com/rickthegreatest/boxmaid`, plus `/tui` for Bubble Tea) and the Rust crate (`boxmaid`, with an optional `ratatui` feature).

- Draws 22 Mermaid diagram types: flowchart, sequence, class, state, ER, C4, gantt, pie, journey, timeline, mindmap, git graph, quadrant, XY chart, kanban, packet, sankey, radar, treemap, requirement, architecture and block.
- Uses a layered layout for graph diagrams, with nested subgraphs, ports, self loops, edge labels and multiplicities.
- Fits the output to a width by wrapping labels and switching direction.
- Has a pure-ASCII mode, Unicode-aware widths, and roles per cell for theming.
- Comes with built-in ANSI themes: default, mono, dracula and nord.
- Helpers: `ReplaceMermaid` (render the mermaid blocks of a Markdown document) and `LiveURL` (link to mermaid.live).
- Includes a `boxmaid` command line tool in both languages.
- CLI contract: validated flags, successful help/version commands, predictable stderr/exit codes, pipeline-friendly output, and `-require-fit` for strict column budgets.
- Compact linear flowcharts, cell-aware Unicode pie-label truncation, overflow-safe pie proportions, and consistent membership for redeclared architecture groups/services.
- Unicode-safe class-name parsing, grapheme-aware word splitting, and standard UTF-8 identifier decoding; malformed byte input returns an error instead of panicking.
- Markdown transformations preserve outer code examples, matching fence lengths/characters, indentation, and CRLF.
- Bubble Tea viewport sizing, immediate style/options updates, and stable-height views; viewer examples expose navigation and position.
- Human- and agent-oriented guides, question-led README, architecture map, and reproducible SVG artwork generated from actual output.
- Cross-platform/minimum-version CI, CLI parity checks, package verification, and tagged binary-release automation.
- Rust minimum version is 1.88, matching the locked TUI dependency graph rather than advertising an unsupported toolchain.
