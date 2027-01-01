// Command boxmaid renders Mermaid as terminal text. Run boxmaid -help for usage.
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"sort"
	"strings"
	"syscall"
	"unicode/utf8"

	"github.com/rickthegreatest/boxmaid"
)

// Overridden by release builds with -ldflags '-X main.version=…'.
var version = "0.2.0"

type terminal struct {
	input, output bool
	width         int
	noColor       bool
}

func main() {
	// Let writes return EPIPE so early-closing consumers are handled by run,
	// rather than the Go runtime terminating stdout writes with SIGPIPE.
	signal.Ignore(syscall.SIGPIPE)
	t := terminal{isTerminal(os.Stdin), isTerminal(os.Stdout), terminalWidth(os.Stdout), os.Getenv("NO_COLOR") != ""}
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr, t))
}

func usage() string {
	return `Usage: boxmaid [flags] [file ...]

Draw Mermaid diagrams as text. Reads stdin when no file is given, or for "-".
Flags can go before or after files. After "--", every argument is a file.

Drawing:
  -w N           fit N columns; 0 uses the terminal width, or no limit when piped
  -ascii         draw with ASCII characters only
  -color MODE    auto, always or never (default auto)
  -theme NAME    ` + strings.Join(themeNames(), ", ") + ` (default default)

Checking:
  -json          print one JSON object per file, errors included
  -strict        exit 4 without drawing if any statement was not understood
  -require-fit   exit 3 without drawing if the diagram is wider than the budget

Other output:
  -md            replace fenced mermaid blocks in Markdown with drawings
  -live          print a mermaid.live URL; nothing is opened or sent
  -list          list the diagram headers that can be drawn
  -version       print the version
  -help          show this help

Examples:
  boxmaid -w 80 diagram.mmd
  boxmaid diagram.mmd -json -strict -w 100
  echo 'flowchart LR; A --> B' | boxmaid
  boxmaid -md README.md

Diagnostics go to stderr as "boxmaid: FILE:LINE: not understood: STATEMENT",
or into the JSON object with -json.

Exit codes: 0 drawn, 1 cannot be drawn, 2 bad flags or input, 3 too wide
(-require-fit), 4 not fully understood (-strict). With several files, the
highest applies.
`
}

// report is what -json prints for one input. Every key is always present.
type report struct {
	Input   string    `json:"input"`
	OK      bool      `json:"ok"`
	Kind    string    `json:"kind"`
	Title   string    `json:"title"`
	Width   int       `json:"width"`
	Height  int       `json:"height"`
	Fits    bool      `json:"fits"`
	Skipped []skipped `json:"skipped"`
	Text    string    `json:"text"`
	Error   *failure  `json:"error"`
}

type skipped struct {
	Line int    `json:"line"`
	Text string `json:"text"`
}

type failure struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	status  int
}

func (r report) String() string {
	var b strings.Builder
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(r) // strings, numbers and booleans always encode
	return b.String()
}

// failureOf gives a rendering error its -json code.
func failureOf(err error) *failure {
	var unsupported *boxmaid.UnsupportedError
	switch {
	case errors.Is(err, boxmaid.ErrEmpty):
		return &failure{"empty", err.Error(), 1}
	case errors.As(err, &unsupported):
		return &failure{"unsupported", err.Error() + "; -list shows the headers that can", 1}
	}
	return &failure{"parse", err.Error(), 1}
}

// parseArgs reads flags before, between and after files, up to a "--".
func parseArgs(fs *flag.FlagSet, args []string) ([]string, error) {
	var files []string
	for len(args) > 0 {
		if err := fs.Parse(args); err != nil {
			return nil, err
		}
		rest := fs.Args()
		if n := len(args) - len(rest); n > 0 && args[n-1] == "--" {
			return append(files, rest...), nil
		}
		if len(rest) == 0 {
			break
		}
		files, args = append(files, rest[0]), rest[1:]
	}
	return files, nil
}

// run keeps process exits and terminal discovery outside the command logic.
func run(args []string, stdin io.Reader, stdout, stderr io.Writer, term terminal) int {
	fs := flag.NewFlagSet("boxmaid", flag.ContinueOnError)
	fs.SetOutput(io.Discard) // errors and help are printed below
	width := fs.Int("w", 0, "")
	ascii := fs.Bool("ascii", false, "")
	colorMode := fs.String("color", "auto", "")
	themeName := fs.String("theme", "default", "")
	md := fs.Bool("md", false, "")
	live := fs.Bool("live", false, "")
	list := fs.Bool("list", false, "")
	showVersion := fs.Bool("version", false, "")
	requireFit := fs.Bool("require-fit", false, "")
	strict := fs.Bool("strict", false, "")
	asJSON := fs.Bool("json", false, "")
	usageError := func(format string, a ...any) int {
		fmt.Fprintf(stderr, "boxmaid: "+format+"; see boxmaid -help\n", a...)
		return 2
	}
	write := func(s string) int {
		if _, err := io.WriteString(stdout, s); err != nil {
			if errors.Is(err, syscall.EPIPE) {
				return 0 // A downstream reader closing early is normal in pipelines.
			}
			fmt.Fprintln(stderr, "boxmaid:", err)
			return 1
		}
		return 0
	}
	inputs, err := parseArgs(fs, args)
	if errors.Is(err, flag.ErrHelp) {
		return write(usage())
	}
	if err != nil {
		return usageError("%v", err)
	}
	if *width < 0 {
		return usageError("-w must be non-negative")
	}
	if *colorMode != "auto" && *colorMode != "always" && *colorMode != "never" {
		return usageError("unknown colour mode %q; use auto, always or never", *colorMode)
	}
	theme, ok := boxmaid.Themes[*themeName]
	if !ok {
		return usageError("unknown theme %q; use %s", *themeName, strings.Join(themeNames(), ", "))
	}
	if *md && *live || (*md || *live) && (*requireFit || *strict || *asJSON) {
		return usageError("-md and -live cannot be combined with each other or with -json, -strict or -require-fit")
	}
	if *list {
		return write(strings.Join(boxmaid.Kinds(), "\n") + "\n")
	}
	if *showVersion {
		return write("boxmaid " + version + "\n")
	}
	if *width == 0 && term.output {
		*width = term.width
	}
	if *requireFit && *width <= 0 {
		return usageError("-require-fit needs -w or a terminal with a known width")
	}
	if len(inputs) == 0 {
		if term.input {
			return usageError("provide a file or pipe Mermaid source")
		}
		inputs = []string{"-"}
	}
	color := *colorMode == "always" || *colorMode == "auto" && term.output && !term.noColor && !*asJSON
	opt := boxmaid.Options{Width: *width, ASCII: *ascii}
	status := 0
	for _, input := range inputs {
		r := report{Input: input, Skipped: []skipped{}}
		output := ""
		src, err := read(input, stdin)
		switch {
		case err != nil:
			r.Error = &failure{"input", err.Error(), 2}
		case *live:
			output = boxmaid.LiveURL(src) + "\n"
		case *md:
			output = boxmaid.ReplaceMermaid(src, opt)
		default:
			p, err := boxmaid.Render(src, opt)
			if err != nil {
				r.Error = failureOf(err)
				break
			}
			r.Kind, r.Title, r.Width, r.Height = p.Kind, p.Title, p.W, p.H
			r.Fits = opt.Width == 0 || p.W <= opt.Width
			for _, s := range p.Skipped {
				r.Skipped = append(r.Skipped, skipped(s))
				if !*asJSON {
					fmt.Fprintf(stderr, "boxmaid: %s:%d: not understood: %s\n", input, s.Line, s.Text)
				}
			}
			tooWide := fmt.Sprintf("diagram is %d columns; budget is %d", p.W, opt.Width)
			switch {
			case *strict && len(p.Skipped) > 0:
				r.Error = &failure{"skipped", fmt.Sprintf("statements not understood: %d", len(p.Skipped)), 4}
			case *requireFit && !r.Fits:
				r.Error = &failure{"too_wide", tooWide, 3}
			default:
				if !r.Fits && !*asJSON {
					fmt.Fprintf(stderr, "boxmaid: %s: %s\n", input, tooWide)
				}
				r.Text = p.String()
				if color {
					r.Text = p.ANSI(theme)
				}
				if p.Title != "" {
					output = p.Title + "\n\n"
				}
				output += r.Text + "\n"
			}
		}
		r.OK = r.Error == nil
		if r.Error != nil {
			status = max(status, r.Error.status)
			if !*asJSON {
				fmt.Fprintf(stderr, "boxmaid: %s: %s\n", input, r.Error.Message)
			}
		}
		if *asJSON {
			output = r.String()
		}
		// Stop on write failure, including a closed pipe, rather than reading more inputs.
		if _, err := io.WriteString(stdout, output); err != nil {
			if errors.Is(err, syscall.EPIPE) {
				return status
			}
			fmt.Fprintln(stderr, "boxmaid:", err)
			return max(status, 1)
		}
	}
	return status
}

func read(name string, stdin io.Reader) (string, error) {
	var b []byte
	var err error
	if name == "-" {
		b, err = io.ReadAll(stdin)
	} else {
		b, err = os.ReadFile(name)
	}
	if err != nil {
		return "", err
	}
	if !utf8.Valid(b) {
		return "", errors.New("input is not valid UTF-8")
	}
	return string(b), nil
}

func themeNames() []string {
	var out []string
	for n := range boxmaid.Themes {
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}
