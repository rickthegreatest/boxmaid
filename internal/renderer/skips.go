package renderer

import (
	"sort"
	"strings"
)

// Skipped is a statement that was not drawn, or only partly.
type Skipped struct {
	Line int    // line in the source, from 1
	Text string // the statement as written, trimmed
}

// skips collects the statements a parser could not use. Parsers report them
// by index into the lines they were given; lines and offset turn that into a
// line of the original source.
type skips struct {
	lines  []int // source line of each body line
	offset int   // body index of the parser's first line
	config string
	list   []Skipped
}

func (s *skips) add(i int, text string) {
	text = strings.TrimSpace(text)
	if text == "" || presentational(text) {
		return
	}
	line := 0
	if i += s.offset; i < len(s.lines) {
		line = s.lines[i]
	}
	s.list = append(s.list, Skipped{line, text})
}

// sorted is the list in source order. Parsers add some entries late, once
// every name in the diagram is known.
func (s *skips) sorted() []Skipped {
	sort.SliceStable(s.list, func(i, j int) bool { return s.list[i].Line < s.list[j].Line })
	return s.list
}

// presentational statements carry styling, links or accessibility text. They
// have no effect in any diagram that doesn't read them, so they aren't worth
// reporting.
func presentational(text string) bool {
	word := text
	if i := strings.IndexAny(text, " :"); i >= 0 {
		word = text[:i]
	}
	switch word {
	case "accTitle", "accDescr", "classDef", "style", "linkStyle", "click":
		return true
	}
	return false
}

// reference is an edge whose ends can only be checked at the end of a parse.
type reference struct {
	i        int
	text     string
	from, to string
}

// dangling reports the edges that name something the diagram never defines:
// the layout leaves them out.
func (s *skips) dangling(g *graph, refs []reference) {
	known := func(id string) bool { return g.nodes[id] != nil || g.clusters[id] != nil }
	for _, r := range refs {
		if !known(r.from) || !known(r.to) {
			s.add(r.i, r.text)
		}
	}
}
