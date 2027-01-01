// Package renderer implements Mermaid parsing, layout, and terminal drawing.
// Applications use the public boxmaid package rather than importing this one.
package renderer

import (
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"
)

// Options shape the drawing.
type Options struct {
	// Width is the room available, in columns. Render picks the layout
	// that fits: it wraps labels tighter and turns a wide left-to-right
	// flowchart top to bottom. 0 means unlimited. If nothing fits, Render
	// returns the narrowest attempt; compare Picture.W with Width.
	Width int
	// ASCII draws with plain ASCII characters only.
	ASCII bool
}

// Role says what a cell is part of, for colouring.
type Role uint8

const (
	RoleNone         Role = iota
	RoleTitle             // the diagram's title
	RoleNode              // a node's border
	RoleNodeText          // the text inside a node
	RoleDecision          // a decision (rhombus) node's border
	RoleStart             // start and end markers, fork bars
	RoleEdge              // a connecting line
	RoleArrow             // an arrowhead
	RoleEdgeLabel         // text on a line
	RoleCluster           // a subgraph's, namespace's or boundary's frame
	RoleClusterTitle      // its title
	RoleNote              // a note's border and text
	RoleActor             // a sequence participant's box
	RoleLifeline          // a sequence participant's lifeline
	RoleBlock             // a sequence loop/alt/opt frame
	RoleBlockTitle        // its label
	RoleBar               // a bar or point of a chart
	RoleMuted             // secondary text (descriptions, values, axes)
	RoleAccent            // highlighted text (active tasks, critical paths)
	RoleWarn              // warnings (critical tasks, low scores)
	RoleGood              // good things (done tasks, high scores)
)

// Cell is one character cell of a Picture. A wide character occupies its
// cell and the next, whose S is empty.
type Cell struct {
	S     string
	Role  Role
	Color string // "#rrggbb" from the diagram's own styling (classDef, style), or ""
	Bold  bool
	wide  bool // continuation of a wide character
}

// IsContinuation reports the second cell of a wide grapheme for the public adapter.
func (c Cell) IsContinuation() bool { return c.wide }

// Picture is a drawn diagram.
type Picture struct {
	Kind  string // flowchart, sequence, class, state, er, gantt, …
	Title string
	W, H  int
	Cells [][]Cell
	// Skipped lists the statements that were not drawn, in source order.
	Skipped []Skipped
	canvas  *canvas
	x, y    int
}

// CellAt resolves a cell from the selected canvas or a materialized picture.
// x and y must be inside W and H. Keeping the canvas view defers cell-grid
// allocation until a caller actually needs it, after width fitting completes.
func (p *Picture) CellAt(x, y int) Cell {
	if p.Cells != nil {
		return p.Cells[y][x]
	}
	c := &p.canvas.cells[p.y+y][p.x+x]
	return Cell{S: p.canvas.resolve(c), Role: c.role, Color: c.color, Bold: c.bold, wide: c.wide}
}

// materialize is needed by text output and the git graph's in-place reversal.
// The public adapter instead writes directly from CellAt into its own grid.
func (p *Picture) materialize() {
	if p.Cells != nil || p.canvas == nil {
		return
	}
	rows := make([][]Cell, p.H)
	cells := make([]Cell, p.W*p.H)
	for y := range rows {
		rows[y] = cells[y*p.W : (y+1)*p.W : (y+1)*p.W]
		for x := range rows[y] {
			rows[y][x] = p.CellAt(x, y)
		}
	}
	p.Cells, p.canvas = rows, nil
}

// UnsupportedError is returned for kinds of diagram that aren't drawn.
type UnsupportedError struct{ Kind string }

func (e *UnsupportedError) Error() string {
	return fmt.Sprintf("%s diagrams can't be drawn in a terminal", e.Kind)
}

// ErrEmpty is returned for a diagram with nothing in it.
var ErrEmpty = errors.New("the diagram is empty")

// ErrInvalidUTF8 is returned when Mermaid source contains malformed UTF-8.
// Rust's &str input enforces the same encoding constraint in its type system.
var ErrInvalidUTF8 = errors.New("source is not valid UTF-8")

// renderer draws one kind of diagram. body is the whole source (front
// matter removed), rest what follows the header line. It returns the
// picture and a title found in the source, and reports what it skips to sk.
type renderer func(body, rest string, opt Options, sk *skips) (*Picture, string, error)

// kinds maps a diagram's header word to its renderer and the name of its
// kind.
var kinds = map[string]struct {
	name string
	draw renderer
}{}

func register(name string, draw renderer, headers ...string) {
	for _, h := range headers {
		kinds[h] = struct {
			name string
			draw renderer
		}{name, draw}
	}
}

func init() {
	graphKind := func(parse func(body, rest string, sk *skips) (*graph, string, error)) renderer {
		return func(body, rest string, opt Options, sk *skips) (*Picture, string, error) {
			var title string
			p, err := fitGraph(func() (*graph, error) {
				g, t, err := parse(body, rest, sk)
				title = t
				return g, err
			}, opt)
			return p, title, err
		}
	}
	register("flowchart", graphKind(func(body, _ string, sk *skips) (*graph, string, error) {
		sk.offset = 0 // it reads the header line too
		g, err := parseFlowchart(body, sk)
		return g, "", err
	}), "flowchart", "graph", "flowchart-elk")
	register("state", graphKind(func(_, rest string, sk *skips) (*graph, string, error) {
		g, err := parseState(rest, sk)
		return g, "", err
	}), "stateDiagram", "stateDiagram-v2")
	register("c4", graphKind(func(_, rest string, sk *skips) (*graph, string, error) { return parseC4(rest, sk) }),
		"C4Context", "C4Container", "C4Component", "C4Dynamic", "C4Deployment")
	register("sequence", func(_, rest string, opt Options, sk *skips) (*Picture, string, error) {
		return renderSequence(rest, opt, sk)
	}, "sequenceDiagram")
	register("class", graphKind(parseClass), "classDiagram", "classDiagram-v2")
	register("er", graphKind(parseER), "erDiagram")
	register("gantt", renderGantt, "gantt")
	register("journey", renderJourney, "journey")
	register("timeline", renderTimeline, "timeline")
	register("mindmap", renderMindmap, "mindmap")
	register("gitgraph", renderGitGraph, "gitGraph")
	register("quadrant", renderQuadrant, "quadrantChart")
	register("xychart", renderXYChart, "xychart-beta", "xychart")
	register("kanban", renderKanban, "kanban")
	register("packet", renderPacket, "packet-beta", "packet")
	register("sankey", renderSankey, "sankey-beta", "sankey")
	register("radar", renderRadar, "radar-beta", "radar")
	register("treemap", renderTreemap, "treemap-beta", "treemap")
	register("requirement", graphKind(parseRequirement), "requirementDiagram")
	register("architecture", graphKind(parseArchitecture), "architecture-beta", "architecture")
	register("block", renderBlock, "block-beta", "block")
	register("pie", func(body, _ string, opt Options, sk *skips) (*Picture, string, error) {
		sk.offset = 0 // it reads the header line too
		return renderPie(body, opt, sk)
	}, "pie")
}

// Render parses and draws a diagram.
func Render(src string, opt Options) (*Picture, error) {
	if !utf8.ValidString(src) {
		return nil, ErrInvalidUTF8
	}
	body, title, lines := clean(src)
	body, lines = joinLabels(body, lines)
	header, rest, at := detect(body)
	if header == "" {
		return nil, ErrEmpty
	}
	k, ok := kinds[header]
	if !ok {
		return nil, &UnsupportedError{header}
	}
	sk := &skips{lines: lines, offset: at + 1, config: configOf(src)}
	p, t, err := k.draw(body, rest, opt, sk)
	skipped := sk.sorted()
	if err == ErrEmpty && len(skipped) > 0 {
		// The source has content; none of it could be drawn.
		return nil, fmt.Errorf("nothing to draw; line %d not understood: %s", skipped[0].Line, skipped[0].Text)
	}
	if err != nil {
		return nil, err
	}
	if title == "" {
		title = t
	}
	p.Kind, p.Title, p.Skipped = k.name, title, skipped
	return p, nil
}

// Kinds lists the diagram headers boxmaid draws ("flowchart",
// "sequenceDiagram", …), sorted.
func Kinds() []string {
	var out []string
	for h := range kinds {
		out = append(out, h)
	}
	sort.Strings(out)
	return out
}

// Supported reports whether src is a kind of diagram boxmaid draws.
func Supported(src string) bool {
	_, ok := kinds[Kind(src)]
	return ok
}

var (
	frontmatter = regexp.MustCompile(`(?s)\A\s*---\s*\n(.*?)\n\s*---\s*\n`)
	directive   = regexp.MustCompile(`(?s)%%\{.*?\}%%`)
	fmTitle     = regexp.MustCompile(`(?m)^\s*title\s*:\s*(.+?)\s*$`)
	accBlock    = regexp.MustCompile(`^accDescr\s*\{`)
)

// Clean drops front matter, %%{init}%% directives, %% comments and
// accDescr { … } blocks, and returns the front matter's title if it has one.
func Clean(src string) (body, title string) {
	body, title, _ = clean(src)
	return body, title
}

// clean also returns the source line, from 1, of each line of the body.
func clean(src string) (body, title string, nos []int) {
	src = strings.ReplaceAll(src, "\r\n", "\n")
	src = strings.ReplaceAll(src, "\t", "    ")
	line := 1
	if m := frontmatter.FindStringSubmatchIndex(src); m != nil {
		fm := src[m[2]:m[3]]
		if t := fmTitle.FindStringSubmatch(fm); t != nil {
			title = strings.Trim(t[1], `"'`)
		}
		line += strings.Count(src[:m[1]], "\n")
		src = src[m[1]:]
	}
	// A directive can span lines, and removing it joins what is around it.
	var b strings.Builder
	at := []int{line}
	blank := true // only spaces so far on the current line
	keep := func(s string) {
		b.WriteString(s)
		for i := 0; i < len(s); i++ {
			switch s[i] {
			case '\n':
				line++
				at = append(at, line)
				blank = true
			case ' ':
			default:
				blank = false
			}
		}
	}
	last := 0
	for _, m := range directive.FindAllStringIndex(src, -1) {
		keep(src[last:m[0]])
		line += strings.Count(src[m[0]:m[1]], "\n")
		if blank {
			at[len(at)-1] = line
		}
		last = m[1]
	}
	keep(src[last:])
	all := strings.Split(b.String(), "\n")
	var lines []string
	for i := 0; i < len(all); i++ {
		t := strings.TrimSpace(all[i])
		if strings.HasPrefix(t, "%%") {
			continue
		}
		if accBlock.MatchString(t) {
			if end := closingBrace(all, i); end >= 0 {
				i = end
				continue
			}
		}
		lines = append(lines, all[i])
		nos = append(nos, at[i])
	}
	return strings.Join(lines, "\n"), title, nos
}

// configOf is the front matter and directives of a source, for the few
// settings that change what a diagram says.
func configOf(src string) string {
	src = strings.ReplaceAll(src, "\r\n", "\n")
	return frontmatter.FindString(src) + strings.Join(directive.FindAllString(src, -1), "\n")
}

var (
	labelStart = regexp.MustCompile(`[\[({|>]\s*"[^"]*$`)
	labelEnd   = regexp.MustCompile(`^[^"]*"\s*[\])}|]`)
)

// joinLabels puts a quoted label that runs over several lines on one line,
// with <br> for its line breaks, since parsers read line by line. nos holds
// the source line of each line.
func joinLabels(body string, nos []int) (string, []int) {
	lines := strings.Split(body, "\n")
	var out []string
	var at []int
	for i := 0; i < len(lines); i++ {
		l, no := lines[i], nos[i]
		for strings.Count(l, `"`)%2 == 1 && labelStart.MatchString(l) {
			end := i + 1
			for end < len(lines) && !strings.Contains(lines[end], `"`) {
				end++
			}
			if end == len(lines) || !labelEnd.MatchString(lines[end]) {
				break // a stray quote, not a label
			}
			for ; i < end; i++ {
				l += "<br>" + strings.TrimSpace(lines[i+1])
			}
		}
		out, at = append(out, l), append(at, no)
	}
	return strings.Join(out, "\n"), at
}

// closingBrace is the first line from i on with a "}", or -1.
func closingBrace(lines []string, i int) int {
	for ; i < len(lines); i++ {
		if strings.Contains(lines[i], "}") {
			return i
		}
	}
	return -1
}

// detect is the diagram's header (its first word), the text after the
// header line, and that line's index.
func detect(body string) (kind, rest string, at int) {
	lines := strings.Split(body, "\n")
	for i, l := range lines {
		t := strings.TrimSpace(l)
		if t == "" {
			continue
		}
		kind = strings.TrimSuffix(strings.Fields(t)[0], ";")
		kind = strings.TrimSuffix(kind, ":")
		return kind, strings.Join(lines[i+1:], "\n"), i
	}
	return "", "", 0
}

// Kind is the diagram's header as its source names it ("flowchart",
// "sequenceDiagram", "gantt"…), or "" for an empty one.
func Kind(src string) string {
	body, _ := Clean(src)
	k, _, _ := detect(body)
	return k
}

// String is the picture as plain text, one line per row, without trailing
// spaces.
func (p *Picture) String() string {
	return strings.Join(p.Lines(), "\n")
}

// Lines is the picture as plain text lines.
func (p *Picture) Lines() []string {
	p.materialize()
	return PlainLines(p.Cells, func(c Cell) (string, bool) { return c.S, c.wide })
}

// PlainLines formats either the internal grid or the public API's cell grid.
// Sharing the formatter keeps wide-cell and trailing-space behavior identical.
func PlainLines[C any](cells [][]C, text func(C) (string, bool)) []string {
	out := make([]string, len(cells))
	for y, row := range cells {
		var b strings.Builder
		for _, c := range row {
			s, continuation := text(c)
			if !continuation {
				b.WriteString(s)
			}
		}
		out[y] = strings.TrimRight(b.String(), " ")
	}
	return out
}
