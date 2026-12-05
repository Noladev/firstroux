// Package spec parses and checks one Roux spec file (see specs/roux-formats.md).
package spec

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/Noladev/firstroux/internal/doc"
)

// DefaultReviewWords is the review limit when neither the project nor the spec sets one
// (REQ-FMT-008): about one hour of careful reading. See docs/SIZING.md for the sources.
const DefaultReviewWords = 540

// Limits are size limits. A nil field is not set at this level; 0 turns a limit off.
type Limits struct {
	ReviewWords  *int `yaml:"review_words"`
	Requirements *int `yaml:"requirements"`
}

// Negative names every limit set below zero (REQ-CHK-011).
func (l Limits) Negative() []string {
	var out []string
	if l.ReviewWords != nil && *l.ReviewWords < 0 {
		out = append(out, "review_words")
	}
	if l.Requirements != nil && *l.Requirements < 0 {
		out = append(out, "requirements")
	}
	return out
}

type Header struct {
	ID        string   `yaml:"id"`
	Title     string   `yaml:"title"`
	Status    string   `yaml:"status"`
	Owner     string   `yaml:"owner"`
	Date      string   `yaml:"date"`
	Decisions []string `yaml:"decisions"`
	Limits    Limits   `yaml:"limits"`
}

type Requirement struct {
	ID   string
	Text string
	Line int
}

type Scenario struct {
	ID     string
	Title  string
	Covers []string
	Line   int
}

type Spec struct {
	Path         string
	Header       Header
	Requirements []Requirement
	Scenarios    []Scenario
	Raw          string
	ReviewWords  int // words in the Requirements section, its heading excluded
	reqLine      int // line of the Requirements heading
}

var (
	specID      = regexp.MustCompile(`^SPEC-[a-z0-9]+(-[a-z0-9]+)*$`)
	statuses    = []string{"draft", "ruled", "building", "done", "retired"}
	sections    = []string{"Intent", "Not in scope", "Requirements", "Scenarios"}
	heading2    = regexp.MustCompile(`^##\s+(.+?)\s*$`)
	heading3    = regexp.MustCompile(`^###\s+(.+?)\s*$`)
	reqItem     = regexp.MustCompile(`^\s*[-*]\s+\*\*(REQ-[A-Z][A-Z0-9]*-\d{3})\*\*:?\s*(.*)$`)
	looseReq    = regexp.MustCompile(`^\s*[-*]\s+\*\*REQ`)
	scenarioH   = regexp.MustCompile(`^(SCN-\d{3}):\s*(.+)$`)
	ReqIDs      = regexp.MustCompile(`REQ-[A-Z][A-Z0-9]*-\d{3}`)
	shall       = regexp.MustCompile(`\bshall\b`)
	earsOpening = regexp.MustCompile(`^(The|When|While|If|Where)\b`)
)

// Parse reads a spec and returns it with every problem found in the file itself.
// Cross-file checks (unique IDs, decision references) are the caller's job.
func Parse(path, text string) (*Spec, []doc.Problem) {
	var probs []doc.Problem
	bad := func(line int, format string, args ...any) {
		probs = append(probs, doc.Problem{File: path, Line: line, Msg: fmt.Sprintf(format, args...)})
	}
	d, err := doc.Split(path, text)
	if err != nil {
		bad(1, "%v", err)
		return nil, probs
	}
	s := &Spec{Path: path, Raw: text}
	if err := d.DecodeHeader(&s.Header); err != nil {
		bad(1, "%v", err)
	}
	h := s.Header
	for _, f := range []struct{ name, val string }{{"id", h.ID}, {"title", h.Title}, {"status", h.Status}, {"owner", h.Owner}, {"date", h.Date}} {
		if f.val == "" {
			bad(1, "header is missing %q", f.name)
		}
	}
	if h.ID != "" && !specID.MatchString(h.ID) {
		bad(1, "id %q must be SPEC- followed by lowercase words joined by hyphens", h.ID)
	}
	if h.Status != "" && !contains(statuses, h.Status) {
		bad(1, "status %q must be one of %s", h.Status, strings.Join(statuses, ", "))
	}

	// Walk the body, tracking the current level-2 section.
	section := ""
	sectionLine := map[string]int{}
	var order []string
	var cur *Scenario
	var curGWT map[string]bool
	closeScenario := func() {
		if cur == nil {
			return
		}
		if len(cur.Covers) == 0 {
			bad(cur.Line, "%s has no Covers: line listing requirement IDs", cur.ID)
		}
		for _, k := range []string{"Given", "When", "Then"} {
			if !curGWT[k] {
				bad(cur.Line, "%s has no %s line", cur.ID, k)
			}
		}
		s.Scenarios = append(s.Scenarios, *cur)
		cur = nil
	}
	seenReq := map[string]int{}
	seenScn := map[string]int{}
	for _, ln := range d.Lines() {
		if m := heading2.FindStringSubmatch(ln.Text); m != nil && !strings.HasPrefix(ln.Text, "###") {
			closeScenario()
			section = m[1]
			if _, dup := sectionLine[section]; !dup {
				sectionLine[section] = ln.N
				order = append(order, section)
			}
			continue
		}
		switch section {
		case "Requirements":
			s.ReviewWords += len(strings.Fields(ln.Text))
			if m := reqItem.FindStringSubmatch(ln.Text); m != nil {
				id, sentence := m[1], strings.TrimSpace(m[2])
				if prev, dup := seenReq[id]; dup {
					bad(ln.N, "%s is defined twice (first on line %d)", id, prev)
				}
				seenReq[id] = ln.N
				if !shall.MatchString(sentence) {
					bad(ln.N, "%s must say what the system shall do (no \"shall\")", id)
				}
				if !earsOpening.MatchString(sentence) {
					bad(ln.N, "%s must start with an EARS opening: The, When, While, If or Where", id)
				}
				s.Requirements = append(s.Requirements, Requirement{ID: id, Text: sentence, Line: ln.N})
			} else if looseReq.MatchString(ln.Text) {
				bad(ln.N, "requirement ID must look like **REQ-AREA-001**")
			}
		case "Scenarios":
			if m := heading3.FindStringSubmatch(ln.Text); m != nil {
				closeScenario()
				sm := scenarioH.FindStringSubmatch(m[1])
				if sm == nil {
					bad(ln.N, "scenario heading must look like ### SCN-001: title")
					continue
				}
				if prev, dup := seenScn[sm[1]]; dup {
					bad(ln.N, "%s is defined twice (first on line %d)", sm[1], prev)
				}
				seenScn[sm[1]] = ln.N
				cur = &Scenario{ID: sm[1], Title: sm[2], Line: ln.N}
				curGWT = map[string]bool{}
				continue
			}
			if cur == nil {
				continue
			}
			t := strings.TrimSpace(ln.Text)
			if strings.HasPrefix(t, "Covers:") {
				cur.Covers = append(cur.Covers, ReqIDs.FindAllString(t, -1)...)
			}
			for _, k := range []string{"Given", "When", "Then"} {
				if strings.HasPrefix(t, k+" ") || t == k {
					curGWT[k] = true
				}
			}
		}
	}
	closeScenario()

	// Required sections, in order (REQ-FMT-004). Other sections may sit around them.
	last := 0
	for _, name := range sections {
		ln, ok := sectionLine[name]
		if !ok {
			bad(0, "missing section ## %s", name)
			continue
		}
		if ln < last {
			bad(ln, "section ## %s is out of order (want %s)", name, strings.Join(sections, ", "))
		}
		last = ln
	}

	s.reqLine = sectionLine["Requirements"]
	for _, name := range h.Limits.Negative() {
		bad(1, "limits.%s must be 0 (off) or more", name)
	}

	// Coverage within the spec (REQ-CHK-003, REQ-CHK-004).
	covered := map[string]bool{}
	for _, sc := range s.Scenarios {
		for _, id := range sc.Covers {
			if _, ok := seenReq[id]; !ok {
				bad(sc.Line, "%s covers %s, which this spec doesn't define", sc.ID, id)
			}
			covered[id] = true
		}
	}
	for _, r := range s.Requirements {
		if !covered[r.ID] {
			bad(r.Line, "%s is covered by no scenario", r.ID)
		}
	}
	return s, probs
}

// CheckSize applies the size limits (REQ-FMT-008, REQ-FMT-012, REQ-FMT-013). A limit the
// spec's header sets wins over the project's (REQ-CHK-010); unset limits take the defaults.
func (s *Spec) CheckSize(project Limits) []doc.Problem {
	pick := func(spec, proj *int, def int) int {
		switch {
		case spec != nil:
			return *spec
		case proj != nil:
			return *proj
		}
		return def
	}
	var probs []doc.Problem
	words := pick(s.Header.Limits.ReviewWords, project.ReviewWords, DefaultReviewWords)
	if words > 0 && s.ReviewWords > words {
		probs = append(probs, doc.Problem{File: s.Path, Line: s.reqLine, Msg: fmt.Sprintf(
			"Requirements section has %d words; the limit is %d. Split the spec, or set limits.review_words deliberately",
			s.ReviewWords, words)})
	}
	reqs := pick(s.Header.Limits.Requirements, project.Requirements, 0)
	if reqs > 0 && len(s.Requirements) > reqs {
		probs = append(probs, doc.Problem{File: s.Path, Line: s.reqLine, Msg: fmt.Sprintf(
			"spec has %d requirements; the limit is %d. Split the spec, or set limits.requirements deliberately",
			len(s.Requirements), reqs)})
	}
	return probs
}

func contains(list []string, v string) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}
