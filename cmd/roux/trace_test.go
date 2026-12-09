package main

import (
	"path/filepath"
	"strings"
	"testing"
)

// These tests follow the scenarios in specs/roux-trace-map.md.

// SCN-001. Covers REQ-TRM-001, REQ-TRM-002, REQ-TRM-003.
func TestTraceMap(t *testing.T) {
	dir := project(t, map[string]string{
		"specs/widget.md":        goodSpec,
		"decisions/0001.md":      goodDecision,
		"pkg/b_test.go":          "// covers R#WID-001, R#WID-002\n// and R#WID-001 again\n",
		"a_test.go":              "// covers R#WID-001\n",
		"notes.txt":              "R#WID-002 is not a test\n",
		"testdata/c_test.go":     "// covers R#WID-002\n",
		".hidden/d_test.go":      "// covers R#WID-002\n",
		"other/web/e.spec.ts":    "// covers R#WID-002\n",
		"other/test_f.py":        "# covers R#WID-002\n",
		"node_modules/g.test.js": "// covers R#WID-002\n",
	})
	code, out := roux(t, "trace", "SPEC-widget", "--root", dir)
	if code != 0 {
		t.Fatalf("exit %d, want 0:\n%s", code, out)
	}
	want := ids("| Requirement | Tests |\n|---|---|\n" +
		"| R#WID-001 | a_test.go, pkg/b_test.go |\n" +
		"| R#WID-002 | other/test_f.py, other/web/e.spec.ts, pkg/b_test.go |\n")
	if out != want {
		t.Fatalf("got:\n%s\nwant:\n%s", out, want)
	}

	// --tests narrows the files read; paths stay relative to the project root.
	code, out = roux(t, "trace", "SPEC-widget", "--root", dir, "--tests", filepath.Join(dir, "pkg"))
	if code != 0 {
		t.Fatalf("--tests: exit %d, want 0:\n%s", code, out)
	}
	wantAll(t, out, "| R#WID-001 | pkg/b_test.go |\n", "| R#WID-002 | pkg/b_test.go |\n")
}

// SCN-002. Covers REQ-TRM-004.
func TestTraceMapGaps(t *testing.T) {
	dir := project(t, map[string]string{
		"specs/widget.md":   taskSpec,
		"decisions/0001.md": goodDecision,
	})
	code, out := roux(t, "trace", "specs/widget.md", "--root", dir)
	if code != 0 {
		t.Fatalf("gaps don't fail the command: exit %d:\n%s", code, out)
	}
	wantAll(t, out, "| R#WID-001 | untested |\n", "| R#WID-002 | waiting on TASK-2 |\n")
	if strings.Index(out, ids("R#WID-001")) > strings.Index(out, ids("R#WID-002")) {
		t.Errorf("rows out of the spec's order:\n%s", out)
	}
}

// SCN-003. Covers REQ-TRM-005.
func TestTraceMapNoSuchSpec(t *testing.T) {
	dir := project(t, map[string]string{"specs/widget.md": goodSpec, "decisions/0001.md": goodDecision})
	code, out := roux(t, "trace", "SPEC-missing", "--root", dir)
	if code != 2 {
		t.Errorf("exit %d, want 2", code)
	}
	wantAll(t, out, `no spec with id or path "SPEC-missing"`)
	if strings.Contains(out, "| Requirement") {
		t.Errorf("printed a table for a missing spec:\n%s", out)
	}
}
