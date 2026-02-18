package gommet

import (
	"strings"
)

// NestBEM takes flat CSS rules sharing a common hyphenated prefix and
// nests them using BEM syntax with &__ for elements and &-- for modifiers.
//
//	.accordion-item { ... }
//	.accordion-header { ... }
//	→
//	.accordion {
//	  &__item { ... }
//	  &__header { ... }
//	}
//
// Also converts &-suffix nesting already inside a parent block:
//
//	.accordion {
//	  &-item { ... }
//	  &-header { ... }
//	}
//	→
//	.accordion {
//	  &__item { ... }
//	  &__header { ... }
//	}
//
// Returns empty string if no transformation applies.
func NestBEM(text string) string {
	rules := ParseCSSRules(text)

	// Case 1: Single parent block with &- children → rewrite to &__
	if len(rules) == 1 {
		return rewriteSuffixToBEM(rules[0])
	}

	// Case 2: Flat sibling rules → nest with &__
	if len(rules) < 2 {
		return ""
	}

	prefix := firstHyphenPrefix(rules)
	if prefix == "" {
		return ""
	}

	var b strings.Builder
	var baseRule *CSSRule
	var children []CSSRule

	for i := range rules {
		sel := strings.TrimSpace(rules[i].Selector)
		if sel == prefix {
			baseRule = &rules[i]
		} else {
			children = append(children, rules[i])
		}
	}

	if len(children) == 0 {
		return ""
	}

	if baseRule != nil && baseRule.Comment != "" {
		b.WriteString(baseRule.Comment)
		b.WriteString("\n")
	}

	b.WriteString(prefix)
	b.WriteString(" {\n")

	if baseRule != nil {
		for _, line := range splitBodyLines(baseRule.Body) {
			b.WriteString("  ")
			b.WriteString(line)
			b.WriteString("\n")
		}
	}

	for i, r := range children {
		if i > 0 || baseRule != nil {
			b.WriteString("\n")
		}
		if r.Comment != "" {
			b.WriteString("  ")
			b.WriteString(r.Comment)
			b.WriteString("\n")
		}
		suffix := strings.TrimPrefix(strings.TrimSpace(r.Selector), prefix+"-")
		b.WriteString("  &__")
		b.WriteString(suffix)
		b.WriteString(" {\n")
		for _, line := range splitBodyLines(r.Body) {
			b.WriteString("    ")
			b.WriteString(line)
			b.WriteString("\n")
		}
		b.WriteString("  }\n")
	}

	return strings.TrimRight(b.String(), "\n") + "\n}"
}

// firstHyphenPrefix finds the first hyphen-segment prefix shared by all selectors.
// Unlike commonHyphenPrefix it only splits at the first hyphen so that BEM
// nesting never produces double __ (e.g. block__element__sub).
func firstHyphenPrefix(rules []CSSRule) string {
	if len(rules) == 0 {
		return ""
	}

	counts := map[string]int{}
	for _, r := range rules {
		sel := strings.TrimSpace(r.Selector)
		idx := strings.Index(sel, "-")
		if idx <= 0 {
			continue
		}
		counts[sel[:idx]]++
	}

	var best string
	bestCount := 0
	for p, n := range counts {
		if n > bestCount {
			best = p
			bestCount = n
		}
	}

	if bestCount < 2 {
		return ""
	}
	return best
}

// rewriteSuffixToBEM takes a single parsed rule that has &- children in its
// body and rewrites them to &__ (BEM element) syntax.
func rewriteSuffixToBEM(rule CSSRule) string {
	body := rule.Body
	if !strings.Contains(body, "&-") {
		return ""
	}

	lines := strings.Split(body, "\n")
	changed := false
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		// Match lines like "&-item {" or "&-header {"
		if strings.HasPrefix(trimmed, "&-") {
			rest := trimmed[2:] // strip "&-"
			// Don't convert if it looks like a modifier already using --
			if strings.HasPrefix(rest, "-") {
				continue
			}
			indent := line[:len(line)-len(strings.TrimLeft(line, " \t"))]
			lines[i] = indent + "&__" + rest
			changed = true
		}
	}

	if !changed {
		return ""
	}

	var b strings.Builder
	if rule.Comment != "" {
		b.WriteString(rule.Comment)
		b.WriteString("\n")
	}
	b.WriteString(rule.Selector)
	b.WriteString(" {\n")
	b.WriteString(strings.Join(lines, "\n"))
	b.WriteString("\n}")
	return b.String()
}
