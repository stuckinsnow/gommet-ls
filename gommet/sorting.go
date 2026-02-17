package gommet

import (
	"sort"
	"strings"
)

// SortCSSProperties sorts CSS properties alphabetically within each rule block
// in the given text. Preserves nesting structure, comments, and multi-line values.
func SortCSSProperties(text string) string {
	lines := strings.Split(text, "\n")
	var result []string
	var propBlock []string
	depth := 0

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)

		if strings.Contains(line, "{") {
			result = append(result, flushProps(propBlock)...)
			propBlock = nil
			result = append(result, line)
			depth++
			continue
		}

		if strings.Contains(line, "}") {
			result = append(result, flushProps(propBlock)...)
			propBlock = nil
			result = append(result, line)
			depth--
			continue
		}

		if depth > 0 && trimmed != "" && !strings.HasPrefix(trimmed, "/*") && !strings.HasPrefix(trimmed, "//") {
			// Continuation line (no colon, not ending previous prop with ;)
			if len(propBlock) > 0 && !strings.Contains(trimmed, ":") {
				propBlock[len(propBlock)-1] += "\n" + line
				continue
			}
			propBlock = append(propBlock, line)
			continue
		}

		result = append(result, flushProps(propBlock)...)
		propBlock = nil
		result = append(result, line)
	}

	result = append(result, flushProps(propBlock)...)
	return strings.Join(result, "\n")
}

// SortCSSRulesBySelector sorts top-level CSS rules alphabetically by selector.
func SortCSSRulesBySelector(text string) string {
	rules := ParseCSSRules(text)
	if len(rules) < 2 {
		return ""
	}

	sort.SliceStable(rules, func(i, j int) bool {
		return rules[i].Selector < rules[j].Selector
	})

	var b strings.Builder
	for i, r := range rules {
		if r.Comment != "" {
			b.WriteString(r.Comment)
			b.WriteString("\n")
		}
		b.WriteString(r.Selector)
		b.WriteString(" {\n")
		for _, line := range splitBodyLines(r.Body) {
			b.WriteString("  ")
			b.WriteString(line)
			b.WriteString("\n")
		}
		b.WriteString("}")
		if i < len(rules)-1 {
			b.WriteString("\n\n")
		}
	}
	return b.String()
}

func flushProps(props []string) []string {
	if len(props) < 2 {
		return expandMultiline(props)
	}
	sort.SliceStable(props, func(i, j int) bool {
		a := strings.TrimSpace(props[i])
		b := strings.TrimSpace(props[j])
		return propName(a) < propName(b)
	})
	return expandMultiline(props)
}

// expandMultiline splits joined multi-line props back into separate lines
func expandMultiline(props []string) []string {
	var out []string
	for _, p := range props {
		if strings.Contains(p, "\n") {
			out = append(out, strings.Split(p, "\n")...)
		} else {
			out = append(out, p)
		}
	}
	return out
}

func propName(line string) string {
	if idx := strings.IndexByte(line, ':'); idx != -1 {
		return strings.TrimSpace(line[:idx])
	}
	return line
}
