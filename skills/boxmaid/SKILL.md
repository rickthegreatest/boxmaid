---
name: boxmaid
description: Draw Mermaid diagrams as Unicode or ASCII text with the boxmaid command. Use to show a flowchart, sequence, class, state, ER, gantt or other diagram in a terminal, chat reply, code comment, commit message or plain-text file; to see what Mermaid source looks like without a browser; or to replace the Mermaid blocks in a Markdown file with text.
---

# Drawing Mermaid diagrams as text

Write the Mermaid source, then draw it:

```sh
boxmaid -json -strict -w 80 <<'EOF'
flowchart LR
  A[Request] --> B{Cached?}
  B -- yes --> C[Reply]
  B -- no --> D[Fetch] --> C
EOF
```

The result is one JSON object. If `ok` is true, `text` is the drawing. Otherwise `error.code` says what to change:

- `skipped`: rewrite the statements listed in `skipped`, which have line numbers, in simpler Mermaid. If one can't be expressed, run again without `-strict` and tell the user what the drawing leaves out.
- `parse` or `empty`: nothing could be drawn; `error.message` names the first line that was not understood.
- `unsupported`: `boxmaid -list` shows the diagram types that work.
- `input`: the file is missing or is not UTF-8.

If `fits` is false, the drawing is wider than `-w`. Shorten labels, change `LR` to `TD`, or split the diagram. Choose `-w` for where the text will be read: 80 suits most terminals and code comments.

Put the drawing in a `text` code block so that it keeps its alignment, and look at it before you show it. Long labels and many crossing edges are easier to read after a small change to the source. Keep the Mermaid source if the diagram will be edited later.

## Other uses

- `boxmaid -md README.md` prints a Markdown file with its Mermaid blocks drawn. It writes to stdout and leaves the file alone.
- `-ascii` avoids Unicode box characters.
- `boxmaid -live diagram.mmd` prints a mermaid.live link for diagrams that need a browser. The link contains the whole source, so check with the user before sharing one for private material.

Supported syntax for each diagram type: https://rickthegreatest.github.io/boxmaid/syntax.md

## Installing

If `boxmaid` is missing, offer the user one of these:

```sh
go install github.com/rickthegreatest/boxmaid/cmd/boxmaid@latest
cargo install boxmaid --locked
```

Binaries are at https://github.com/rickthegreatest/boxmaid/releases/latest. If `-json` is rejected as an unknown flag, the installed version is 0.1.1 or older and needs an update.
