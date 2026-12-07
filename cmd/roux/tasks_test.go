package main

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
)

// These tests follow the scenarios in specs/roux-tasks.md.

// taskSpec is goodSpec split into two tasks, the first done.
const taskSpec = goodSpec + `
## Tasks

- [x] **TASK-1**: It turns. Covers: R#WID-001
- [ ] **TASK-2**: It stops when pushed. Covers: R#WID-002
`

// SCN-001. Covers REQ-TSK-001, REQ-TSK-002, REQ-TSK-007, REQ-TSK-008.
func TestTasksDeferTheTrace(t *testing.T) {
	dir := project(t, map[string]string{
		"specs/widget.md":   taskSpec,
		"decisions/0001.md": goodDecision,
		"src/a_test.go":     "// covers R#WID-001\n",
	})
	code, out := roux(t, "check", "--root", dir, "--trace", filepath.Join(dir, "src"))
	if code != 0 {
		t.Fatalf("exit %d, want 0:\n%s", code, out)
	}
	wantAll(t, out, "0 problems, 0 untested, 1 waiting on tasks")

	// Once TASK-2 is marked done, its requirement is due a test.
	dir = project(t, map[string]string{
		"specs/widget.md":   strings.Replace(taskSpec, "- [ ] **TASK-2**", "- [x] **TASK-2**", 1),
		"decisions/0001.md": goodDecision,
		"src/a_test.go":     "// covers R#WID-001\n",
	})
	code, out = roux(t, "check", "--root", dir, "--trace", filepath.Join(dir, "src"))
	if code != 1 {
		t.Fatalf("done task without a test: exit %d, want 1:\n%s", code, out)
	}
	wantAll(t, out, "untested: R#WID-002", "1 untested, 0 waiting on tasks")
}

// SCN-002. Covers REQ-TSK-001, REQ-TSK-002, REQ-TSK-003, REQ-TSK-004, REQ-TSK-005, REQ-TSK-006.
func TestTaskListProblems(t *testing.T) {
	early := strings.Replace(goodSpec, "## Scenarios", "## Tasks\n\n- [ ] **TASK-1**: All. Covers: R#WID-001, R#WID-002\n\n## Scenarios", 1)
	bad := goodSpec + `
## Tasks

- [ ] **TASK-1**: Turns, with no list.
- [ ] **TASK-1**: Turns again. Covers: R#WID-001
- [ ] **TASK-2**: Something else's. Covers: R#OTHER-001
- not a task at all
`
	twice := strings.Replace(goodSpec, "id: SPEC-widget", "id: SPEC-twice", 1)
	twice = strings.ReplaceAll(twice, "R#WID-", "R#TWO-")
	twice += "\n## Tasks\n\n- [ ] **TASK-1**: One. Covers: R#TWO-001, R#TWO-002\n- [ ] **TASK-2**: Two. Covers: R#TWO-002\n"
	done := strings.Replace(taskSpec, "status: draft", "status: done", 1)
	done = strings.Replace(done, "id: SPEC-widget", "id: SPEC-done", 1)
	done = strings.ReplaceAll(done, "R#WID-", "R#DON-")

	dir := project(t, map[string]string{
		"specs/early.md": strings.Replace(early, "id: SPEC-widget", "id: SPEC-early", 1),
		"specs/bad.md":   strings.ReplaceAll(strings.Replace(bad, "id: SPEC-widget", "id: SPEC-bad", 1), "R#WID-", "R#BAD-"),
		"specs/twice.md": twice,
		"specs/done.md":  done,
	})
	// The early spec reuses widget IDs; that's fine, it's the only spec using them.
	code, out := roux(t, "check", "--root", dir)
	if code != 1 {
		t.Fatalf("exit %d, want 1:\n%s", code, out)
	}
	wantAll(t, out,
		"## Tasks must come after ## Scenarios",
		"TASK-1 has no Covers:",
		"TASK-1 is defined twice",
		"R#BAD-002 is in no task",
		"TASK-2 covers R#OTHER-001, which this spec doesn't define",
		"a task must look like",
		"TASK-2 covers R#TWO-002, which TASK-1 already covers",
		"TASK-2 isn't done, but the spec's status is done",
	)
}

// SCN-003. Covers REQ-TSK-009, REQ-TSK-010, REQ-TSK-011.
func TestTasksJSON(t *testing.T) {
	dir := project(t, map[string]string{
		"specs/widget.md":   taskSpec,
		"specs/plain.md":    strings.ReplaceAll(strings.Replace(goodSpec, "id: SPEC-widget", "id: SPEC-plain", 1), "R#WID-", "R#PLN-"),
		"decisions/0001.md": goodDecision,
	})
	code, out := roux(t, "tasks", "specs/widget.md", "--root", dir)
	if code != 0 {
		t.Fatalf("exit %d:\n%s", code, out)
	}
	var tasks []struct {
		ID     string   `json:"id"`
		Done   bool     `json:"done"`
		Text   string   `json:"text"`
		Covers []string `json:"covers"`
		Prompt string   `json:"prompt"`
	}
	if err := json.Unmarshal([]byte(out), &tasks); err != nil {
		t.Fatalf("not JSON: %v\n%s", err, out)
	}
	if len(tasks) != 2 || tasks[0].ID != "TASK-1" || !tasks[0].Done || tasks[1].ID != "TASK-2" || tasks[1].Done ||
		tasks[1].Text != "It stops when pushed." || len(tasks[1].Covers) != 1 || tasks[1].Covers[0] != ids("R#WID-002") {
		t.Fatalf("tasks: %+v", tasks)
	}
	wantAll(t, tasks[1].Prompt, "Build TASK-2 of SPEC-widget", "R#WID-002: When pushed, the widget shall stop.",
		"- [x] **TASK-2**", "only that task")

	code, out = roux(t, "tasks", "SPEC-plain", "--root", dir)
	if code != 0 || strings.TrimSpace(out) != "[]" {
		t.Fatalf("no tasks: exit %d, %q", code, out)
	}

	// A broken task list is refused rather than handed to a dispatcher.
	dir = project(t, map[string]string{"specs/widget.md": taskSpec + "- [ ] **TASK-3**: No list.\n", "decisions/0001.md": goodDecision})
	if code, out = roux(t, "tasks", "SPEC-widget", "--root", dir); code != 1 || !strings.Contains(out, "TASK-3 has no Covers:") ||
		!strings.Contains(out, "fix them first") || strings.Contains(out, "D-0001") {
		t.Fatalf("broken list: exit %d:\n%s", code, out)
	}
}
