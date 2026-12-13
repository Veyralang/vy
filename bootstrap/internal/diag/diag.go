package diag

import (
	"fmt"
	"strings"
)

// Span represents a source location range in a .vy file.
type Span struct {
	File   string
	Line   int
	Col    int
	EndCol int
}

// Severity indicates the level of a compiler diagnostic.
type Severity int

const (
	SeverityError Severity = iota
	SeverityWarning
)

// Diagnostic represents a compiler error or warning with source context.
type Diagnostic struct {
	Severity Severity
	Code     string
	Message  string
	Span     Span
	Hint     string
}

// Format renders a human-readable diagnostic with optional source line context.
func (d Diagnostic) Format(sourceLines []string) string {
	var sb strings.Builder
	kind := "error"
	if d.Severity == SeverityWarning {
		kind = "warning"
	}
	if d.Code != "" {
		fmt.Fprintf(&sb, "%s[%s]: %s\n", kind, d.Code, d.Message)
	} else {
		fmt.Fprintf(&sb, "%s: %s\n", kind, d.Message)
	}
	if d.Span.File != "" {
		fmt.Fprintf(&sb, "  --> %s:%d:%d\n", d.Span.File, d.Span.Line, d.Span.Col)
	}
	if d.Span.Line >= 1 && d.Span.Line <= len(sourceLines) {
		lineText := sourceLines[d.Span.Line-1]
		lineNum := fmt.Sprintf("%d", d.Span.Line)
		pad := strings.Repeat(" ", len(lineNum))
		fmt.Fprintf(&sb, "   %s |\n", pad)
		fmt.Fprintf(&sb, "   %s | %s\n", lineNum, lineText)
		col := d.Span.Col
		if col < 1 {
			col = 1
		}
		width := d.Span.EndCol - col
		if width < 1 {
			width = 1
		}
		caretPad := strings.Repeat(" ", col-1)
		carets := strings.Repeat("^", width)
		fmt.Fprintf(&sb, "   %s | %s%s", pad, caretPad, carets)
		if d.Hint != "" {
			fmt.Fprintf(&sb, " %s", d.Hint)
		}
		sb.WriteString("\n")
	} else if d.Hint != "" {
		fmt.Fprintf(&sb, "  hint: %s\n", d.Hint)
	}
	return sb.String()
}

// Bag collects diagnostics during compilation.
type Bag struct {
	Items []Diagnostic
}

// AddError appends an error diagnostic.
func (b *Bag) AddError(code string, span Span, msg string) {
	b.Items = append(b.Items, Diagnostic{
		Severity: SeverityError,
		Code:     code,
		Message:  msg,
		Span:     span,
	})
}

// AddErrorWithHint appends an error diagnostic with a helpful hint.
func (b *Bag) AddErrorWithHint(code string, span Span, msg, hint string) {
	b.Items = append(b.Items, Diagnostic{
		Severity: SeverityError,
		Code:     code,
		Message:  msg,
		Span:     span,
		Hint:     hint,
	})
}

// AddWarning appends a warning diagnostic.
func (b *Bag) AddWarning(code string, span Span, msg string) {
	b.Items = append(b.Items, Diagnostic{
		Severity: SeverityWarning,
		Code:     code,
		Message:  msg,
		Span:     span,
	})
}

// HasErrors returns true if any error diagnostic has been recorded.
func (b *Bag) HasErrors() bool {
	for _, d := range b.Items {
		if d.Severity == SeverityError {
			return true
		}
	}
	return false
}

// FormatAll renders all diagnostics using a map of filename -> source lines.
func (b *Bag) FormatAll(sources map[string][]string) string {
	var sb strings.Builder
	for _, d := range b.Items {
		lines := sources[d.Span.File]
		sb.WriteString(d.Format(lines))
	}
	return sb.String()
}
