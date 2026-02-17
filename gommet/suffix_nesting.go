package gommet

import (
	"strings"
)

// NestBySuffix takes sibling CSS rules sharing a common hyphenated prefix
// and nests them using SCSS &-suffix syntax.
//
//	.product-title { ... }
//	.product-subtitle { ... }
//	→
//	.product {
//	  &-title { ... }
//	  &-subtitle { ... }
//	}
//
// Returns empty string if no common hyphenated prefix found.
func NestBySuffix(text string) string {
	rules := ParseCSSRules(text)
	if len(rules) < 2 {
		return ""
	}

	prefix := commonHyphenPrefix(rules)
	if prefix == "" {
		return ""
	}

	var b strings.Builder

	// Check if any rule IS the prefix itself (e.g. .product { ... })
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

	// Write base rule body first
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
		suffix := strings.TrimPrefix(strings.TrimSpace(r.Selector), prefix)
		b.WriteString("  &")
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

// commonHyphenPrefix finds the longest shared hyphenated prefix among selectors.
// ".product-title", ".product-subtitle" → ".product"
// Only considers prefixes ending at a hyphen boundary.
func commonHyphenPrefix(rules []CSSRule) string {
	if len(rules) == 0 {
		return ""
	}

	sels := make([]string, len(rules))
	for i, r := range rules {
		sels[i] = strings.TrimSpace(r.Selector)
	}

	// Find common character prefix
	prefix := sels[0]
	for _, s := range sels[1:] {
		n := len(prefix)
		if len(s) < n {
			n = len(s)
		}
		match := 0
		for k := 0; k < n; k++ {
			if prefix[k] != s[k] {
				break
			}
			match++
		}
		prefix = prefix[:match]
	}

	// Trim to last hyphen boundary — but if every non-exact-match selector
	// starts with prefix+"-", the prefix itself is the boundary.
	allHyphen := true
	for _, s := range sels {
		if s != prefix && !strings.HasPrefix(s, prefix+"-") {
			allHyphen = false
			break
		}
	}
	if allHyphen {
		// Check at least one selector has a suffix
		hasSuffix := false
		for _, s := range sels {
			if s != prefix {
				hasSuffix = true
				break
			}
		}
		if hasSuffix {
			return prefix
		}
	}

	idx := strings.LastIndex(prefix, "-")
	if idx <= 0 {
		return ""
	}

	prefix = prefix[:idx]

	// Every selector must start with prefix + hyphen (or be exactly prefix)
	for _, s := range sels {
		if s != prefix && !strings.HasPrefix(s, prefix+"-") {
			return ""
		}
	}

	return prefix
}
