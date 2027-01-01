package renderer

import (
	"regexp"
	"strings"
)

// Entity relationship diagrams: entities are boxes with their attributes in
// aligned columns (type, name, keys, comment); relationships are edges
// labelled with their verb, with each end's cardinality written as 1, 0..1,
// 0..* or 1..* (crow's feet don't fit in a character cell). Identifying
// relationships (--) are solid, non-identifying ones (..) dotted.

var (
	// Each entity may carry a style class, as in CAR:::hot.
	erRel    = regexp.MustCompile(`^("[^"]+"|[\w\-.]+)(?::::[\w\-,]+)?\s*(\|o|\|\||\}o|\}\||o\||o\{|\|\{)(--|\.\.)(o\||\|\||o\{|\|\{|\|o|\}o|\}\|)\s*("[^"]+"|[\w\-.]+?)(?::::[\w\-,]+)?\s*:\s*(.*)$`)
	erWords  = regexp.MustCompile(`^("[^"]+"|[\w\-.]+)(?::::[\w\-,]+)?\s+(` + erWord + `)\s*(--|\.\.|\s(?:optionally\s+)?to\s)\s*(` + erWord + `)\s+("[^"]+"|[\w\-.]+?)(?::::[\w\-,]+)?\s*:\s*(.*)$`)
	erEntity = regexp.MustCompile(`^("[^"]+"|[\w\-.]+)(?:\[("?)([^\]]*?)("?)\])?(?::::[\w\-,]+)?\s*(\{)?\s*$`)
	erAttr   = regexp.MustCompile(`^(\S+)\s+(\S+)(?:\s+((?:PK|FK|UK)(?:\s*,\s*(?:PK|FK|UK))*))?(?:\s+"([^"]*)")?\s*$`)
)

// erWord is a cardinality written in words.
const erWord = `zero or one|one or zero|zero or more|zero or many|many\(0\)|0\+|one or more|one or many|many\(1\)|1\+|only one|1`

func erCardinality(tok string) string {
	switch tok {
	case "||", "only one", "1":
		return "1"
	case "|o", "o|", "zero or one", "one or zero":
		return "0..1"
	case "}o", "o{", "zero or more", "zero or many", "many(0)", "0+":
		return "0..*"
	case "}|", "|{", "one or more", "one or many", "many(1)", "1+":
		return "1..*"
	}
	return ""
}

func parseER(_, rest string, sk *skips) (*graph, string, error) {
	g := newGraph("TB")
	attrs := map[string][][4]string{}
	stack := []*cluster{g.root}
	entity := func(id string) *node {
		id = strings.Trim(id, `"`)
		n := g.node(id, stack[len(stack)-1])
		n.defined = true
		return n
	}
	open := ""
	for i, raw := range strings.Split(rest, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		if open != "" {
			if line == "}" {
				open = ""
				continue
			}
			if m := erAttr.FindStringSubmatch(line); m != nil {
				attrs[open] = append(attrs[open], [4]string{m[1], m[2], strings.ReplaceAll(m[3], " ", ""), m[4]})
			} else {
				sk.add(i, line)
			}
			continue
		}
		if strings.HasPrefix(line, "direction ") {
			d := dirOf(strings.TrimSpace(strings.TrimPrefix(line, "direction ")))
			if c := stack[len(stack)-1]; c != g.root {
				c.dir = d
			} else {
				g.dir = d
			}
			continue
		}
		if strings.HasPrefix(line, "subgraph ") {
			id, title := subgraphHead(strings.TrimPrefix(line, "subgraph "))
			stack = append(stack, g.addCluster(id, title, stack[len(stack)-1]))
			continue
		}
		if line == "end" && len(stack) > 1 {
			stack = stack[:len(stack)-1]
			continue
		}
		m := erRel.FindStringSubmatch(line)
		if m == nil {
			m = erWords.FindStringSubmatch(line)
		}
		if m != nil {
			from, to := entity(m[1]), entity(m[5])
			e := &edge{from: from.id, to: to.id, fromLabel: erCardinality(m[2]), toLabel: erCardinality(m[4])}
			if m[3] == ".." || strings.Contains(m[3], "optionally") {
				e.style = lineDotted
			}
			e.label = label(strings.Trim(m[6], `"`))
			g.edges = append(g.edges, e)
			continue
		}
		if m := erEntity.FindStringSubmatch(line); m != nil {
			n := entity(m[1])
			if m[3] != "" {
				n.label = []string{m[3]}
			}
			if m[5] == "{" {
				open = n.id
			}
			continue
		}
		if !strings.HasPrefix(line, "class ") { // styling, like classDef
			sk.add(i, line)
		}
	}
	for id, rows := range attrs {
		n := g.nodes[id]
		if n == nil {
			continue
		}
		var cols [4]int
		for _, r := range rows {
			for i := range r {
				cols[i] = max(cols[i], width(r[i]))
			}
		}
		var lines []string
		for _, r := range rows {
			l := padRight(r[0], cols[0]) + "  " + padRight(r[1], cols[1])
			if cols[2] > 0 {
				l += "  " + padRight(r[2], cols[2])
			}
			if r[3] != "" {
				l += "  " + r[3]
			}
			lines = append(lines, strings.TrimRight(l, " "))
		}
		n.sections = [][]string{lines}
	}
	g.finish()
	if len(g.nodes) == 0 {
		return nil, "", ErrEmpty
	}
	return g, "", nil
}

func padRight(s string, w int) string {
	if n := w - width(s); n > 0 {
		return s + strings.Repeat(" ", n)
	}
	return s
}
