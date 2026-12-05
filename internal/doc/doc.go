// Package doc splits Roux documents into a YAML header and a Markdown body, and defines
// the Problem type every check reports.
package doc

import (
	"bytes"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

// Problem is one thing wrong with one file. Line is 1-based; 0 means the whole file.
type Problem struct {
	File string
	Line int
	Msg  string
}

func (p Problem) String() string {
	if p.Line > 0 {
		return fmt.Sprintf("%s:%d: %s", p.File, p.Line, p.Msg)
	}
	return fmt.Sprintf("%s: %s", p.File, p.Msg)
}

// Doc is a parsed document: its raw header, its body, and the line the body starts on.
type Doc struct {
	Path      string
	Header    string
	Body      string
	BodyStart int // 1-based line number of the first body line
}

// Split separates the YAML header (between the first two `---` lines) from the body.
func Split(path, text string) (*Doc, error) {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	if !strings.HasPrefix(text, "---\n") {
		return nil, fmt.Errorf("must start with a --- YAML header")
	}
	rest := text[4:]
	end := strings.Index(rest, "\n---\n")
	if end < 0 {
		if strings.HasSuffix(rest, "\n---") {
			end = len(rest) - 4
		} else {
			return nil, fmt.Errorf("YAML header is not closed with ---")
		}
	}
	header := rest[:end]
	body := ""
	if end+5 <= len(rest) {
		body = rest[end+5:]
	}
	return &Doc{Path: path, Header: header, Body: body, BodyStart: strings.Count(header, "\n") + 4}, nil
}

// DecodeHeader decodes the header strictly: unknown fields are reported, not ignored.
func (d *Doc) DecodeHeader(v any) error {
	dec := yaml.NewDecoder(bytes.NewReader([]byte(d.Header)))
	dec.KnownFields(true)
	if err := dec.Decode(v); err != nil {
		return fmt.Errorf("header: %s", fileLines(err.Error()))
	}
	return nil
}

var yamlLine = regexp.MustCompile(`line (\d+)`)

// fileLines turns the YAML decoder's header-relative line numbers into file line numbers
// (the header starts on line 2, after the opening ---).
func fileLines(msg string) string {
	return yamlLine.ReplaceAllStringFunc(msg, func(m string) string {
		n, _ := strconv.Atoi(m[5:])
		return "line " + strconv.Itoa(n+1)
	})
}

// Lines returns the body's lines with their 1-based line numbers in the file.
func (d *Doc) Lines() []Line {
	var out []Line
	for i, l := range strings.Split(d.Body, "\n") {
		out = append(out, Line{N: d.BodyStart + i, Text: l})
	}
	return out
}

type Line struct {
	N    int
	Text string
}
