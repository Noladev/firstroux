package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// These tests follow the scenarios in specs/roux-formats.md. Each names the requirements it
// covers, so `roux check --trace .` can check the spec against its own tests.
//
// Fixtures write made-up requirement IDs as "R#AREA-NNN" and the helpers expand "R#" to the
// real prefix, so the trace of this file sees only the IDs the comments name.

// ids expands the fixture placeholder into a real requirement ID prefix.
func ids(s string) string { return strings.ReplaceAll(s, "R#", "REQ-") }

const goodSpec = `---
id: SPEC-widget
title: Widgets
status: draft
owner: someone
date: 2026-12-05
decisions: [D-0001]
---

# Widgets

## Intent

Make widgets.

## Not in scope

- Gadgets.

## Requirements

- **R#WID-001**: The widget shall turn.
- **R#WID-002**: When pushed, the widget shall stop.

## Scenarios

### SCN-001: It turns and stops

Covers: R#WID-001, R#WID-002

Given a widget
When it is pushed
Then it stops
`

const goodDecision = `---
id: D-0001
title: Which widget
status: proposed
date: 2026-12-05
criteria_locked: 2026-12-05
gates:
  - { id: G1, text: Turns }
criteria:
  - { id: C1, text: Cheap, weight: 60 }
  - { id: C2, text: Fast, weight: 40 }
options:
  - { id: A, name: Alpha, gates: { G1: pass }, scores: { C1: 3, C2: 4 } }
  - { id: B, name: Beta, gates: { G1: fail }, scores: { C1: 5, C2: 5 } }
verdict: A
---

# D-0001
`

func project(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, text := range files {
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(ids(text)), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func roux(t *testing.T, args ...string) (int, string) {
	t.Helper()
	var out, errOut bytes.Buffer
	code := run(args, &out, &errOut)
	return code, out.String() + errOut.String()
}

func wantAll(t *testing.T, out string, subs ...string) {
	t.Helper()
	for _, s := range subs {
		if !strings.Contains(out, ids(s)) {
			t.Errorf("output lacks %q:\n%s", s, out)
		}
	}
}

// SCN-001. Covers REQ-FMT-001, REQ-FMT-002, REQ-FMT-003, REQ-FMT-004, REQ-FMT-005,
// REQ-FMT-006, REQ-FMT-007, REQ-CHK-001.
func TestWellFormedSpecPasses(t *testing.T) {
	dir := project(t, map[string]string{"specs/widget.md": goodSpec, "decisions/0001.md": goodDecision})
	code, out := roux(t, "check", "--root", dir)
	if code != 0 {
		t.Fatalf("exit %d, want 0:\n%s", code, out)
	}
	wantAll(t, out, "0 problems")
}

// Windows checkouts may turn LF into CRLF; the result must not change. Covers REQ-FMT-001.
func TestCRLFSpecPasses(t *testing.T) {
	crlf := strings.ReplaceAll(goodSpec, "\n", "\r\n")
	dir := project(t, map[string]string{"specs/widget.md": crlf, "decisions/0001.md": goodDecision})
	if code, out := roux(t, "check", "--root", dir); code != 0 {
		t.Fatalf("exit %d, want 0:\n%s", code, out)
	}
}

// SCN-002. Covers REQ-CHK-001, REQ-CHK-005, REQ-FMT-003, REQ-FMT-005.
func TestEveryProblemReportedAtOnce(t *testing.T) {
	s := strings.Replace(goodSpec, "status: draft", "status: maybe", 1)
	s = strings.Replace(s, "The widget shall turn.", "The widget turns.", 1)
	dir := project(t, map[string]string{"specs/widget.md": s, "decisions/0001.md": goodDecision})
	code, out := roux(t, "check", "--root", dir)
	if code == 0 {
		t.Fatalf("exit 0, want non-zero:\n%s", out)
	}
	wantAll(t, out, `status "maybe"`, `R#WID-001 must say what the system shall do`, "2 problems")
}

// Covers REQ-FMT-002, REQ-FMT-004, REQ-FMT-006, REQ-FMT-007.
func TestShapeProblems(t *testing.T) {
	s := strings.Replace(goodSpec, "id: SPEC-widget", "id: widget", 1)
	s = strings.Replace(s, "When pushed, the widget", "Pushed, the widget", 1)
	s = strings.Replace(s, "## Not in scope\n\n- Gadgets.\n\n", "", 1)
	s = strings.Replace(s, "When it is pushed\n", "", 1)
	dir := project(t, map[string]string{"specs/widget.md": s, "decisions/0001.md": goodDecision})
	_, out := roux(t, "check", "--root", dir)
	wantAll(t, out, `id "widget" must be SPEC-`, "R#WID-002 must start with an EARS opening",
		"missing section ## Not in scope", "SCN-001 has no When line")
}

// SCN-003. Covers REQ-FMT-008.
func TestOversizedSpecRefused(t *testing.T) {
	var reqs, ids []string
	for i := 1; i <= 26; i++ {
		id := fmt.Sprintf("R#WID-%03d", i)
		reqs = append(reqs, fmt.Sprintf("- **%s**: The widget shall do thing %d.", id, i))
		ids = append(ids, id)
	}
	s := strings.Replace(goodSpec, "- **R#WID-001**: The widget shall turn.\n- **R#WID-002**: When pushed, the widget shall stop.", strings.Join(reqs, "\n"), 1)
	s = strings.Replace(s, "Covers: R#WID-001, R#WID-002", "Covers: "+strings.Join(ids, ", "), 1)
	dir := project(t, map[string]string{"specs/widget.md": s, "decisions/0001.md": goodDecision})
	code, out := roux(t, "check", "--root", dir)
	if code == 0 {
		t.Fatalf("exit 0, want non-zero")
	}
	wantAll(t, out, "spec has 26 requirements; the cap is 25")

	raised := strings.Replace(s, "date: 2026-12-05\n", "date: 2026-12-05\nmax_requirements: 30\n", 1)
	dir = project(t, map[string]string{"specs/widget.md": raised, "decisions/0001.md": goodDecision})
	if code, out := roux(t, "check", "--root", dir); code != 0 {
		t.Fatalf("raised cap: exit %d:\n%s", code, out)
	}
}

// SCN-004. Covers REQ-CHK-002, REQ-CHK-003, REQ-CHK-004, REQ-FMT-009.
func TestCoverageAndReferences(t *testing.T) {
	s := strings.Replace(goodSpec, "decisions: [D-0001]", "decisions: [D-0099]", 1)
	s = strings.Replace(s, "Covers: R#WID-001, R#WID-002", "Covers: R#WID-001, R#X-999", 1)
	other := strings.Replace(goodSpec, "id: SPEC-widget", "id: SPEC-other", 1)
	other = strings.Replace(other, "decisions: [D-0001]", "decisions: []", 1)
	dir := project(t, map[string]string{"specs/widget.md": s, "specs/other.md": other})
	_, out := roux(t, "check", "--root", dir)
	wantAll(t, out, "references decision D-0099", "covers R#X-999", "R#WID-002 is covered by no scenario",
		"is already defined in specs/other.md")
}

// SCN-005. Covers REQ-DEC-004, REQ-DEC-005, REQ-DEC-006.
func TestScoresRecomputedAndGatesWin(t *testing.T) {
	dir := project(t, map[string]string{"decisions/0001.md": goodDecision})
	code, out := roux(t, "check", "--root", dir)
	if code != 0 {
		t.Fatalf("exit %d:\n%s", code, out)
	}
	// A: 60*3/5 + 40*4/5 = 36 + 32 = 68. B fails G1, so it's excluded despite scoring 100.
	wantAll(t, out, "68.0 / 100", "excluded (fails [G1])")

	bad := strings.Replace(goodDecision, "weight: 40", "weight: 30", 1)
	bad = strings.Replace(bad, "C2: 5 }", "C2: 7 }", 1)
	bad = strings.Replace(bad, "gates: { G1: pass }", "gates: {}", 1)
	dir = project(t, map[string]string{"decisions/0001.md": bad})
	_, out = roux(t, "check", "--root", dir)
	wantAll(t, out, "weights sum to 90", "score for C2 must be 0-5, got 7", "option A doesn't say whether it passes gate G1")
}

// SCN-006. Covers REQ-DEC-001, REQ-DEC-002, REQ-DEC-003, REQ-DEC-007.
func TestVerdictMustBeEligible(t *testing.T) {
	d := strings.Replace(goodDecision, "verdict: A", "verdict: B", 1)
	dir := project(t, map[string]string{"decisions/0001.md": d})
	_, out := roux(t, "check", "--root", dir)
	wantAll(t, out, "verdict B is not eligible")

	d = strings.Replace(goodDecision, "id: D-0001", "id: D-1", 1)
	d = strings.Replace(d, "status: proposed", "status: done", 1)
	d = strings.Replace(d, "criteria_locked: 2026-12-05\n", "", 1)
	dir = project(t, map[string]string{"decisions/0001.md": d, "decisions/0002.md": goodDecision, "decisions/0003.md": goodDecision})
	_, out = roux(t, "check", "--root", dir)
	wantAll(t, out, `id "D-1" must be D-`, `status "done"`, `missing "criteria_locked"`, "decision id D-0001 is already used")
}

// SCN-007. Covers REQ-DEC-008.
func TestRuledDecisionNeedsOwnerAndEnforcement(t *testing.T) {
	d := strings.Replace(goodDecision, "status: proposed", "status: ruled\nruled: 2026-12-01", 1)
	dir := project(t, map[string]string{"decisions/0001.md": d})
	code, out := roux(t, "check", "--root", dir)
	if code == 0 {
		t.Fatal("exit 0, want non-zero")
	}
	wantAll(t, out, "must name ruled_by", "earlier than criteria_locked", "at least one enforced_by")

	ok := strings.Replace(goodDecision, "status: proposed", "status: ruled\nruled: 2026-12-06\nruled_by: someone\nenforced_by: [lint rule]", 1)
	dir = project(t, map[string]string{"decisions/0001.md": ok})
	if code, out := roux(t, "check", "--root", dir); code != 0 {
		t.Fatalf("well-ruled decision: exit %d:\n%s", code, out)
	}
}

// SCN-008. Covers REQ-TRC-001.
func TestTrace(t *testing.T) {
	dir := project(t, map[string]string{
		"specs/widget.md":   goodSpec,
		"decisions/0001.md": goodDecision,
		"src/a_test.go":     "// covers R#WID-001\n",
		"src/b.test.ts":     "// covers R#NOPE-001\n",
		"src/notes.txt":     "R#WID-002 is not traced from here\n",
	})
	code, out := roux(t, "check", "--root", dir, "--trace", filepath.Join(dir, "src"))
	if code == 0 {
		t.Fatalf("exit 0, want non-zero:\n%s", out)
	}
	wantAll(t, out, "untested: R#WID-002", "names R#NOPE-001, which no spec defines", "1 untested")
	if strings.Contains(out, ids("untested: R#WID-001")) {
		t.Errorf("R#WID-001 is named by a test but reported untested:\n%s", out)
	}
}

// SCN-009. Covers REQ-PKT-001.
func TestPacket(t *testing.T) {
	dir := project(t, map[string]string{"specs/widget.md": goodSpec, "decisions/0001.md": goodDecision})
	file := filepath.Join(dir, "packet.md")
	if code, out := roux(t, "packet", "SPEC-widget", "--root", dir, "-o", file); code != 0 {
		t.Fatalf("exit %d:\n%s", code, out)
	}
	text, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	wantAll(t, string(text), "# Spec packet: SPEC-widget", "R#WID-002", "## Decision D-0001",
		"Not ruled yet", "verdict: A", "roux check")

	if code, _ := roux(t, "packet", "SPEC-missing", "--root", dir); code == 0 {
		t.Error("packet for a missing spec exited 0")
	}
}
