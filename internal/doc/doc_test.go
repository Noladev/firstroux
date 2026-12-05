package doc

import (
	"strings"
	"testing"
)

// Covers REQ-FMT-001: the header is split from the body, whatever the line endings.
func TestSplit(t *testing.T) {
	d, err := Split("x.md", "---\r\nid: a\r\n---\r\n\r\nbody\r\n")
	if err != nil {
		t.Fatal(err)
	}
	if d.Header != "id: a" || d.BodyStart != 4 || !strings.HasPrefix(d.Body, "\nbody") {
		t.Fatalf("got header %q body %q start %d", d.Header, d.Body, d.BodyStart)
	}
	for _, bad := range []string{"no header\n", "---\nid: a\n"} {
		if _, err := Split("x.md", bad); err == nil {
			t.Errorf("Split(%q) succeeded, want an error", bad)
		}
	}
}

// Header errors name the line in the file, not the line inside the header.
func TestDecodeHeaderReportsFileLines(t *testing.T) {
	d, _ := Split("x.md", "---\nid: a\nnope: b\n---\n")
	var v struct {
		ID string `yaml:"id"`
	}
	err := d.DecodeHeader(&v)
	if err == nil || !strings.Contains(err.Error(), "line 3") {
		t.Fatalf("want an error naming line 3, got %v", err)
	}
}
