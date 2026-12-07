package packet

import (
	"fmt"
	"strings"

	"github.com/Noladev/firstroux/internal/spec"
)

// TaskJSON is one task as `roux tasks` prints it (REQ-TSK-009). A dispatcher needs only id,
// done and prompt, so it can build tasks without reading the spec format.
type TaskJSON struct {
	ID     string   `json:"id"`
	Done   bool     `json:"done"`
	Text   string   `json:"text"`
	Covers []string `json:"covers"`
	Prompt string   `json:"prompt"`
}

// Tasks lists a spec's tasks in order, each with a prompt an agent can build it from
// (REQ-TSK-010). A spec without tasks gives an empty list, never nil (REQ-TSK-011).
func Tasks(s *spec.Spec) []TaskJSON {
	out := []TaskJSON{}
	for _, t := range s.Tasks {
		covers := t.Covers
		if covers == nil {
			covers = []string{}
		}
		out = append(out, TaskJSON{ID: t.ID, Done: t.Done, Text: t.Text, Covers: covers, Prompt: taskPrompt(s, t)})
	}
	return out
}

func taskPrompt(s *spec.Spec, t spec.Task) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Build %s of %s (%s), and only that task: %s\n\n", t.ID, s.Header.ID, s.Path, t.Text)
	b.WriteString("It delivers these requirements:\n")
	for _, id := range t.Covers {
		if r, ok := s.Requirement(id); ok {
			fmt.Fprintf(&b, "- %s: %s\n", id, r.Text)
		}
	}
	fmt.Fprintf(&b, "\nTasks before it in the spec's list are already built; tasks after it are not yours. "+
		"Name each requirement's ID in the tests that cover it (for example `// covers %s`). "+
		"When those tests pass, mark the task done in %s: change `- [ ] **%s**` to `- [x] **%s**`. "+
		"Change nothing else in the spec.\n", example(t), s.Path, t.ID, t.ID)
	return b.String()
}

func example(t spec.Task) string {
	if len(t.Covers) > 0 {
		return t.Covers[0]
	}
	return "REQ-AREA-001"
}
