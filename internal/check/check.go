// Package check runs every Roux check over a project: each spec and decision on its own,
// then the checks that span files (unique IDs, references, test tracing).
package check

import (
	"bytes"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/Noladev/firstroux/internal/decision"
	"github.com/Noladev/firstroux/internal/doc"
	"github.com/Noladev/firstroux/internal/spec"
)

// Project is everything roux check found under a root.
type Project struct {
	Root      string
	Specs     []*spec.Spec
	Decisions []*decision.Decision
	Problems  []doc.Problem
	Untested  []spec.Requirement // filled only when tracing
	Waiting   int                // requirements whose task isn't done, so not due a test yet
	HasTasks  bool               // some spec has a Tasks section
	Traced    bool
}

// Load reads and checks every spec under root/specs and every decision under root/decisions.
// Files whose names start with "_" (templates) and README.md are skipped.
func Load(root string) (*Project, error) {
	p := &Project{Root: root}
	limits, err := p.loadConfig()
	if err != nil {
		return nil, err
	}
	specFiles, err := markdownFiles(filepath.Join(root, "specs"))
	if err != nil {
		return nil, err
	}
	decFiles, err := markdownFiles(filepath.Join(root, "decisions"))
	if err != nil {
		return nil, err
	}
	for _, f := range specFiles {
		text, err := os.ReadFile(f)
		if err != nil {
			return nil, err
		}
		s, probs := spec.Parse(rel(root, f), string(text))
		p.Problems = append(p.Problems, probs...)
		if s != nil {
			p.Problems = append(p.Problems, s.CheckSize(limits)...)
			p.Specs = append(p.Specs, s)
		}
	}
	for _, f := range decFiles {
		text, err := os.ReadFile(f)
		if err != nil {
			return nil, err
		}
		d, probs := decision.Parse(rel(root, f), string(text))
		p.Problems = append(p.Problems, probs...)
		if d != nil {
			p.Decisions = append(p.Decisions, d)
		}
	}
	p.crossCheck()
	return p, nil
}

// ConfigFile is the optional project configuration at the root (REQ-CHK-010).
const ConfigFile = "roux.yaml"

type config struct {
	Limits spec.Limits `yaml:"limits"`
}

// loadConfig reads roux.yaml if present. Problems in it are reported like any file's
// (REQ-CHK-011); a broken config falls back to the default limits.
func (p *Project) loadConfig() (spec.Limits, error) {
	text, err := os.ReadFile(filepath.Join(p.Root, ConfigFile))
	if os.IsNotExist(err) {
		return spec.Limits{}, nil
	}
	if err != nil {
		return spec.Limits{}, err
	}
	var c config
	dec := yaml.NewDecoder(bytes.NewReader(text))
	dec.KnownFields(true)
	if err := dec.Decode(&c); err != nil && err != io.EOF {
		msg := strings.TrimPrefix(err.Error(), "yaml: unmarshal errors:")
		p.bad(ConfigFile, 0, "%s", strings.Join(strings.Fields(msg), " "))
		return spec.Limits{}, nil
	}
	if bad := c.Limits.Negative(); len(bad) > 0 {
		for _, name := range bad {
			p.bad(ConfigFile, 0, "limits.%s must be 0 (off) or more", name)
		}
		return spec.Limits{}, nil
	}
	return c.Limits, nil
}

func (p *Project) bad(file string, line int, format string, args ...any) {
	p.Problems = append(p.Problems, doc.Problem{File: file, Line: line, Msg: fmt.Sprintf(format, args...)})
}

// crossCheck enforces what no single file can: unique IDs and resolvable references.
func (p *Project) crossCheck() {
	specIDs := map[string]string{}
	reqIDs := map[string]string{}
	for _, s := range p.Specs {
		if id := s.Header.ID; id != "" {
			if prev, dup := specIDs[id]; dup {
				p.bad(s.Path, 1, "spec id %s is already used by %s", id, prev)
			} else {
				specIDs[id] = s.Path
			}
		}
		for _, r := range s.Requirements {
			if prev, dup := reqIDs[r.ID]; dup && prev != s.Path {
				p.bad(s.Path, r.Line, "%s is already defined in %s; requirement IDs must be unique across the project", r.ID, prev)
			} else {
				reqIDs[r.ID] = s.Path
			}
		}
	}
	decIDs := map[string]string{}
	decStatus := map[string]string{}
	for _, d := range p.Decisions {
		if id := d.Header.ID; id != "" {
			if prev, dup := decIDs[id]; dup {
				p.bad(d.Path, 1, "decision id %s is already used by %s", id, prev)
			} else {
				decIDs[id] = d.Path
				decStatus[id] = d.Header.Status
			}
		}
	}
	for _, s := range p.Specs {
		for _, ref := range s.Header.Decisions {
			if _, ok := decIDs[ref]; !ok {
				p.bad(s.Path, 1, "references decision %s, which doesn't exist under decisions/", ref)
			} else if st := decStatus[ref]; st == "rejected" || st == "superseded" {
				p.bad(s.Path, 1, "rests on decision %s, which is %s; point it at the decision that replaced it", ref, st)
			}
		}
	}
}

// Requirement IDs as they appear in test files.
var reqInTest = regexp.MustCompile(`REQ-[A-Z][A-Z0-9]*-\d{3}`)

// Trace scans test files under dir for requirement IDs (REQ-TRC-001). It records every
// requirement no test names, and reports every ID a test names that no spec defines.
func (p *Project) Trace(dir string) error {
	p.Traced = true
	named, where, err := p.scanTests(dir)
	if err != nil {
		return err
	}
	defined := map[string]bool{}
	for _, s := range p.Specs {
		waiting := s.Waiting() // REQ-TSK-007
		p.HasTasks = p.HasTasks || s.HasTasks
		for _, r := range s.Requirements {
			defined[r.ID] = true
			switch {
			case waiting[r.ID]:
				p.Waiting++
			case len(named[r.ID]) == 0:
				p.Untested = append(p.Untested, r)
			}
		}
	}
	var unknown []string
	for id := range named {
		if !defined[id] {
			unknown = append(unknown, id)
		}
	}
	sort.Strings(unknown)
	for _, id := range unknown {
		w := where[id]
		p.bad(w.File, w.Line, "test names %s, which no spec defines", id)
	}
	return nil
}

// TestFiles maps each requirement ID named in a test file under dir to the files naming it,
// as paths relative to the project root, sorted (REQ-TRM-002). It reads the same files
// Trace does (REQ-TRM-003).
func (p *Project) TestFiles(dir string) (map[string][]string, error) {
	named, _, err := p.scanTests(dir)
	return named, err
}

// scanTests reads the test files under dir (REQ-TRC-003). It returns, for each requirement
// ID they name, the files naming it in sorted order, and where the ID first appears.
func (p *Project) scanTests(dir string) (map[string][]string, map[string]doc.Problem, error) {
	named := map[string][]string{}
	where := map[string]doc.Problem{}
	err := filepath.WalkDir(dir, func(path string, e fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if e.IsDir() {
			// Hidden folders (.git, and .gumbo holding dispatch worktrees) aren't the project's tests.
			if path != dir && strings.HasPrefix(e.Name(), ".") {
				return filepath.SkipDir
			}
			switch e.Name() {
			case "node_modules", "vendor", "testdata":
				return filepath.SkipDir
			}
			return nil
		}
		if !isTestFile(e.Name()) {
			return nil
		}
		text, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		file := rel(p.Root, path)
		for i, line := range strings.Split(string(text), "\n") {
			for _, id := range reqInTest.FindAllString(line, -1) {
				if _, seen := where[id]; !seen {
					where[id] = doc.Problem{File: file, Line: i + 1}
				}
				if got := named[id]; len(got) == 0 || got[len(got)-1] != file {
					named[id] = append(named[id], file)
				}
			}
		}
		return nil
	})
	if err != nil {
		return nil, nil, err
	}
	for _, files := range named {
		sort.Strings(files)
	}
	return named, where, nil
}

func isTestFile(name string) bool {
	return strings.Contains(name, "_test.") || strings.Contains(name, ".test.") ||
		strings.Contains(name, ".spec.") || strings.HasPrefix(name, "test_")
}

// OK reports whether the project passed: no problems and, when tracing, nothing untested.
func (p *Project) OK() bool {
	return len(p.Problems) == 0 && len(p.Untested) == 0
}

func markdownFiles(dir string) ([]string, error) {
	var out []string
	err := filepath.WalkDir(dir, func(path string, e fs.DirEntry, err error) error {
		if err != nil {
			if os.IsNotExist(err) && path == dir {
				return filepath.SkipDir
			}
			return err
		}
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(name, ".md") || strings.HasPrefix(name, "_") || strings.EqualFold(name, "README.md") {
			return nil
		}
		out = append(out, path)
		return nil
	})
	sort.Strings(out)
	return out, err
}

func rel(root, path string) string {
	if r, err := filepath.Rel(root, path); err == nil {
		return filepath.ToSlash(r)
	}
	return filepath.ToSlash(path)
}
