//! Entity relationship diagrams: entities are boxes with their attributes
//! in aligned columns (type, name, keys, comment); relationships are edges
//! labelled with their verb, with each end's cardinality written as 1,
//! 0..1, 0..* or 1..* (crow's feet don't fit in a character cell).
//! Identifying relationships (--) are solid, non-identifying ones (..)
//! dotted.

use std::collections::HashMap;

use crate::flowchart::subgraph_head;
use crate::graph::{dir_of, Edge, Graph, LineStyle, ROOT};
use crate::layout::fit_graph;
use crate::re::{group, lazy_re};
use crate::skips::Skips;
use crate::text::{label, pad_right, width};
use crate::{Drawn, Error, Options};

/// A cardinality written in words.
macro_rules! er_word {
    () => {
        r"zero or one|one or zero|zero or more|zero or many|many\(0\)|0\+|one or more|one or many|many\(1\)|1\+|only one|1"
    };
}

// Each entity may carry a style class, as in CAR:::hot.
lazy_re!(
    ER_REL,
    r#"^("[^"]+"|[\w\-.]+)(?::::[\w\-,]+)?\s*(\|o|\|\||\}o|\}\||o\||o\{|\|\{)(--|\.\.)(o\||\|\||o\{|\|\{|\|o|\}o|\}\|)\s*("[^"]+"|[\w\-.]+?)(?::::[\w\-,]+)?\s*:\s*(.*)$"#
);
lazy_re!(
    ER_WORDS,
    concat!(
        r#"^("[^"]+"|[\w\-.]+)(?::::[\w\-,]+)?\s+("#,
        er_word!(),
        r")\s*(--|\.\.|\s(?:optionally\s+)?to\s)\s*(",
        er_word!(),
        r#")\s+("[^"]+"|[\w\-.]+?)(?::::[\w\-,]+)?\s*:\s*(.*)$"#
    )
);
lazy_re!(ER_ENTITY, r#"^("[^"]+"|[\w\-.]+)(?:\[("?)([^\]]*?)("?)\])?(?::::[\w\-,]+)?\s*(\{)?\s*$"#);
lazy_re!(ER_ATTR, r#"^(\S+)\s+(\S+)(?:\s+((?:PK|FK|UK)(?:\s*,\s*(?:PK|FK|UK))*))?(?:\s+"([^"]*)")?\s*$"#);

fn cardinality(tok: &str) -> String {
    match tok {
        "||" | "only one" | "1" => "1",
        "|o" | "o|" | "zero or one" | "one or zero" => "0..1",
        "}o" | "o{" | "zero or more" | "zero or many" | "many(0)" | "0+" => "0..*",
        "}|" | "|{" | "one or more" | "one or many" | "many(1)" | "1+" => "1..*",
        _ => "",
    }
    .to_string()
}

pub(crate) fn render(_body: &str, rest: &str, opt: &Options, sk: &mut Skips) -> Drawn {
    let g = parse_er(rest, sk)?;
    Ok((fit_graph(&g, opt), String::new()))
}

fn entity(g: &mut Graph, id: &str, c: usize) -> String {
    let id = id.trim_matches('"');
    let n = g.node(id, c);
    n.defined = true;
    n.id.clone()
}

fn parse_er(rest: &str, sk: &mut Skips) -> Result<Graph, Error> {
    let mut g = Graph::new("TB");
    let mut attrs: HashMap<String, Vec<[String; 4]>> = HashMap::new();
    let mut open = String::new();
    let mut stack = vec![ROOT];
    for (i, raw) in rest.split('\n').enumerate() {
        let line = raw.trim();
        if line.is_empty() {
            continue;
        }
        if !open.is_empty() {
            if line == "}" {
                open.clear();
                continue;
            }
            if let Some(m) = ER_ATTR.captures(line) {
                let row = [m[1].to_string(), m[2].to_string(), group(&m, 3).replace(' ', ""), group(&m, 4).to_string()];
                attrs.entry(open.clone()).or_default().push(row);
            } else {
                sk.add(i, line);
            }
            continue;
        }
        let cur = *stack.last().unwrap();
        if let Some(d) = line.strip_prefix("direction ") {
            if cur == ROOT {
                g.dir = dir_of(d.trim());
            } else {
                g.cl[cur].dir = dir_of(d.trim());
            }
            continue;
        }
        if let Some(head) = line.strip_prefix("subgraph ") {
            let (id, title) = subgraph_head(head);
            stack.push(g.add_cluster(&id, &title, cur));
            continue;
        }
        if line == "end" && stack.len() > 1 {
            stack.pop();
            continue;
        }
        if let Some(m) = ER_REL.captures(line).or_else(|| ER_WORDS.captures(line)) {
            let from = entity(&mut g, &m[1], cur);
            let to = entity(&mut g, &m[5], cur);
            let mut e = Edge { from, to, from_label: cardinality(&m[2]), to_label: cardinality(&m[4]), ..Default::default() };
            if &m[3] == ".." || m[3].contains("optionally") {
                e.style = LineStyle::Dotted;
            }
            e.label = label(m[6].trim_matches('"'));
            g.edges.push(e);
            continue;
        }
        if let Some(m) = ER_ENTITY.captures(line) {
            let id = entity(&mut g, &m[1], cur);
            if !group(&m, 3).is_empty() {
                g.nodes.get_mut(&id).unwrap().label = vec![m[3].to_string()];
            }
            if group(&m, 5) == "{" {
                open = id;
            }
            continue;
        }
        // "class A b" is styling, like classDef.
        if !line.starts_with("class ") {
            sk.add(i, line);
        }
    }
    for (id, rows) in &attrs {
        let Some(n) = g.nodes.get_mut(id) else { continue };
        let mut cols = [0i64; 4];
        for r in rows {
            for i in 0..4 {
                cols[i] = cols[i].max(width(&r[i]));
            }
        }
        let mut lines = vec![];
        for r in rows {
            let mut l = format!("{}  {}", pad_right(&r[0], cols[0]), pad_right(&r[1], cols[1]));
            if cols[2] > 0 {
                l += &format!("  {}", pad_right(&r[2], cols[2]));
            }
            if !r[3].is_empty() {
                l += &format!("  {}", r[3]);
            }
            lines.push(l.trim_end_matches(' ').to_string());
        }
        n.sections = vec![lines];
    }
    g.finish();
    if g.nodes.is_empty() {
        return Err(Error::Empty);
    }
    Ok(g)
}
