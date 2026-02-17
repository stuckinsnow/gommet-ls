package gommet

import (
	"strings"
)

// NestPseudoSelectors takes CSS rules where some share a base selector
// with pseudo-class/element suffixes (:hover, ::before, etc.) and nests
// them using & syntax.
// Returns empty string if no pseudo nesting is possible.
func NestPseudoSelectors(text string) string {
	rules := ParseCSSRules(text)
	if len(rules) < 2 {
		return ""
	}

	// Group rules by base selector (part before : or ::)
	type group struct {
		base     string
		baseRule *CSSRule   // the rule for the base selector itself (may be nil)
		pseudos  []CSSRule  // rules with pseudo suffixes
		suffixes []string   // the pseudo part for each
	}

	groups := map[string]*group{}
	var order []string

	for _, r := range rules {
		sel := strings.TrimSpace(firstSelector(r.Selector))
		base, suffix := splitPseudo(sel)
		if base == "" {
			continue
		}

		g, ok := groups[base]
		if !ok {
			g = &group{base: base}
			groups[base] = g
			order = append(order, base)
		}

		if suffix == "" {
			g.baseRule = &CSSRule{Selector: r.Selector, Body: r.Body, Comment: r.Comment}
		} else {
			g.pseudos = append(g.pseudos, r)
			g.suffixes = append(g.suffixes, suffix)
		}
	}

	// Only proceed if at least one group has pseudos
	hasPseudos := false
	for _, g := range groups {
		if len(g.pseudos) > 0 {
			hasPseudos = true
			break
		}
	}
	if !hasPseudos {
		return ""
	}

	var b strings.Builder
	for i, base := range order {
		g := groups[base]

		if len(g.pseudos) == 0 {
			// No pseudos, write as-is
			if g.baseRule != nil {
				if g.baseRule.Comment != "" {
					b.WriteString(g.baseRule.Comment)
					b.WriteString("\n")
				}
				b.WriteString(g.baseRule.Selector)
				b.WriteString(" {\n")
				for _, line := range splitBodyLines(g.baseRule.Body) {
					b.WriteString("  ")
					b.WriteString(line)
					b.WriteString("\n")
				}
				b.WriteString("}")
			}
		} else {
			// Has pseudos — nest them
			if g.baseRule != nil {
				if g.baseRule.Comment != "" {
					b.WriteString(g.baseRule.Comment)
					b.WriteString("\n")
				}
				b.WriteString(g.baseRule.Selector)
				b.WriteString(" {\n")
				for _, line := range strings.Split(g.baseRule.Body, "\n") {
					trimmed := strings.TrimSpace(line)
					if trimmed == "" {
						b.WriteString("\n")
					} else {
						b.WriteString("  ")
						b.WriteString(trimmed)
						b.WriteString("\n")
					}
				}
			} else {
				// No base rule, create wrapper
				b.WriteString(base)
				b.WriteString(" {\n")
			}

			for j, pr := range g.pseudos {
				if j > 0 || g.baseRule != nil {
					b.WriteString("\n")
				}
				if j > 0 {
					b.WriteString("\n")
				}
				if pr.Comment != "" {
					b.WriteString("  ")
					b.WriteString(pr.Comment)
					b.WriteString("\n")
				}
				b.WriteString("  &")
				b.WriteString(g.suffixes[j])
				b.WriteString(" {\n")
				for _, line := range splitBodyLines(pr.Body) {
					b.WriteString("    ")
					b.WriteString(line)
					b.WriteString("\n")
				}
				b.WriteString("  }")
			}
			b.WriteString("\n}")
		}

		if i < len(order)-1 {
			b.WriteString("\n\n")
		}
	}

	return b.String()
}

// splitPseudo splits a simple selector into base and pseudo suffix.
// ".btn:hover" -> (".btn", ":hover")
// ".btn::before" -> (".btn", "::before")
// ".btn" -> (".btn", "")
// ".btn .child:hover" -> ("", "") — only works on simple selectors
func splitPseudo(sel string) (string, string) {
	// Don't handle compound selectors with spaces
	if strings.Contains(sel, " ") {
		// Check if the pseudo is on the last part
		parts := strings.Fields(sel)
		last := parts[len(parts)-1]
		idx := findPseudoIndex(last)
		if idx < 0 {
			return sel, ""
		}
		return sel[:len(sel)-len(last)+idx], sel[len(sel)-len(last)+idx:]
	}

	idx := findPseudoIndex(sel)
	if idx < 0 {
		return sel, ""
	}
	return sel[:idx], sel[idx:]
}

// findPseudoIndex finds the index of the first : that starts a pseudo
// selector, skipping colons inside brackets or parentheses.
func findPseudoIndex(s string) int {
	depth := 0
	for i, ch := range s {
		if ch == '(' || ch == '[' {
			depth++
		} else if ch == ')' || ch == ']' {
			depth--
		} else if ch == ':' && depth == 0 && i > 0 {
			return i
		}
	}
	return -1
}
