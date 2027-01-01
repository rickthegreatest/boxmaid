# Using Boxmaid from an agent or a program

Boxmaid turns Mermaid source into terminal text, offline. This page covers the command line first, then the Go and Rust libraries.

`-json`, `-strict` and flags after filenames need a version newer than 0.1.1. Check with `boxmaid -version`.

## The command to use

```sh
boxmaid -json -strict -w 80 diagram.mmd
```

Or pipe the source in:

```sh
printf 'flowchart LR\n  A --> B\n' | boxmaid -json -strict -w 80
```

- `-w 80` sets the width. Without it, the width depends on the terminal.
- `-strict` refuses to draw when a statement was not understood, so you don't mistake a partial drawing for the whole diagram.
- `-json` puts the drawing and every diagnostic in one object on stdout. Nothing else is printed.

Leave out `-json` to get only the drawing on stdout, with diagnostics on stderr. Output that isn't going to a terminal has no colour codes.

## JSON output

One object per input, each on its own line, in the order the inputs were given. Failed inputs get one too. Every key is always present.

```json
{"input":"demo.mmd","ok":false,"kind":"flowchart","title":"","width":18,"height":7,"fits":true,"skipped":[{"line":3,"text":"foo bar"}],"text":"","error":{"code":"skipped","message":"statements not understood: 1"}}
```

| Key | Meaning |
|---|---|
| `input` | The file as given, or `-` for stdin |
| `ok` | Whether `text` holds a drawing. It can be true with a non-empty `skipped` unless you pass `-strict`. |
| `kind` | Diagram type, such as `flowchart` or `sequence` |
| `title` | The diagram's title. It is not part of `text`. |
| `width`, `height` | Size of the drawing in terminal cells |
| `fits` | Whether `width` is within the `-w` budget |
| `skipped` | Statements that were not drawn, or only partly: `line` in the source, from 1, and `text` |
| `text` | The drawing, or `""` when `error` is set |
| `error` | `null`, or a `code` from the table below and a `message` for people |

## Exit codes and what to do

| Exit | `error.code` | Meaning | Next step |
|---|---|---|---|
| 0 | | Drawn | Use `text`. Without `-strict`, look at `skipped` too. |
| 1 | `unsupported` | This diagram type can't be drawn | Use another type from `boxmaid -list`, or `boxmaid -live` for a browser link |
| 1 | `parse` | Nothing in the diagram could be drawn | Fix the line named in `message` |
| 1 | `empty` | No diagram, or one without content | Check the input |
| 2 | `input` | A file could not be read, or is not UTF-8 | Fix the path or encoding |
| 2 | | Bad flags. The message is on stderr, also with `-json`. | See `boxmaid -help` |
| 3 | `too_wide` | Wider than `-w`, with `-require-fit` | Raise `-w`, shorten labels, or split the diagram |
| 4 | `skipped` | Not fully understood, with `-strict` | Rewrite the lines in `skipped` using [supported syntax](syntax.md) |

With several inputs, all are processed and the highest code is returned.

Boxmaid wraps labels and tries other directions to fit the width, but some diagrams have a minimum. Without `-require-fit` you get the narrowest drawing and `fits` is false.

## What a drawing tells you

A clean `-strict` run means Boxmaid understood every statement. It is not a Mermaid validator: it accepts some things Mermaid rejects, and doesn't know all of Mermaid's syntax. Styling, links and accessibility text (`classDef`, `style`, `click`, `accTitle` and so on) may have no visible effect and are not reported. Pie, radar and Sankey charts are drawn as bars or lists.

Keep the Mermaid source next to the drawing. The drawing can't be turned back into a diagram.

## Other commands

- `boxmaid -md README.md` prints the document with its Mermaid blocks replaced by drawings. Blocks that can't be drawn stay as they were.
- `boxmaid -live diagram.mmd` prints a mermaid.live link that contains the source. Boxmaid doesn't open or send it, but anyone with the link can read the diagram.
- `boxmaid -list` prints the diagram headers that can be drawn.
- `-ascii` avoids Unicode box characters.

## Agent skill

[skills/boxmaid](https://github.com/rickthegreatest/boxmaid/tree/main/skills/boxmaid) teaches an agent when and how to run the command. In Claude Code:

```text
/plugin marketplace add rickthegreatest/boxmaid
/plugin install boxmaid@boxmaid
```

For other agents, copy that folder into their skills directory.

## Go

```go
pic, err := boxmaid.Render(src, boxmaid.Options{Width: 80})
var unsupported *boxmaid.UnsupportedError
switch {
case errors.As(err, &unsupported):
    return fmt.Errorf("can't draw %s; browser link: %s", unsupported.Kind, boxmaid.LiveURL(src))
case err != nil:
    return err
case pic.W > 80:
    return fmt.Errorf("the diagram needs %d columns", pic.W)
}
for _, s := range pic.Skipped {
    log.Printf("line %d not understood: %s", s.Line, s.Text)
}
fmt.Println(pic)
```

`ErrEmpty` and `ErrInvalidUTF8` work with `errors.Is`. Other messages are for people and may change.

## Rust

```rust
match boxmaid::render(src, &boxmaid::Options { width: 80, ascii: false }) {
    Ok(pic) => {
        for s in &pic.skipped {
            eprintln!("line {} not understood: {}", s.line, s.text);
        }
        println!("{pic}");
    }
    Err(boxmaid::Error::Unsupported(kind)) => {
        eprintln!("can't draw {kind}; browser link: {}", boxmaid::live_url(src));
    }
    Err(e) => eprintln!("{e}"),
}
```

## In both libraries

- A width of 0 means no limit. The libraries never look at the terminal.
- `Supported` / `supported` only looks at the header. Render the diagram to find out whether it can be drawn.
- `Picture` is a grid of cells, each with a role such as node, edge or label, so you can style it yourself. Measure text with `StringWidth` / `string_width`; byte lengths are wrong for Unicode.
- For interactive programs, use the [Bubble Tea module](https://github.com/rickthegreatest/boxmaid/tree/main/tui) or the crate's `ratatui` feature. Render again when the width changes.
