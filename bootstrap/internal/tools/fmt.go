package tools

import (
	"strings"
)

// FormatSource formats Veyra (.vy) source code deterministically and idempotently.
func FormatSource(src string) string {
	src = strings.ReplaceAll(src, "\r\n", "\n")
	rawLines := strings.Split(src, "\n")
	var out []string
	indent := 0
	blankRun := 0

	for _, raw := range rawLines {
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" {
			if len(out) > 0 && blankRun < 1 {
				out = append(out, "")
				blankRun++
			}
			continue
		}
		blankRun = 0

		// Dedent before closing brace
		if strings.HasPrefix(trimmed, "}") {
			if indent > 0 {
				indent--
			}
		}

		out = append(out, strings.Repeat("    ", indent)+trimmed)

		// Count net brace delta outside strings and line comments
		delta := braceDelta(trimmed)
		if strings.HasPrefix(trimmed, "}") {
			// Already decremented 1 above; add back 1 before applying net delta
			indent += 1 + delta
		} else {
			indent += delta
		}
		if indent < 0 {
			indent = 0
		}
	}

	// Trim trailing blank lines and ensure single trailing newline
	for len(out) > 0 && out[len(out)-1] == "" {
		out = out[:len(out)-1]
	}
	if len(out) == 0 {
		return ""
	}
	return strings.Join(out, "\n") + "\n"
}

func braceDelta(line string) int {
	delta := 0
	inStr := false
	inChar := false
	escaped := false
	for i := 0; i < len(line); i++ {
		c := line[i]
		if escaped {
			escaped = false
			continue
		}
		if c == '\\' && (inStr || inChar) {
			escaped = true
			continue
		}
		if !inChar && c == '"' {
			inStr = !inStr
			continue
		}
		if !inStr && c == '\'' {
			inChar = !inChar
			continue
		}
		if !inStr && !inChar {
			if c == '/' && i+1 < len(line) && line[i+1] == '/' {
				break
			}
			if c == '{' {
				delta++
			} else if c == '}' {
				delta--
			}
		}
	}
	return delta
}
