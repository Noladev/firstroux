package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// These tests follow the scenarios in specs/roux-formats.md ("formats") and specs/roux-check.md
// ("check"). Each names the requirements it covers, so `roux check --trace .` can check the spec against its own tests.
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

// formats SCN-001, check SCN-001. Covers REQ-FMT-001, REQ-FMT-002, REQ-FMT-003, REQ-FMT-004,
// REQ-FMT-005, REQ-FMT-006, REQ-FMT-007, REQ-CHK-001, REQ-CHK-006.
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

// check SCN-002. Covers REQ-CHK-002, REQ-CHK-006, REQ-FMT-003, REQ-FMT-005.
func TestEveryProblemReportedAtOnce(t *testing.T) {
	s := strings.Replace(goodSpec, "status: draft", "status: maybe", 1)
	s = strings.Replace(s, "The widget shall turn.", "The widget turns.", 1)
	dir := project(t, map[string]string{"specs/widget.md": s, "decisions/0001.md": goodDecision})
	code, out := roux(t, "check", "--root", dir)
	if code == 0 {
		t.Fatalf("exit 0, want non-zero:\n%s", out)
	}
	wantAll(t, out, "\nspecs/widget.md:1: status \"maybe\"", "\nspecs/widget.md:22: R#WID-001 must say what the system shall do", "2 problems")
	if code != 1 {
		t.Errorf("exit %d, want 1", code)
	}
}

// formats SCN-002. Covers REQ-FMT-002, REQ-FMT-004, REQ-FMT-006, REQ-FMT-007.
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

// wordySpec is goodSpec with its Requirements section padded to exactly n words.
func wordySpec(t *testing.T, n int) string {
	t.Helper()
	const req1 = "- **R#WID-001**: The widget shall turn."
	have := len(strings.Fields(req1)) + len(strings.Fields("- **R#WID-002**: When pushed, the widget shall stop."))
	if n < have {
		t.Fatalf("wordySpec: n %d < %d", n, have)
	}
	pad := strings.TrimSpace(strings.Repeat("very ", n-have))
	return strings.Replace(goodSpec, req1, strings.TrimSuffix(req1, "turn.")+pad+" turn.", 1)
}

// withLimits adds a limits line to a spec's header.
func withLimits(s, limits string) string {
	return strings.Replace(s, "date: 2026-12-05\n", "date: 2026-12-05\nlimits: "+limits+"\n", 1)
}

// formats SCN-003. Covers REQ-FMT-008, REQ-FMT-012, REQ-FMT-013.
func TestOversizedSpecRefused(t *testing.T) {
	s := wordySpec(t, 541)
	dir := project(t, map[string]string{"specs/widget.md": s, "decisions/0001.md": goodDecision})
	code, out := roux(t, "check", "--root", dir)
	if code == 0 {
		t.Fatalf("exit 0, want non-zero")
	}
	wantAll(t, out, "Requirements section has 541 words; the limit is 540")

	for _, l := range []string{"{review_words: 600}", "{review_words: 0}"} {
		dir = project(t, map[string]string{"specs/widget.md": withLimits(s, l), "decisions/0001.md": goodDecision})
		if code, out := roux(t, "check", "--root", dir); code != 0 {
			t.Fatalf("limits %s: exit %d:\n%s", l, code, out)
		}
	}

	dir = project(t, map[string]string{"specs/widget.md": withLimits(goodSpec, "{requirements: 1}"), "decisions/0001.md": goodDecision})
	code, out = roux(t, "check", "--root", dir)
	if code == 0 {
		t.Fatalf("requirements limit: exit 0, want non-zero")
	}
	wantAll(t, out, "spec has 2 requirements; the limit is 1")
}

// check SCN-008. Covers REQ-CHK-010, REQ-CHK-011.
func TestProjectLimits(t *testing.T) {
	first := wordySpec(t, 25)
	second := withLimits(strings.NewReplacer("SPEC-widget", "SPEC-gadget", "R#WID-", "R#GAD-").Replace(first), "{review_words: 30}")
	files := map[string]string{
		"roux.yaml":         "limits: {review_words: 20}\n",
		"specs/widget.md":   first,
		"specs/gadget.md":   second,
		"decisions/0001.md": goodDecision,
	}
	code, out := roux(t, "check", "--root", project(t, files))
	if code == 0 {
		t.Fatalf("exit 0, want non-zero")
	}
	wantAll(t, out, "specs/widget.md:", "has 25 words; the limit is 20")
	if strings.Contains(out, "specs/gadget.md:") {
		t.Fatalf("gadget sets its own limit and should pass:\n%s", out)
	}

	for cfg, want := range map[string]string{
		"limits: {pages: 3}\n":         "field pages not found",
		"limits: {review_words: -1}\n": "limits.review_words must be 0 (off) or more",
	} {
		files["roux.yaml"] = cfg
		code, out := roux(t, "check", "--root", project(t, files))
		if code == 0 {
			t.Fatalf("%q: exit 0, want non-zero", cfg)
		}
		wantAll(t, out, "roux.yaml: ", want)
	}
}

// check SCN-003, formats SCN-004. Covers REQ-CHK-003, REQ-CHK-004, REQ-CHK-005, REQ-FMT-009.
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

// formats SCN-005, check SCN-005. Covers REQ-DEC-004, REQ-DEC-005, REQ-DEC-006, REQ-DEC-010,
// REQ-CHK-007.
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

// formats SCN-006, SCN-007. Covers REQ-DEC-001, REQ-DEC-002, REQ-DEC-003, REQ-DEC-007, REQ-DEC-009.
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

// formats SCN-011. Covers REQ-DEC-001, REQ-DEC-003, REQ-DEC-013.
func TestFramingDecisionHasNoOptions(t *testing.T) {
	head, _, _ := strings.Cut(goodDecision, "options:")
	framing := strings.Replace(head, "status: proposed", "status: framing", 1)
	framing = strings.Replace(framing, "criteria_locked: 2026-12-05\n", "", 1) + "---\n\n# Which widget\n"
	dir := project(t, map[string]string{"decisions/0001.md": framing})
	if code, out := roux(t, "check", "--root", dir); code != 0 {
		t.Fatalf("framing decision: exit %d:\n%s", code, out)
	}

	scored := strings.Replace(goodDecision, "status: proposed", "status: framing", 1)
	scored = strings.Replace(scored, "verdict: A\n", "", 1)
	dir = project(t, map[string]string{"decisions/0001.md": scored})
	code, out := roux(t, "check", "--root", dir)
	if code == 0 {
		t.Fatal("exit 0, want non-zero")
	}
	wantAll(t, out, "a decision being framed has no options yet")
}

// formats SCN-008. Covers REQ-DEC-008.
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

// check SCN-006. Covers REQ-TRC-001, REQ-TRC-002, REQ-TRC-003.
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

	// An untested requirement alone fails the run (REQ-CHK-006); tests in testdata don't count.
	dir = project(t, map[string]string{
		"specs/widget.md":              goodSpec,
		"decisions/0001.md":            goodDecision,
		"src/a_test.go":                "// covers R#WID-001\n",
		"src/testdata/fixture_test.go": "// covers R#WID-002\n",
		"src/.gumbo/wt/b_test.go":      "// covers R#WID-002 and R#GONE-001\n",
	})
	code, out = roux(t, "check", "--root", dir, "--trace", filepath.Join(dir, "src"))
	if code != 1 {
		t.Fatalf("untested only: exit %d, want 1:\n%s", code, out)
	}
	wantAll(t, out, "0 problems, 1 untested", "untested: R#WID-002")
}

// check SCN-007. Covers REQ-PKT-001, REQ-PKT-002, REQ-PKT-003, REQ-PKT-004, REQ-PKT-005.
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
		"Not ruled yet", "verdict: A", "roux check\nroux check --trace .")

	// By path, to standard output.
	code, out := roux(t, "packet", "specs/widget.md", "--root", dir)
	if code != 0 {
		t.Fatalf("by path: exit %d:\n%s", code, out)
	}
	wantAll(t, out, "# Spec packet: SPEC-widget", "## Decision D-0001", "Not ruled yet")

	if code, out := roux(t, "packet", "SPEC-missing", "--root", dir, "-o", filepath.Join(dir, "missing.md")); code == 0 {
		t.Errorf("packet for a missing spec exited 0:\n%s", out)
	}
	if _, err := os.Stat(filepath.Join(dir, "missing.md")); err == nil {
		t.Error("packet for a missing spec still wrote a file")
	}
}

// formats SCN-009. Covers REQ-DEC-011.
func TestRankingOverrideNeedsReason(t *testing.T) {
	d := strings.Replace(goodDecision, "verdict: A", "verdict: C", 1)
	d = strings.Replace(d, "verdict: C", "  - { id: C, name: Gamma, gates: { G1: pass }, scores: { C1: 2, C2: 4 } }\nverdict: C", 1)
	dir := project(t, map[string]string{"decisions/0001.md": d})
	_, out := roux(t, "check", "--root", dir)
	// C: 60*2/5 + 40*4/5 = 24 + 32 = 56, below A's 68.
	wantAll(t, out, "verdict C isn't the top-ranked option (A scores 68.0)")

	d = strings.Replace(d, "verdict: C", "verdict: C\nverdict_reason: Gamma is already in use elsewhere.", 1)
	dir = project(t, map[string]string{"decisions/0001.md": d})
	if code, out := roux(t, "check", "--root", dir); code != 0 {
		t.Fatalf("with a reason: exit %d:\n%s", code, out)
	}
}

// formats SCN-010. Covers REQ-DEC-012.
func TestSupersededNeedsSuccessor(t *testing.T) {
	d := strings.Replace(goodDecision, "status: proposed", "status: superseded", 1)
	dir := project(t, map[string]string{"decisions/0001.md": d})
	_, out := roux(t, "check", "--root", dir)
	wantAll(t, out, "must name superseded_by")

	d = strings.Replace(d, "status: superseded", "status: superseded\nsuperseded_by: D-0002", 1)
	dir = project(t, map[string]string{"decisions/0001.md": d})
	if code, out := roux(t, "check", "--root", dir); code != 0 {
		t.Fatalf("with superseded_by: exit %d:\n%s", code, out)
	}
}

// formats SCN-004. Covers REQ-FMT-011.
func TestDuplicateScenarioID(t *testing.T) {
	s := goodSpec + "\n### SCN-001: Again\n\nCovers: R#WID-001\n\nGiven a widget\nWhen it turns\nThen it turns\n"
	dir := project(t, map[string]string{"specs/widget.md": s, "decisions/0001.md": goodDecision})
	_, out := roux(t, "check", "--root", dir)
	wantAll(t, out, "SCN-001 is defined twice")
}

// check SCN-001. Covers REQ-CHK-001, REQ-CHK-009: README.md and _-prefixed templates aren't
// checked, and the project is --root or, without it, the current directory.
func TestSkipsReadmeAndTemplates(t *testing.T) {
	dir := project(t, map[string]string{
		"specs/widget.md": goodSpec, "decisions/0001.md": goodDecision,
		"specs/README.md": "# Specs\n", "specs/_template.md": "not a spec\n", "decisions/_template.md": "nope\n",
	})
	code, out := roux(t, "check", "--root", dir)
	if code != 0 {
		t.Fatalf("exit %d, want 0:\n%s", code, out)
	}
	wantAll(t, out, "1 specs, 2 requirements, 1 decisions: 0 problems")

	t.Chdir(dir)
	code, out = roux(t, "check")
	if code != 0 {
		t.Fatalf("without --root: exit %d, want 0:\n%s", code, out)
	}
	wantAll(t, out, "1 specs, 2 requirements, 1 decisions: 0 problems")
}

// formats SCN-004. Covers REQ-FMT-010: two specs can't share an id.
func TestDuplicateSpecID(t *testing.T) {
	other := strings.ReplaceAll(goodSpec, "R#WID-", "R#OTH-")
	dir := project(t, map[string]string{"specs/a.md": goodSpec, "specs/b.md": other, "decisions/0001.md": goodDecision})
	_, out := roux(t, "check", "--root", dir)
	wantAll(t, out, "specs/b.md:1: spec id SPEC-widget is already used by specs/a.md")
}

// check SCN-004. Covers REQ-CHK-008.
func TestRejectedDecisionReference(t *testing.T) {
	for _, st := range []string{"rejected", "superseded"} {
		d := strings.Replace(goodDecision, "status: proposed", "status: "+st, 1)
		dir := project(t, map[string]string{"specs/widget.md": goodSpec, "decisions/0001.md": d})
		code, out := roux(t, "check", "--root", dir)
		if code != 1 {
			t.Errorf("%s: exit %d, want 1", st, code)
		}
		wantAll(t, out, "rests on decision D-0001, which is "+st)
	}
}
