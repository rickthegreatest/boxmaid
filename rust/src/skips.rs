//! Collects the statements a parser could not use, so that callers can tell
//! a complete drawing from a partial one.

use crate::graph::Graph;
use crate::Skipped;

/// Parsers report statements by index into the lines they were given;
/// `lines` and `offset` turn that into a line of the original source.
pub(crate) struct Skips {
    /// Source line of each body line.
    pub lines: Vec<usize>,
    /// Body index of the parser's first line.
    pub offset: usize,
    /// Front matter and directives.
    pub config: String,
    list: Vec<Skipped>,
}

impl Skips {
    pub fn new(lines: Vec<usize>, offset: usize, config: String) -> Skips {
        Skips { lines, offset, config, list: vec![] }
    }

    pub fn add(&mut self, i: usize, text: &str) {
        let text = text.trim();
        if text.is_empty() || presentational(text) {
            return;
        }
        let line = self.lines.get(i + self.offset).copied().unwrap_or(0);
        self.list.push(Skipped { line, text: text.to_string() });
    }

    /// The list in source order. Parsers add some entries late, once every
    /// name in the diagram is known.
    pub fn sorted(mut self) -> Vec<Skipped> {
        self.list.sort_by_key(|s| s.line);
        self.list
    }

    /// Reports the edges that name something the diagram never defines: the
    /// layout leaves them out.
    pub fn dangling(&mut self, g: &Graph, refs: &[Reference]) {
        let known = |id: &str| g.nodes.contains_key(id) || g.clusters.contains_key(id);
        for r in refs {
            if !known(&r.from) || !known(&r.to) {
                self.add(r.i, &r.text);
            }
        }
    }
}

/// An edge whose ends can only be checked at the end of a parse.
pub(crate) struct Reference {
    pub i: usize,
    pub text: String,
    pub from: String,
    pub to: String,
}

/// Styling, links and accessibility text have no effect in any diagram that
/// doesn't read them, so they aren't worth reporting.
fn presentational(text: &str) -> bool {
    let word = text.split([' ', ':']).next().unwrap_or(text);
    matches!(word, "accTitle" | "accDescr" | "classDef" | "style" | "linkStyle" | "click")
}
