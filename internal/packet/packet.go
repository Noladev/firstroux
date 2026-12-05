// Package packet bundles a spec, the decisions it references and the commands that check
// it into one Markdown file an agent can implement from (REQ-PKT-001).
package packet

import (
	"fmt"
	"strings"

	"github.com/Noladev/firstroux/internal/check"
	"github.com/Noladev/firstroux/internal/decision"
	"github.com/Noladev/firstroux/internal/spec"
)

// Find returns the spec whose id or path matches ref.
func Find(p *check.Project, ref string) (*spec.Spec, error) {
	norm := strings.ReplaceAll(ref, "\\", "/")
	for _, s := range p.Specs {
		if s.Header.ID == ref || s.Path == norm || strings.TrimPrefix(norm, "./") == s.Path {
			return s, nil
		}
	}
	return nil, fmt.Errorf("no spec with id or path %q under %s/specs", ref, p.Root)
}

// Build renders the packet for one spec.
func Build(p *check.Project, s *spec.Spec) (string, error) {
	var b strings.Builder
	fmt.Fprintf(&b, "# Spec packet: %s\n\n", s.Header.ID)
	b.WriteString("Everything needed to implement this spec: the spec itself, every decision it rests on, and the\n")
	b.WriteString("commands that check the work. Requirement IDs are stable; name them in the tests that cover them.\n\n")

	b.WriteString("## Check commands\n\n```sh\nroux check\nroux check --trace .\n```\n\n")
	b.WriteString("`roux check` validates the specs and decisions. `--trace .` also lists requirements no test names yet.\n\n")

	fmt.Fprintf(&b, "## Spec (%s)\n\n", s.Path)
	b.WriteString(demote(s.Raw))
	b.WriteString("\n")

	for _, ref := range s.Header.Decisions {
		d := findDecision(p.Decisions, ref)
		if d == nil {
			return "", fmt.Errorf("%s references decision %s, which doesn't exist", s.Header.ID, ref)
		}
		fmt.Fprintf(&b, "\n## Decision %s (%s)\n\n", d.Header.ID, d.Path)
		if d.Header.Status != "ruled" {
			fmt.Fprintf(&b, "> **Not ruled yet** (status: %s). Don't build on it as settled.\n\n", d.Header.Status)
		}
		b.WriteString(demote(d.Raw))
		b.WriteString("\n")
	}
	return b.String(), nil
}

func findDecision(ds []*decision.Decision, id string) *decision.Decision {
	for _, d := range ds {
		if d.Header.ID == id {
			return d
		}
	}
	return nil
}

// demote turns a document's YAML header into a fenced block and pushes its headings down two
// levels, so it nests under the packet's own headings and the whole file stays valid Markdown.
func demote(raw string) string {
	raw = strings.ReplaceAll(raw, "\r\n", "\n")
	var b strings.Builder
	lines := strings.Split(raw, "\n")
	i := 0
	if len(lines) > 0 && lines[0] == "---" {
		b.WriteString("```yaml\n")
		for i = 1; i < len(lines) && lines[i] != "---"; i++ {
			b.WriteString(lines[i] + "\n")
		}
		b.WriteString("```\n")
		i++
	}
	fence := false
	for ; i < len(lines); i++ {
		l := lines[i]
		if strings.HasPrefix(strings.TrimSpace(l), "```") {
			fence = !fence
		}
		if !fence && strings.HasPrefix(l, "#") {
			l = "##" + l
		}
		b.WriteString(l + "\n")
	}
	return strings.TrimRight(b.String(), "\n") + "\n"
}
