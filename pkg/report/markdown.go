package report

import (
	"strings"
)

// MarkdownTable represents a formatted GitHub-flavored markdown table.
type MarkdownTable struct {
	Headers []string
	Rows    [][]string
}

// escapeCell neutralizes pipes and newlines so a cell cannot break markdown table layout.
func escapeCell(cell string) string {
	cleaned := strings.ReplaceAll(cell, "\r\n", " ")
	cleaned = strings.ReplaceAll(cleaned, "\n", " ")
	cleaned = strings.ReplaceAll(cleaned, "\r", " ")
	return strings.ReplaceAll(cleaned, "|", `\|`)
}

// Render formats headers and rows into clean markdown table syntax.
func (t MarkdownTable) Render() string {
	if len(t.Headers) == 0 {
		return ""
	}

	colCount := len(t.Headers)
	escapedHeaders := make([]string, colCount)
	sep := make([]string, colCount)
	for i, h := range t.Headers {
		escapedHeaders[i] = escapeCell(h)
		sep[i] = "---"
	}

	var sb strings.Builder
	sb.WriteString("| " + strings.Join(escapedHeaders, " | ") + " |\n")
	sb.WriteString("| " + strings.Join(sep, " | ") + " |\n")

	for _, row := range t.Rows {
		normalized := make([]string, colCount)
		for i := 0; i < colCount && i < len(row); i++ {
			normalized[i] = escapeCell(row[i])
		}
		sb.WriteString("| " + strings.Join(normalized, " | ") + " |\n")
	}
	return sb.String()
}

// RowCount returns total data rows.
func (t MarkdownTable) RowCount() int {
	return len(t.Rows)
}
