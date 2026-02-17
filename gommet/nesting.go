package gommet

import (
	"strings"
)

// CSSRule represents a parsed CSS rule block.
type CSSRule struct {
	Selector string
	Body     string // everything between { }
	Comment  string // comment preceding the rule
}

// NestCSS takes flat CSS rules sharing a common selector prefix and
// rewrites them into a single block using native CSS nesting.
// Handles both multiple rules and single rules with comma-separated selectors.
// Returns empty string if no common prefix found.
func NestCSS(text string) string {
	rules := ParseCSSRules(text)

	// Single rule with comma-separated selectors
	if len(rules) == 1 {
		return nestCommaSeparated(rules[0])
	}

	if len(rules) < 2 {
		return ""
	}

	prefix := commonSelectorPrefix(rules)
	if prefix == "" {
		return ""
	}

	var b strings.Builder

	// First rule's comment goes above the parent block
	if rules[0].Comment != "" {
		b.WriteString(rules[0].Comment)
		b.WriteString("\n")
	}

	b.WriteString(prefix)
	b.WriteString(" {\n")

	for i, r := range rules {
		child := stripPrefix(r.Selector, prefix)
		if child == "" {
			// Rule IS the prefix itself — inline its body
			if i > 0 && r.Comment != "" {
				b.WriteString("  ")
				b.WriteString(r.Comment)
				b.WriteString("\n")
			}
			bodyLines := splitBodyLines(r.Body)
			reindented := false
			if strings.Contains(r.Body, "{") {
				// Already-nested body — re-indent structure
				bodyLines = reindentBodyLines(r.Body, "  ")
				reindented = true
			}
			for _, line := range bodyLines {
				if !reindented {
					b.WriteString("  ")
				}
				b.WriteString(line)
				b.WriteString("\n")
			}
			b.WriteString("\n")
			continue
		}
		if i > 0 && r.Comment != "" {
			b.WriteString("  ")
			b.WriteString(r.Comment)
			b.WriteString("\n")
		}
		b.WriteString("  ")
		b.WriteString(child)
		b.WriteString(" {\n")
		for _, line := range splitBodyLines(r.Body) {
			b.WriteString("    ")
			b.WriteString(line)
			b.WriteString("\n")
		}
		b.WriteString("  }\n\n")
	}

	result := strings.TrimRight(b.String(), "\n") + "\n}"
	return result
}

// nestCommaSeparated handles a single rule with comma-separated selectors
// like ".app .foo, .app .bar { ... }" -> ".app { .foo, .bar { ... } }"
func nestCommaSeparated(rule CSSRule) string {
	parts := strings.Split(rule.Selector, ",")
	if len(parts) < 2 {
		return ""
	}

	// Trim each selector part
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}

	// Find common prefix across comma-separated selectors
	fields := strings.Fields(parts[0])
	for _, p := range parts[1:] {
		pf := strings.Fields(p)
		n := len(fields)
		if len(pf) < n {
			n = len(pf)
		}
		match := 0
		for k := 0; k < n; k++ {
			if fields[k] != pf[k] {
				break
			}
			match++
		}
		fields = fields[:match]
	}

	if len(fields) == 0 {
		return ""
	}

	prefix := strings.Join(fields, " ")

	// Build nested children
	var children []string
	for _, p := range parts {
		child := strings.TrimSpace(strings.TrimPrefix(p, prefix))
		if child == "" {
			continue
		}
		children = append(children, child)
	}

	if len(children) == 0 {
		return ""
	}

	var b strings.Builder
	if rule.Comment != "" {
		b.WriteString(rule.Comment)
		b.WriteString("\n")
	}
	b.WriteString(prefix)
	b.WriteString(" {\n  ")
	b.WriteString(strings.Join(children, ",\n  "))
	b.WriteString(" {\n")
	for _, line := range splitBodyLines(rule.Body) {
		b.WriteString("    ")
		b.WriteString(line)
		b.WriteString("\n")
	}
	b.WriteString("  }\n}")
	return b.String()
}

// ParseCSSRules extracts top-level CSS rule blocks from text.
func ParseCSSRules(text string) []CSSRule {
	var rules []CSSRule
	var pendingComment string
	i := 0
	for i < len(text) {
		// Skip whitespace
		for i < len(text) && (text[i] == ' ' || text[i] == '\n' || text[i] == '\r' || text[i] == '\t') {
			i++
		}
		if i >= len(text) {
			break
		}

		// Capture CSS comments
		if i+1 < len(text) && text[i] == '/' && text[i+1] == '*' {
			end := strings.Index(text[i+2:], "*/")
			if end == -1 {
				break
			}
			pendingComment = text[i : i+2+end+2]
			i += end + 4
			continue
		}

		// Read selector up to {
		braceIdx := strings.IndexByte(text[i:], '{')
		if braceIdx == -1 {
			break
		}
		selector := strings.TrimSpace(text[i : i+braceIdx])

		// Find matching closing brace
		bodyStart := i + braceIdx + 1
		depth := 1
		j := bodyStart
		for j < len(text) && depth > 0 {
			if text[j] == '{' {
				depth++
			} else if text[j] == '}' {
				depth--
			}
			j++
		}
		if depth != 0 {
			break
		}

		rawBody := text[bodyStart : j-1]
		// Trim leading/trailing blank lines but preserve indentation
		body := strings.TrimRight(rawBody, " \t\n\r")
		// Strip leading newline only
		body = strings.TrimLeft(body, "\n\r")
		rules = append(rules, CSSRule{Selector: selector, Body: body, Comment: pendingComment})
		pendingComment = ""
		i = j
	}
	return rules
}

// commonSelectorPrefix finds the longest shared selector prefix.
// For comma-separated selectors, uses the first selector part.
func commonSelectorPrefix(rules []CSSRule) string {
	if len(rules) == 0 {
		return ""
	}

	parts := strings.Fields(firstSelector(rules[0].Selector))
	for _, r := range rules[1:] {
		rParts := strings.Fields(firstSelector(r.Selector))
		n := len(parts)
		if len(rParts) < n {
			n = len(rParts)
		}
		match := 0
		for k := 0; k < n; k++ {
			if parts[k] != rParts[k] {
				break
			}
			match++
		}
		parts = parts[:match]
	}

	if len(parts) == 0 {
		return ""
	}
	return strings.Join(parts, " ")
}

// firstSelector returns the first selector from a comma-separated list.
func firstSelector(sel string) string {
	if idx := strings.IndexByte(sel, ','); idx != -1 {
		return strings.TrimSpace(sel[:idx])
	}
	return sel
}

// stripPrefix removes the common prefix from a selector,
// handling comma-separated selector lists.
func stripPrefix(selector, prefix string) string {
	if !strings.Contains(selector, ",") {
		return strings.TrimSpace(strings.TrimPrefix(selector, prefix))
	}

	parts := strings.Split(selector, ",")
	var stripped []string
	for _, p := range parts {
		p = strings.TrimSpace(p)
		child := strings.TrimSpace(strings.TrimPrefix(p, prefix))
		if child != "" {
			stripped = append(stripped, child)
		}
	}
	if len(stripped) == 0 {
		return ""
	}
	return strings.Join(stripped, ",\n  ")
}

func splitBodyLines(body string) []string {
	raw := strings.Split(body, "\n")
	var lines []string
	for _, l := range raw {
		trimmed := strings.TrimSpace(l)
		if trimmed != "" {
			lines = append(lines, trimmed)
		}
	}
	return lines
}

// reindentBodyLines strips existing indentation from a nested body and
// re-indents it with the given base prefix.
func reindentBodyLines(body, base string) []string {
	raw := strings.Split(body, "\n")
	// Find minimum indentation
	minIndent := -1
	for _, l := range raw {
		if strings.TrimSpace(l) == "" {
			continue
		}
		indent := len(l) - len(strings.TrimLeft(l, " \t"))
		if minIndent < 0 || indent < minIndent {
			minIndent = indent
		}
	}
	if minIndent < 0 {
		minIndent = 0
	}
	var lines []string
	for _, l := range raw {
		if strings.TrimSpace(l) == "" {
			continue
		}
		lines = append(lines, base+l[minIndent:])
	}
	return lines
}
