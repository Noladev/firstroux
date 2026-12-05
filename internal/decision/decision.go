// Package decision parses and checks one Roux decision record and recomputes its scores,
// so a total can never be quietly edited to favour an option (see specs/roux-formats.md).
package decision

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/Noladev/firstroux/internal/doc"
)

type Gate struct {
	ID   string `yaml:"id"`
	Text string `yaml:"text"`
}

type Criterion struct {
	ID     string `yaml:"id"`
	Text   string `yaml:"text"`
	Weight int    `yaml:"weight"`
}

type Option struct {
	ID     string            `yaml:"id"`
	Name   string            `yaml:"name"`
	Gates  map[string]string `yaml:"gates"`
	Scores map[string]int    `yaml:"scores"`
}

type Header struct {
	ID             string      `yaml:"id"`
	Title          string      `yaml:"title"`
	Status         string      `yaml:"status"`
	Date           string      `yaml:"date"`
	CriteriaLocked string      `yaml:"criteria_locked"`
	Gates          []Gate      `yaml:"gates"`
	Criteria       []Criterion `yaml:"criteria"`
	Options        []Option    `yaml:"options"`
	Verdict        string      `yaml:"verdict"`
	VerdictReason  string      `yaml:"verdict_reason"`
	RuledBy        string      `yaml:"ruled_by"`
	Ruled          string      `yaml:"ruled"`
	EnforcedBy     []string    `yaml:"enforced_by"`
	SupersededBy   string      `yaml:"superseded_by"`
}

type Decision struct {
	Path   string
	Header Header
	Raw    string
}

// Total is one option's recomputed result.
type Total struct {
	Option   Option
	Score    float64 // weighted, out of 100
	Excluded bool    // failed a gate
	Failed   []string
}

var (
	decisionID = regexp.MustCompile(`^D-\d{4}$`)
	statuses   = []string{"framing", "scoring", "proposed", "ruled", "superseded", "rejected"}
)

const dateLayout = "2006-01-02"

// Parse reads a decision and returns it with every problem found in the file itself.
func Parse(path, text string) (*Decision, []doc.Problem) {
	var probs []doc.Problem
	bad := func(format string, args ...any) {
		probs = append(probs, doc.Problem{File: path, Line: 1, Msg: fmt.Sprintf(format, args...)})
	}
	d, err := doc.Split(path, text)
	if err != nil {
		bad("%v", err)
		return nil, probs
	}
	dec := &Decision{Path: path, Raw: text}
	if err := d.DecodeHeader(&dec.Header); err != nil {
		bad("%v", err)
	}
	h := dec.Header

	for _, f := range []struct{ name, val string }{{"id", h.ID}, {"title", h.Title}, {"status", h.Status}, {"date", h.Date}} {
		if f.val == "" {
			bad("header is missing %q", f.name)
		}
	}
	// While framing, criteria aren't locked and nothing is scored yet (REQ-DEC-001, REQ-DEC-013).
	if h.Status == "framing" {
		if len(h.Options) > 0 {
			bad("a decision being framed has no options yet: the owner locks the criteria first, then options are scored")
		}
	} else if h.CriteriaLocked == "" {
		bad("header is missing \"criteria_locked\"")
	}
	if len(h.Gates) == 0 {
		bad("header is missing \"gates\" (use at least one must-have)")
	}
	if len(h.Criteria) == 0 {
		bad("header is missing \"criteria\"")
	}
	if h.ID != "" && !decisionID.MatchString(h.ID) {
		bad("id %q must be D- followed by four digits", h.ID)
	}
	if h.Status != "" && !contains(statuses, h.Status) {
		bad("status %q must be one of %s", h.Status, strings.Join(statuses, ", "))
	}
	for _, f := range []struct{ name, val string }{{"date", h.Date}, {"criteria_locked", h.CriteriaLocked}, {"ruled", h.Ruled}} {
		if f.val != "" {
			if _, err := time.Parse(dateLayout, f.val); err != nil {
				bad("%s %q must be a date like 2026-12-05", f.name, f.val)
			}
		}
	}

	// Weights (REQ-DEC-004).
	sum := 0
	ids := map[string]bool{}
	for _, c := range h.Criteria {
		if c.ID == "" || ids[c.ID] {
			bad("criterion IDs must be present and unique (got %q)", c.ID)
		}
		ids[c.ID] = true
		if c.Weight <= 0 {
			bad("criterion %s weight must be a positive integer", c.ID)
		}
		sum += c.Weight
	}
	if len(h.Criteria) > 0 && sum != 100 {
		bad("criteria weights sum to %d; they must sum to 100", sum)
	}
	for _, g := range h.Gates {
		if g.ID == "" || ids[g.ID] {
			bad("gate IDs must be present and unique (got %q)", g.ID)
		}
		ids[g.ID] = true
	}

	// Options (REQ-DEC-005).
	optIDs := map[string]bool{}
	for _, o := range h.Options {
		if o.ID == "" || optIDs[o.ID] {
			bad("option IDs must be present and unique (got %q)", o.ID)
		}
		optIDs[o.ID] = true
		for _, g := range h.Gates {
			v, ok := o.Gates[g.ID]
			if !ok {
				bad("option %s doesn't say whether it passes gate %s", o.ID, g.ID)
			} else if v != "pass" && v != "fail" {
				bad("option %s gate %s must be pass or fail, got %q", o.ID, g.ID, v)
			}
		}
		for k := range o.Gates {
			if !hasGate(h.Gates, k) {
				bad("option %s marks unknown gate %s", o.ID, k)
			}
		}
		for _, c := range h.Criteria {
			v, ok := o.Scores[c.ID]
			if !ok {
				bad("option %s has no score for %s", o.ID, c.ID)
			} else if v < 0 || v > 5 {
				bad("option %s score for %s must be 0-5, got %d", o.ID, c.ID, v)
			}
		}
		for k := range o.Scores {
			if !hasCriterion(h.Criteria, k) {
				bad("option %s scores unknown criterion %s", o.ID, k)
			}
		}
	}

	// Verdict (REQ-DEC-007).
	if h.Status == "proposed" || h.Status == "ruled" {
		if h.Verdict == "" {
			bad("a %s decision must name a verdict", h.Status)
		} else if !optIDs[h.Verdict] {
			bad("verdict %q is not one of the options", h.Verdict)
		} else {
			totals := dec.Totals()
			for _, t := range totals {
				if t.Option.ID == h.Verdict && t.Excluded {
					bad("verdict %s is not eligible: it fails gate %s", h.Verdict, strings.Join(t.Failed, ", "))
				}
			}
			// Overriding the ranking is allowed, but only out loud (REQ-DEC-011).
			if len(totals) > 0 && !totals[0].Excluded && totals[0].Option.ID != h.Verdict &&
				scoreOf(totals, h.Verdict) < totals[0].Score && strings.TrimSpace(h.VerdictReason) == "" {
				bad("verdict %s isn't the top-ranked option (%s scores %.1f); give a verdict_reason for overriding the ranking",
					h.Verdict, totals[0].Option.ID, totals[0].Score)
			}
		}
	}

	// Supersession (REQ-DEC-012).
	if h.Status == "superseded" {
		if h.SupersededBy == "" {
			bad("a superseded decision must name superseded_by, the decision that replaced it")
		} else if !decisionID.MatchString(h.SupersededBy) {
			bad("superseded_by %q must be a decision id like D-0002", h.SupersededBy)
		}
	}

	// Ruling (REQ-DEC-008).
	if h.Status == "ruled" {
		if h.RuledBy == "" {
			bad("a ruled decision must name ruled_by")
		}
		if h.Ruled == "" {
			bad("a ruled decision must give the date it was ruled")
		} else if locked, err1 := time.Parse(dateLayout, h.CriteriaLocked); err1 == nil {
			if ruled, err2 := time.Parse(dateLayout, h.Ruled); err2 == nil && ruled.Before(locked) {
				bad("ruled %s is earlier than criteria_locked %s: criteria must be locked before ruling", h.Ruled, h.CriteriaLocked)
			}
		}
		if len(h.EnforcedBy) == 0 {
			bad("a ruled decision must name at least one enforced_by check or rule")
		}
	}
	return dec, probs
}

// Totals recomputes every option's weighted score out of 100 (REQ-DEC-006), highest first.
// Options that fail a gate are marked excluded and sorted last.
func (d *Decision) Totals() []Total {
	var out []Total
	for _, o := range d.Header.Options {
		t := Total{Option: o}
		for _, c := range d.Header.Criteria {
			t.Score += float64(c.Weight*o.Scores[c.ID]) / 5
		}
		for _, g := range d.Header.Gates {
			if o.Gates[g.ID] != "pass" {
				t.Excluded = true
				t.Failed = append(t.Failed, g.ID)
			}
		}
		out = append(out, t)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Excluded != out[j].Excluded {
			return !out[i].Excluded
		}
		return out[i].Score > out[j].Score
	})
	return out
}

func scoreOf(ts []Total, id string) float64 {
	for _, t := range ts {
		if t.Option.ID == id {
			return t.Score
		}
	}
	return 0
}

func hasGate(gs []Gate, id string) bool {
	for _, g := range gs {
		if g.ID == id {
			return true
		}
	}
	return false
}

func hasCriterion(cs []Criterion, id string) bool {
	for _, c := range cs {
		if c.ID == id {
			return true
		}
	}
	return false
}

func contains(list []string, v string) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}
