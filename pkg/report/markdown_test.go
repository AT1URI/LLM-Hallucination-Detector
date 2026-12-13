package report

import (
	"strings"
	"testing"
)

func TestMarkdownTable_Render(t *testing.T) {
	tbl := MarkdownTable{
		Headers: []string{"Claim ID", "Status", "Confidence"},
		Rows: [][]string{
			{"c-001", "VERIFIED", "0.95"},
			{"c-002", "HALLUCINATION", "0.12"},
		},
	}

	out := tbl.Render()
	if !strings.Contains(out, "| Claim ID | Status | Confidence |") {
		t.Fatalf("expected header line in output, got: %s", out)
	}
	if !strings.Contains(out, "| --- | --- | --- |") {
		t.Fatalf("expected separator line in output, got: %s", out)
	}
	if !strings.Contains(out, "| c-001 | VERIFIED | 0.95 |") {
		t.Fatalf("expected row 1 in output, got: %s", out)
	}
	if tbl.RowCount() != 2 {
		t.Fatalf("expected 2 rows, got %d", tbl.RowCount())
	}

	// Empty table
	empty := MarkdownTable{}
	if empty.Render() != "" {
		t.Fatalf("expected empty string for table without headers, got: %s", empty.Render())
	}
}

func TestMarkdownTable_EscapingAndColumnNormalization(t *testing.T) {
	tbl := MarkdownTable{
		Headers: []string{"Col|A", "Col\nB", "Col C"},
		Rows: [][]string{
			{"val|1", "line1\nline2"},
			{"x", "y", "z", "extra"},
		},
	}

	out := tbl.Render()
	lines := strings.Split(strings.TrimSuffix(out, "\n"), "\n")
	if len(lines) != 4 {
		t.Fatalf("expected 4 rendered lines, got %d:\n%s", len(lines), out)
	}
	if lines[0] != `| Col\|A | Col B | Col C |` {
		t.Fatalf("unexpected header line: %s", lines[0])
	}
	if lines[2] != `| val\|1 | line1 line2 |  |` {
		t.Fatalf("unexpected padded/escaped row 1: %s", lines[2])
	}
	if lines[3] != `| x | y | z |` {
		t.Fatalf("unexpected truncated row 2: %s", lines[3])
	}
}
