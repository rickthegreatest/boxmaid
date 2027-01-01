package main

import (
	"bytes"
	"encoding/json"
	"io"
	"strings"
	"syscall"
	"testing"
)

func TestCommandContract(t *testing.T) {
	for _, tc := range []struct {
		name            string
		args            []string
		term            terminal
		status          int
		out, diagnostic string
	}{
		{"stdin", nil, terminal{}, 0, "A", ""},
		{"help", []string{"-help"}, terminal{}, 0, "Usage:", ""},
		{"help after a file", []string{"-", "-help"}, terminal{}, 0, "Usage:", ""},
		{"unknown flag", []string{"-nope"}, terminal{}, 2, "", "see boxmaid -help"},
		{"flags after files", []string{"-", "-ascii"}, terminal{}, 0, "+", ""},
		{"files after --", []string{"--", "-ascii"}, terminal{}, 2, "", "-ascii"},
		{"version", []string{"-version"}, terminal{}, 0, "boxmaid " + version, ""},
		{"negative width", []string{"-w", "-1"}, terminal{}, 2, "", "non-negative"},
		{"invalid colour", []string{"-color", "sometimes"}, terminal{}, 2, "", "unknown colour mode"},
		{"invalid theme", []string{"-theme", "missing"}, terminal{}, 2, "", "unknown theme"},
		{"conflicting modes", []string{"-md", "-live"}, terminal{}, 2, "", "cannot be combined"},
		{"json with md", []string{"-md", "-json"}, terminal{}, 2, "", "cannot be combined"},
		{"strict with live", []string{"-live", "-strict"}, terminal{}, 2, "", "cannot be combined"},
		{"strict, all understood", []string{"-strict"}, terminal{}, 0, "A", ""},
		{"fit requires budget", []string{"-require-fit"}, terminal{}, 2, "", "needs -w"},
		{"strict fit", []string{"-require-fit", "-w", "1"}, terminal{}, 3, "", "budget is 1"},
		{"best effort fit", []string{"-w", "1"}, terminal{}, 0, "A", "budget is 1"},
		{"interactive prompt", nil, terminal{input: true}, 2, "", "provide a file"},
		{"ascii", []string{"-ascii"}, terminal{}, 0, "+", ""},
		{"no colour", nil, terminal{output: true, width: 80, noColor: true}, 0, "A", ""},
		{"explicit colour", []string{"-color", "always"}, terminal{noColor: true}, 0, "\x1b[", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out, diagnostic bytes.Buffer
			status := run(tc.args, strings.NewReader("flowchart LR\nA-->B\n"), &out, &diagnostic, tc.term)
			if status != tc.status || !strings.Contains(out.String(), tc.out) || !strings.Contains(diagnostic.String(), tc.diagnostic) {
				t.Fatalf("status=%d stdout=%q stderr=%q", status, out.String(), diagnostic.String())
			}
			if tc.out == "" && out.Len() != 0 || tc.diagnostic == "" && diagnostic.Len() != 0 {
				t.Fatalf("unexpected output: stdout=%q stderr=%q", out.String(), diagnostic.String())
			}
			if tc.name == "no colour" && strings.Contains(out.String(), "\x1b[") {
				t.Fatal("NO_COLOR was ignored")
			}
		})
	}
}

// Skipped statements are reported but don't fail the run, unless -strict.
func TestSkippedStatements(t *testing.T) {
	source := "flowchart LR\nA-->B\nfoo bar\n"
	for _, tc := range []struct {
		args       []string
		status     int
		out        string
		diagnostic string
	}{
		{nil, 0, "A", "boxmaid: -:3: not understood: foo bar\n"},
		{[]string{"-strict"}, 4, "", "boxmaid: -:3: not understood: foo bar\nboxmaid: -: statements not understood: 1\n"},
		{[]string{"-strict", "-require-fit", "-w", "1"}, 4, "", "statements not understood: 1"},
	} {
		var out, diagnostic bytes.Buffer
		status := run(tc.args, strings.NewReader(source), &out, &diagnostic, terminal{})
		if status != tc.status || !strings.Contains(out.String(), tc.out) || tc.out == "" && out.Len() != 0 || !strings.Contains(diagnostic.String(), tc.diagnostic) {
			t.Errorf("%v: status=%d stdout=%q stderr=%q", tc.args, status, out.String(), diagnostic.String())
		}
	}
}

// Each -json line stands alone: every key is there, and nothing goes to stderr.
func TestJSON(t *testing.T) {
	for _, tc := range []struct {
		name, source string
		args         []string
		status       int
		code         string
		skipped      int
	}{
		{"drawn", "flowchart LR\nA[\"<b> & \\\\\"]-->B", nil, 0, "", 0},
		{"partial", "flowchart LR\nA-->B\nfoo bar", nil, 0, "", 1},
		{"strict", "flowchart LR\nA-->B\nfoo bar", []string{"-strict"}, 4, "skipped", 1},
		{"too wide", "flowchart LR\nA-->B", []string{"-require-fit", "-w", "1"}, 3, "too_wide", 0},
		{"empty", "", nil, 1, "empty", 0},
		{"unsupported", "zenuml", nil, 1, "unsupported", 0},
		{"nothing drawable", "erDiagram\n???", nil, 1, "parse", 0},
		{"invalid text", "flowchart LR\n\xff", nil, 2, "input", 0},
		{"missing file", "", []string{"no-such-file.mmd"}, 2, "input", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out, diagnostic bytes.Buffer
			status := run(append([]string{"-json"}, tc.args...), strings.NewReader(tc.source), &out, &diagnostic, terminal{})
			if status != tc.status || diagnostic.Len() != 0 || strings.Count(out.String(), "\n") != 1 {
				t.Fatalf("status=%d stdout=%q stderr=%q", status, out.String(), diagnostic.String())
			}
			var r report
			d := json.NewDecoder(&out)
			d.DisallowUnknownFields()
			if err := d.Decode(&r); err != nil {
				t.Fatal(err)
			}
			code := ""
			if r.Error != nil {
				code = r.Error.Code
			}
			if code != tc.code || r.OK != (code == "") || r.OK != (r.Text != "") || len(r.Skipped) != tc.skipped {
				t.Fatalf("%+v, error %+v", r, r.Error)
			}
		})
	}
}

type brokenPipe struct{}

func (brokenPipe) Write([]byte) (int, error) { return 0, syscall.EPIPE }

func TestClosedPipeIsNotAnError(t *testing.T) {
	if status := run(nil, strings.NewReader("graph LR\nA-->B"), brokenPipe{}, io.Discard, terminal{}); status != 0 {
		t.Fatalf("closed pipe: exit %d", status)
	}
}
