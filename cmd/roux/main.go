// Command roux checks Roux specs and decision records and bundles spec packets.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/Noladev/firstroux/internal/check"
	"github.com/Noladev/firstroux/internal/packet"
)

var version = "dev"

const usage = `roux: executable design specs and stack decisions.

Usage:
  roux check [--root DIR] [--trace DIR]   check every spec and decision; exit 1 on any problem
  roux packet SPEC [--root DIR] [-o FILE] bundle a spec, its decisions and check commands
  roux tasks SPEC [--root DIR]            print a spec's tasks as JSON, each with a prompt to build it
  roux trace SPEC [--root DIR] [--tests DIR]  print which test files cover each requirement of a spec
  roux version
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return 2
	}
	switch args[0] {
	case "check":
		return cmdCheck(args[1:], stdout, stderr)
	case "packet":
		return cmdPacket(args[1:], stdout, stderr)
	case "tasks":
		return cmdTasks(args[1:], stdout, stderr)
	case "trace":
		return cmdTrace(args[1:], stdout, stderr)
	case "version", "--version":
		fmt.Fprintln(stdout, "roux", version)
		return 0
	case "help", "-h", "--help":
		fmt.Fprint(stdout, usage)
		return 0
	}
	fmt.Fprintf(stderr, "roux: unknown command %q\n\n%s", args[0], usage)
	return 2
}

func cmdCheck(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("check", flag.ContinueOnError)
	fs.SetOutput(stderr)
	root := fs.String("root", ".", "project root holding specs/ and decisions/")
	trace := fs.String("trace", "", "directory of tests to trace requirement IDs through")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	p, err := check.Load(*root)
	if err != nil {
		fmt.Fprintln(stderr, "roux check:", err)
		return 2
	}
	if *trace != "" {
		if err := p.Trace(*trace); err != nil {
			fmt.Fprintln(stderr, "roux check:", err)
			return 2
		}
	}
	for _, d := range p.Decisions {
		if len(d.Header.Options) == 0 {
			continue
		}
		fmt.Fprintf(stdout, "%s %s (%s)\n", d.Header.ID, d.Header.Title, d.Header.Status)
		for _, t := range d.Totals() {
			mark := ""
			if t.Option.ID == d.Header.Verdict {
				mark = "  <- verdict"
			}
			if t.Excluded {
				fmt.Fprintf(stdout, "  %-4s %-30s  excluded (fails %v)%s\n", t.Option.ID, t.Option.Name, t.Failed, mark)
			} else {
				fmt.Fprintf(stdout, "  %-4s %-30s %6.1f / 100%s\n", t.Option.ID, t.Option.Name, t.Score, mark)
			}
		}
	}
	for _, pr := range p.Problems {
		fmt.Fprintln(stdout, pr)
	}
	for _, r := range p.Untested {
		fmt.Fprintf(stdout, "untested: %s (defined at line %d)\n", r.ID, r.Line)
	}
	reqs := 0
	for _, s := range p.Specs {
		reqs += len(s.Requirements)
	}
	summary := fmt.Sprintf("%d specs, %d requirements, %d decisions: %d problems", len(p.Specs), reqs, len(p.Decisions), len(p.Problems))
	if p.Traced {
		summary += fmt.Sprintf(", %d untested", len(p.Untested))
		if p.HasTasks {
			summary += fmt.Sprintf(", %d waiting on tasks", p.Waiting) // REQ-TSK-008
		}
	}
	fmt.Fprintln(stdout, summary)
	if !p.OK() {
		return 1
	}
	return 0
}

func cmdPacket(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("packet", flag.ContinueOnError)
	fs.SetOutput(stderr)
	root := fs.String("root", ".", "project root holding specs/ and decisions/")
	out := fs.String("o", "", "write the packet to this file instead of stdout")
	// Accept the spec before or after the flags.
	var ref string
	if len(args) > 0 && len(args[0]) > 0 && args[0][0] != '-' {
		ref, args = args[0], args[1:]
	}
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if ref == "" && fs.NArg() > 0 {
		ref = fs.Arg(0)
	}
	if ref == "" {
		fmt.Fprintln(stderr, "roux packet: name a spec by id or path")
		return 2
	}
	p, err := check.Load(*root)
	if err != nil {
		fmt.Fprintln(stderr, "roux packet:", err)
		return 2
	}
	s, err := packet.Find(p, ref)
	if err != nil {
		fmt.Fprintln(stderr, "roux packet:", err)
		return 1
	}
	text, err := packet.Build(p, s)
	if err != nil {
		fmt.Fprintln(stderr, "roux packet:", err)
		return 1
	}
	if *out == "" {
		fmt.Fprint(stdout, text)
		return 0
	}
	if err := os.WriteFile(*out, []byte(text), 0o644); err != nil {
		fmt.Fprintln(stderr, "roux packet:", err)
		return 1
	}
	fmt.Fprintf(stdout, "wrote %s\n", *out)
	return 0
}

// cmdTasks prints a spec's tasks as JSON (REQ-TSK-009 to REQ-TSK-011). A spec with problems
// in its own file fails, so a dispatcher never builds from a broken task list.
func cmdTasks(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("tasks", flag.ContinueOnError)
	fs.SetOutput(stderr)
	root := fs.String("root", ".", "project root holding specs/ and decisions/")
	var ref string
	if len(args) > 0 && len(args[0]) > 0 && args[0][0] != '-' {
		ref, args = args[0], args[1:]
	}
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if ref == "" && fs.NArg() > 0 {
		ref = fs.Arg(0)
	}
	if ref == "" {
		fmt.Fprintln(stderr, "roux tasks: name a spec by id or path")
		return 2
	}
	p, err := check.Load(*root)
	if err != nil {
		fmt.Fprintln(stderr, "roux tasks:", err)
		return 2
	}
	s, err := packet.Find(p, ref)
	if err != nil {
		fmt.Fprintln(stderr, "roux tasks:", err)
		return 1
	}
	broken := false
	for _, pr := range p.Problems {
		if pr.File == s.Path {
			fmt.Fprintln(stderr, pr)
			broken = true
		}
	}
	if broken {
		fmt.Fprintf(stderr, "roux tasks: %s has problems; fix them first\n", s.Path)
		return 1
	}
	b, _ := json.MarshalIndent(packet.Tasks(s), "", "  ")
	fmt.Fprintln(stdout, string(b))
	return 0
}

// cmdTrace prints, for one spec, the test files that name each requirement (REQ-TRM-001 to
// REQ-TRM-005). It only reports: gaps don't fail it, `roux check --trace` is the gate.
func cmdTrace(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("trace", flag.ContinueOnError)
	fs.SetOutput(stderr)
	root := fs.String("root", ".", "project root holding specs/ and decisions/")
	tests := fs.String("tests", "", "directory of tests to read (default: the project root)")
	var ref string
	if len(args) > 0 && len(args[0]) > 0 && args[0][0] != '-' {
		ref, args = args[0], args[1:]
	}
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if ref == "" && fs.NArg() > 0 {
		ref = fs.Arg(0)
	}
	if ref == "" {
		fmt.Fprintln(stderr, "roux trace: name a spec by id or path")
		return 2
	}
	p, err := check.Load(*root)
	if err != nil {
		fmt.Fprintln(stderr, "roux trace:", err)
		return 2
	}
	s, err := packet.Find(p, ref)
	if err != nil {
		fmt.Fprintln(stderr, "roux trace:", err)
		return 2
	}
	dir := *tests
	if dir == "" {
		dir = *root
	}
	files, err := p.TestFiles(dir)
	if err != nil {
		fmt.Fprintln(stderr, "roux trace:", err)
		return 2
	}
	open := map[string]string{} // requirement -> its task, when that task isn't done
	for _, t := range s.Tasks {
		if !t.Done {
			for _, id := range t.Covers {
				open[id] = t.ID
			}
		}
	}
	fmt.Fprintln(stdout, "| Requirement | Tests |")
	fmt.Fprintln(stdout, "|---|---|")
	for _, r := range s.Requirements {
		cell := "untested"
		if fl := files[r.ID]; len(fl) > 0 {
			cell = strings.Join(fl, ", ")
		} else if task, ok := open[r.ID]; ok {
			cell = "waiting on " + task
		}
		fmt.Fprintf(stdout, "| %s | %s |\n", r.ID, cell)
	}
	return 0
}
