//! Command-line adapter for the boxmaid rendering library.

use std::io::{self, IsTerminal, Read, Write};
use std::process::{Command, Stdio};

use boxmaid::{Error, Options, Picture, Theme};

#[derive(Default)]
struct Flags {
    width: usize,
    ascii: bool,
    color: String,
    theme: String,
    md: bool,
    live: bool,
    list: bool,
    version: bool,
    help: bool,
    require_fit: bool,
    strict: bool,
    json: bool,
    inputs: Vec<String>,
}

fn usage() -> String {
    format!(
        r#"Usage: boxmaid [flags] [file ...]

Draw Mermaid diagrams as text. Reads stdin when no file is given, or for "-".
Flags can go before or after files. After "--", every argument is a file.

Drawing:
  -w N           fit N columns; 0 uses the terminal width, or no limit when piped
  -ascii         draw with ASCII characters only
  -color MODE    auto, always or never (default auto)
  -theme NAME    {} (default default)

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
"#,
        Theme::names().join(", ")
    )
}

fn boolean(value: Option<&str>, name: &str) -> Result<bool, String> {
    match value {
        None | Some("1" | "t" | "T" | "true" | "TRUE" | "True") => Ok(true),
        Some("0" | "f" | "F" | "false" | "FALSE" | "False") => Ok(false),
        Some(v) => Err(format!("invalid boolean value {v:?} for -{name}")),
    }
}

// Flags go before, between and after files, up to a "--". Like Go's flag
// package, --name and -name=value work too.
fn parse_flags(mut args: impl Iterator<Item = String>) -> Result<Flags, String> {
    let mut f = Flags { color: "auto".into(), theme: "default".into(), ..Default::default() };
    while let Some(a) = args.next() {
        if a == "--" {
            break;
        }
        if a == "-" || !a.starts_with('-') {
            f.inputs.push(a);
            continue;
        }
        let name = a.strip_prefix("--").or_else(|| a.strip_prefix('-')).unwrap_or(&a);
        let (name, value) = name.split_once('=').map_or((name, None), |(n, v)| (n, Some(v)));
        match name {
            "ascii" => f.ascii = boolean(value, name)?,
            "md" => f.md = boolean(value, name)?,
            "live" => f.live = boolean(value, name)?,
            "list" => f.list = boolean(value, name)?,
            "version" => f.version = boolean(value, name)?,
            "require-fit" => f.require_fit = boolean(value, name)?,
            "strict" => f.strict = boolean(value, name)?,
            "json" => f.json = boolean(value, name)?,
            "h" | "help" => {
                f.help = true;
                return Ok(f);
            }
            "w" | "color" | "theme" => {
                let value = value.map(str::to_string).or_else(|| args.next()).ok_or_else(|| format!("flag needs an argument: -{name}"))?;
                match name {
                    "w" => f.width = value.parse().map_err(|_| "-w must be a non-negative integer".to_string())?,
                    "color" => f.color = value,
                    "theme" => f.theme = value,
                    _ => unreachable!(),
                }
            }
            _ => return Err(format!("flag provided but not defined: -{name}")),
        }
    }
    f.inputs.extend(args);
    Ok(f)
}

fn validate(f: &Flags) -> Result<Theme, String> {
    if !matches!(f.color.as_str(), "auto" | "always" | "never") {
        return Err(format!("unknown colour mode {:?}; use auto, always or never", f.color));
    }
    if f.md && f.live || (f.md || f.live) && (f.require_fit || f.strict || f.json) {
        return Err("-md and -live cannot be combined with each other or with -json, -strict or -require-fit".into());
    }
    Theme::by_name(&f.theme).ok_or_else(|| format!("unknown theme {:?}; use {}", f.theme, Theme::names().join(", ")))
}

/// Prefer COLUMNS; stty is optional and a missing utility falls back to 100.
fn terminal_width() -> usize {
    if let Some(n) = std::env::var("COLUMNS").ok().and_then(|c| c.trim().parse().ok()).filter(|&n| n > 0) {
        return n;
    }
    let tty = std::fs::File::open("/dev/tty").map(Stdio::from).unwrap_or_else(|_| Stdio::inherit());
    if let Ok(out) = Command::new("stty").arg("size").stdin(tty).stderr(Stdio::null()).output() {
        if let Some(n) = String::from_utf8_lossy(&out.stdout).split_whitespace().nth(1).and_then(|c| c.parse().ok()).filter(|&n: &usize| n > 0) {
            return n;
        }
    }
    100
}

fn read(name: &str) -> io::Result<String> {
    let mut bytes = vec![];
    if name == "-" {
        io::stdin().read_to_end(&mut bytes)?;
    } else {
        bytes = std::fs::read(name)?;
    }
    String::from_utf8(bytes).map_err(|_| io::Error::new(io::ErrorKind::InvalidData, "input is not valid UTF-8"))
}

fn usage_error(message: &str) -> i32 {
    eprintln!("boxmaid: {message}; see boxmaid -help");
    2
}

/// What -json prints for one input. Every key is always present.
#[derive(Default)]
struct Report<'a> {
    input: &'a str,
    picture: Picture,
    fits: bool,
    text: String,
    error: Option<Failure>,
}

struct Failure {
    code: &'static str,
    message: String,
    status: i32,
}

/// Gives a rendering error its -json code.
fn failure_of(e: &Error) -> Failure {
    let (code, hint) = match e {
        Error::Empty => ("empty", ""),
        Error::Unsupported(_) => ("unsupported", "; -list shows the headers that can"),
        Error::Parse(_) => ("parse", ""),
    };
    Failure { code, message: format!("{e}{hint}"), status: 1 }
}

impl Report<'_> {
    fn json(&self) -> String {
        let p = &self.picture;
        let skipped: Vec<String> = p.skipped.iter().map(|s| format!(r#"{{"line":{},"text":{}}}"#, s.line, quote(&s.text))).collect();
        let error = match &self.error {
            Some(e) => format!(r#"{{"code":{},"message":{}}}"#, quote(e.code), quote(&e.message)),
            None => "null".into(),
        };
        format!(
            r#"{{"input":{},"ok":{},"kind":{},"title":{},"width":{},"height":{},"fits":{},"skipped":[{}],"text":{},"error":{error}}}"#,
            quote(self.input),
            self.error.is_none(),
            quote(&p.kind),
            quote(&p.title),
            p.w,
            p.h,
            self.fits,
            skipped.join(","),
            quote(&self.text),
        ) + "\n"
    }
}

/// A JSON string, escaped exactly like Go's encoding/json.
fn quote(s: &str) -> String {
    let mut out = String::from('"');
    for c in s.chars() {
        match c {
            '"' => out.push_str("\\\""),
            '\\' => out.push_str("\\\\"),
            '\n' => out.push_str("\\n"),
            '\r' => out.push_str("\\r"),
            '\t' => out.push_str("\\t"),
            '\u{8}' => out.push_str("\\b"),
            '\u{c}' => out.push_str("\\f"),
            '\0'..='\u{1f}' | '\u{2028}' | '\u{2029}' => out.push_str(&format!("\\u{:04x}", c as u32)),
            _ => out.push(c),
        }
    }
    out.push('"');
    out
}

fn run(mut f: Flags, theme: Theme, out: &mut impl Write) -> io::Result<i32> {
    if f.help {
        write!(out, "{}", usage())?;
        return Ok(0);
    }
    if f.list {
        writeln!(out, "{}", boxmaid::kinds().join("\n"))?;
        return Ok(0);
    }
    if f.version {
        writeln!(out, "boxmaid {}", env!("CARGO_PKG_VERSION"))?;
        return Ok(0);
    }
    let tty = io::stdout().is_terminal();
    if f.width == 0 && tty {
        f.width = terminal_width();
    }
    if f.require_fit && f.width == 0 {
        return Ok(usage_error("-require-fit needs -w or a terminal with a known width"));
    }
    if f.inputs.is_empty() {
        if io::stdin().is_terminal() {
            return Ok(usage_error("provide a file or pipe Mermaid source"));
        }
        f.inputs.push("-".into());
    }
    let color = f.color == "always" || (f.color == "auto" && tty && !f.json && std::env::var("NO_COLOR").unwrap_or_default().is_empty());
    let opt = Options { width: f.width, ascii: f.ascii };
    let mut status = 0;
    for input in &f.inputs {
        let mut r = Report { input, ..Default::default() };
        let mut output = String::new();
        match read(input) {
            Err(e) => r.error = Some(Failure { code: "input", message: e.to_string(), status: 2 }),
            Ok(src) if f.live => output = format!("{}\n", boxmaid::live_url(&src)),
            Ok(src) if f.md => output = boxmaid::replace_mermaid(&src, &opt),
            Ok(src) => match boxmaid::render(&src, &opt) {
                Err(e) => r.error = Some(failure_of(&e)),
                Ok(p) => {
                    let fits = opt.width == 0 || p.w <= opt.width;
                    if !f.json {
                        for s in &p.skipped {
                            eprintln!("boxmaid: {input}:{}: not understood: {}", s.line, s.text);
                        }
                    }
                    let too_wide = format!("diagram is {} columns; budget is {}", p.w, opt.width);
                    if f.strict && !p.skipped.is_empty() {
                        let message = format!("statements not understood: {}", p.skipped.len());
                        r.error = Some(Failure { code: "skipped", message, status: 4 });
                    } else if f.require_fit && !fits {
                        r.error = Some(Failure { code: "too_wide", message: too_wide, status: 3 });
                    } else {
                        if !fits && !f.json {
                            eprintln!("boxmaid: {input}: {too_wide}");
                        }
                        r.text = if color { p.ansi(&theme) } else { p.to_string() };
                        let title = if p.title.is_empty() { String::new() } else { format!("{}\n\n", p.title) };
                        output = format!("{title}{}\n", r.text);
                    }
                    (r.fits, r.picture) = (fits, p);
                }
            },
        }
        if let Some(e) = &r.error {
            status = status.max(e.status);
            if !f.json {
                eprintln!("boxmaid: {input}: {}", e.message);
            }
        }
        if f.json {
            output = r.json();
        }
        out.write_all(output.as_bytes())?;
    }
    Ok(status)
}

fn main() {
    let flags = parse_flags(std::env::args().skip(1)).and_then(|f| if f.help { Ok((f, Theme::default())) } else { validate(&f).map(|t| (f, t)) });
    let (f, theme) = match flags {
        Ok(f) => f,
        Err(e) => std::process::exit(usage_error(&e)),
    };
    let status = match run(f, theme, &mut io::stdout().lock()) {
        Ok(status) => status,
        Err(e) if e.kind() == io::ErrorKind::BrokenPipe => 0,
        Err(e) => {
            eprintln!("boxmaid: {e}");
            1
        }
    };
    std::process::exit(status);
}
