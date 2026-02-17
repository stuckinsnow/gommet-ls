package gommet

import (
	"strings"
)

// InlineMediaQuery takes a selected @media block and the full document text.
// It finds base rules matching the selectors inside the media query and
// produces a rewritten document with the media overrides nested inside
// each base rule. Handles both flat and nested CSS structures.
//
// Returns the new full document text, or empty string if not applicable.
func InlineMediaQuery(selected, fullDoc string) string {
	selected = strings.TrimSpace(selected)
	if !strings.HasPrefix(selected, "@media") {
		return ""
	}

	braceIdx := strings.IndexByte(selected, '{')
	if braceIdx == -1 {
		return ""
	}
	mediaCondition := strings.TrimSpace(selected[:braceIdx])

	inner := extractMediaBody(selected, braceIdx)
	if inner == "" {
		return ""
	}

	mediaRules := ParseCSSRules(inner)
	if len(mediaRules) == 0 {
		return ""
	}

	docRules := parseDocumentRules(fullDoc)
	if len(docRules) == 0 {
		return ""
	}

	// Check if this is a nested case: media block has a single wrapper rule
	// whose body contains nested child rules (like .furniture-configurator { .child { } })
	if len(mediaRules) == 1 && strings.Contains(mediaRules[0].Body, "{") {
		return inlineNestedMedia(mediaCondition, mediaRules[0], selected, docRules)
	}

	return inlineFlatMedia(mediaCondition, mediaRules, selected, docRules)
}

// inlineNestedMedia handles the case where the @media block wraps a single
// parent rule containing nested children and direct properties.
func inlineNestedMedia(mediaCondition string, wrapper CSSRule, selected string, docRules []docRule) string {
	baseIdx := -1
	for i, dr := range docRules {
		if !dr.isMedia && dr.selector == wrapper.Selector {
			baseIdx = i
			break
		}
	}
	if baseIdx < 0 {
		return ""
	}

	// Parse nested children from both bodies using brace-aware parser
	mediaChildren := parseNestedChildren(wrapper.Body)
	directProps := extractDirectProperties(wrapper.Body)

	baseBody := strings.TrimLeft(docRules[baseIdx].body, "\n\r")
	baseChildren := parseNestedChildren(baseBody)

	baseChildIndex := map[string]int{}
	for i, bc := range baseChildren {
		baseChildIndex[bc.selector] = i
	}

	// Build injections for matched children
	injections := map[int]string{}
	var unmatchedChildren []nestedChild

	for _, mc := range mediaChildren {
		ci, ok := baseChildIndex[mc.selector]
		if !ok {
			unmatchedChildren = append(unmatchedChildren, mc)
			continue
		}

		var b strings.Builder
		if mc.comment != "" {
			b.WriteString("\n    ")
			b.WriteString(mc.comment)
		}
		b.WriteString("\n    ")
		b.WriteString(mediaCondition)
		b.WriteString(" {\n")
		for _, line := range splitBodyLines(mc.body) {
			b.WriteString("      ")
			b.WriteString(line)
			b.WriteString("\n")
		}
		b.WriteString("    }")
		injections[ci] = b.String()
	}

	matched := len(injections) > 0 || len(directProps) > 0
	if !matched {
		return ""
	}

	// Rebuild the base rule body
	var newBody strings.Builder
	baseLines := strings.Split(baseBody, "\n")

	// Find where each base child lives in the body lines by scanning
	// for top-level brace blocks (depth 0 -> 1 transitions)
	type span struct{ start, end int }
	var allSpans []span
	{
		depth := 0
		blockStart := -1
		for li, line := range baseLines {
			for _, ch := range line {
				if ch == '{' {
					if depth == 0 {
						blockStart = li
					}
					depth++
				} else if ch == '}' {
					depth--
					if depth == 0 && blockStart >= 0 {
						allSpans = append(allSpans, span{blockStart, li})
						blockStart = -1
					}
				}
			}
		}
	}

	// Match spans to base children by checking if the selector appears
	// in the lines leading up to and including the opening brace
	childSpans := map[int]span{}
	usedSpans := map[int]bool{}
	for ci, bc := range baseChildren {
		for si, sp := range allSpans {
			if usedSpans[si] {
				continue
			}
			// Check lines from span start backwards to find the selector
			for li := sp.start; li >= 0; li-- {
				trimmed := strings.TrimSpace(baseLines[li])
				if strings.Contains(trimmed, bc.selector) {
					childSpans[ci] = sp
					usedSpans[si] = true
					break
				}
				// Stop searching if we hit a closing brace or empty line
				// (means we've gone past this block's selector)
				if li < sp.start && (trimmed == "" || trimmed == "}") {
					break
				}
			}
			if _, ok := childSpans[ci]; ok {
				break
			}
		}
	}

	// Insert direct props @media right before the first *matched* child block
	directPropsInserted := false
	firstMatchedChildLine := len(baseLines)
	for ci := range injections {
		sp, ok := childSpans[ci]
		if !ok {
			continue
		}
		// Walk backwards from span start to find where the selector begins
		selectorStart := sp.start
		for selectorStart > 0 {
			prev := strings.TrimSpace(baseLines[selectorStart-1])
			if prev == "" || prev == "}" || strings.HasSuffix(prev, ";") {
				break
			}
			if strings.HasPrefix(prev, "/*") {
				break
			}
			selectorStart--
		}
		if selectorStart < firstMatchedChildLine {
			firstMatchedChildLine = selectorStart
		}
	}

	for li, line := range baseLines {
		if !directPropsInserted && len(directProps) > 0 && li == firstMatchedChildLine {
			directPropsInserted = true
			newBody.WriteString("  ")
			newBody.WriteString(mediaCondition)
			newBody.WriteString(" {\n")
			for _, p := range directProps {
				newBody.WriteString("    ")
				newBody.WriteString(p)
				newBody.WriteString("\n")
			}
			newBody.WriteString("  }\n\n")
		}

		newBody.WriteString(line)
		if li < len(baseLines)-1 {
			newBody.WriteString("\n")
		}

		// Inject after matched child closing brace
		for ci, sp := range childSpans {
			if sp.end == li {
				if inj, ok := injections[ci]; ok {
					newBody.WriteString(inj)
					// Add blank line separator unless this is the last line of body
					if li < len(baseLines)-1 {
						newBody.WriteString("\n")
					}
				}
			}
		}
	}

	if !directPropsInserted && len(directProps) > 0 {
		newBody.WriteString("\n  ")
		newBody.WriteString(mediaCondition)
		newBody.WriteString(" {\n")
		for _, p := range directProps {
			newBody.WriteString("    ")
			newBody.WriteString(p)
			newBody.WriteString("\n")
		}
		newBody.WriteString("  }")
	}

	// Rebuild full document
	var result strings.Builder
	for i, dr := range docRules {
		if dr.isMedia && dr.raw == selected {
			if len(unmatchedChildren) > 0 {
				result.WriteString(mediaCondition)
				result.WriteString(" {\n")
				result.WriteString("  ")
				result.WriteString(wrapper.Selector)
				result.WriteString(" {\n")
				for _, uc := range unmatchedChildren {
					if uc.comment != "" {
						result.WriteString("    ")
						result.WriteString(uc.comment)
						result.WriteString("\n")
					}
					result.WriteString("    ")
					result.WriteString(uc.selector)
					result.WriteString(" {\n")
					for _, line := range splitBodyLines(uc.body) {
						result.WriteString("      ")
						result.WriteString(line)
						result.WriteString("\n")
					}
					result.WriteString("    }\n")
				}
				result.WriteString("  }\n")
				result.WriteString("}")
			}
			continue
		}

		if dr.comment != "" {
			result.WriteString(dr.comment)
			result.WriteString("\n")
		}
		if dr.isMedia {
			result.WriteString(dr.raw)
		} else if i == baseIdx {
			result.WriteString(dr.selector)
			result.WriteString(" {\n")
			result.WriteString(strings.TrimRight(newBody.String(), "\n"))
			result.WriteString("\n}")
		} else {
			result.WriteString(dr.selector)
			result.WriteString(" {\n")
			body := strings.TrimLeft(dr.body, "\n\r")
			result.WriteString(body)
			result.WriteString("\n}")
		}
		result.WriteString("\n\n")
	}

	return strings.TrimRight(result.String(), "\n") + "\n"
}

type nestedChild struct {
	selector string
	body     string
	comment  string
}

// parseNestedChildren extracts nested rule blocks from a rule body,
// properly skipping direct property declarations.
func parseNestedChildren(body string) []nestedChild {
	var children []nestedChild
	var pendingComment string
	lines := strings.Split(body, "\n")
	i := 0

	for i < len(lines) {
		trimmed := strings.TrimSpace(lines[i])

		// Skip empty lines
		if trimmed == "" {
			i++
			continue
		}

		// Capture comments
		if strings.HasPrefix(trimmed, "/*") {
			if strings.Contains(trimmed, "*/") {
				pendingComment = trimmed
				i++
				continue
			}
			// Multi-line comment
			var comment strings.Builder
			comment.WriteString(trimmed)
			i++
			for i < len(lines) {
				comment.WriteString("\n")
				comment.WriteString(strings.TrimSpace(lines[i]))
				if strings.Contains(lines[i], "*/") {
					i++
					break
				}
				i++
			}
			pendingComment = comment.String()
			continue
		}

		// Skip direct properties (lines with : but no {)
		if strings.Contains(trimmed, ":") && !strings.Contains(trimmed, "{") {
			i++
			continue
		}

		// Skip closing braces
		if trimmed == "}" {
			i++
			continue
		}

		// This should be a selector line with {
		if strings.Contains(trimmed, "{") {
			selector := strings.TrimSpace(strings.Split(trimmed, "{")[0])
			depth := strings.Count(trimmed, "{") - strings.Count(trimmed, "}")
			var bodyLines []string

			if depth == 0 {
				// Single-line rule
				inner := trimmed[strings.IndexByte(trimmed, '{')+1:]
				inner = strings.TrimSuffix(strings.TrimSpace(inner), "}")
				children = append(children, nestedChild{selector: selector, body: strings.TrimSpace(inner), comment: pendingComment})
				pendingComment = ""
				i++
				continue
			}

			i++
			for i < len(lines) && depth > 0 {
				depth += strings.Count(lines[i], "{")
				depth -= strings.Count(lines[i], "}")
				if depth > 0 {
					bodyLines = append(bodyLines, lines[i])
				} else {
					// Last line before closing brace
					last := strings.TrimSpace(lines[i])
					last = strings.TrimSuffix(last, "}")
					last = strings.TrimSpace(last)
					if last != "" {
						bodyLines = append(bodyLines, "  "+last)
					}
				}
				i++
			}

			children = append(children, nestedChild{
				selector: selector,
				body:     strings.Join(bodyLines, "\n"),
				comment:  pendingComment,
			})
			pendingComment = ""
			continue
		}

		i++
	}

	return children
}

// inlineFlatMedia handles the simple case where @media contains flat rules
// that match top-level document rules.
func inlineFlatMedia(mediaCondition string, mediaRules []CSSRule, selected string, docRules []docRule) string {
	baseIndex := map[string]int{}
	for i, r := range docRules {
		if !r.isMedia {
			baseIndex[r.selector] = i
		}
	}

	matched := false
	for _, mr := range mediaRules {
		if _, ok := baseIndex[mr.Selector]; ok {
			matched = true
			break
		}
	}
	if !matched {
		return ""
	}

	injections := map[int][]string{}
	var unmatched []CSSRule

	for _, mr := range mediaRules {
		idx, ok := baseIndex[mr.Selector]
		if !ok {
			unmatched = append(unmatched, mr)
			continue
		}

		var b strings.Builder
		b.WriteString("\n")
		if mr.Comment != "" {
			b.WriteString("  ")
			b.WriteString(mr.Comment)
			b.WriteString("\n")
		}
		b.WriteString("  ")
		b.WriteString(mediaCondition)
		b.WriteString(" {\n")
		for _, line := range splitBodyLines(mr.Body) {
			b.WriteString("    ")
			b.WriteString(line)
			b.WriteString("\n")
		}
		b.WriteString("  }")
		injections[idx] = append(injections[idx], b.String())
	}

	if len(injections) == 0 {
		return ""
	}

	var result strings.Builder
	for i, dr := range docRules {
		if dr.isMedia && dr.raw == selected {
			if len(unmatched) > 0 {
				result.WriteString(mediaCondition)
				result.WriteString(" {\n")
				for _, ur := range unmatched {
					if ur.Comment != "" {
						result.WriteString("  ")
						result.WriteString(ur.Comment)
						result.WriteString("\n")
					}
					result.WriteString("  ")
					result.WriteString(ur.Selector)
					result.WriteString(" {\n")
					for _, line := range splitBodyLines(ur.Body) {
						result.WriteString("    ")
						result.WriteString(line)
						result.WriteString("\n")
					}
					result.WriteString("  }\n")
				}
				result.WriteString("}")
			}
			continue
		}

		if dr.comment != "" {
			result.WriteString(dr.comment)
			result.WriteString("\n")
		}
		if dr.isMedia {
			result.WriteString(dr.raw)
		} else {
			result.WriteString(dr.selector)
			result.WriteString(" {\n")
			body := strings.TrimLeft(dr.body, "\n\r")
			result.WriteString(body)
			if inj, ok := injections[i]; ok {
				for _, s := range inj {
					result.WriteString(s)
				}
			}
			result.WriteString("\n}")
		}
		result.WriteString("\n\n")
	}

	return strings.TrimRight(result.String(), "\n") + "\n"
}

// extractDirectProperties returns property declarations from a rule body
// that are NOT inside nested rules (skips content within braces).
func extractDirectProperties(body string) []string {
	var props []string
	depth := 0
	for _, line := range strings.Split(body, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		// Track brace depth
		for _, ch := range trimmed {
			if ch == '{' {
				depth++
			} else if ch == '}' {
				depth--
			}
		}
		if depth > 0 || strings.Contains(trimmed, "{") || strings.Contains(trimmed, "}") {
			continue
		}
		if strings.HasPrefix(trimmed, "/*") {
			continue
		}
		if strings.Contains(trimmed, ":") {
			props = append(props, trimmed)
		}
	}
	return props
}

type docRule struct {
	selector string
	body     string
	comment  string
	raw      string
	isMedia  bool
}

func parseDocumentRules(text string) []docRule {
	var rules []docRule
	var pendingComment string
	i := 0

	for i < len(text) {
		for i < len(text) && (text[i] == ' ' || text[i] == '\n' || text[i] == '\r' || text[i] == '\t') {
			i++
		}
		if i >= len(text) {
			break
		}

		if i+1 < len(text) && text[i] == '/' && text[i+1] == '*' {
			end := strings.Index(text[i+2:], "*/")
			if end == -1 {
				break
			}
			pendingComment = text[i : i+2+end+2]
			i += end + 4
			continue
		}

		braceIdx := strings.IndexByte(text[i:], '{')
		if braceIdx == -1 {
			break
		}
		selector := strings.TrimSpace(text[i : i+braceIdx])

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
		fullRaw := text[i:j]
		isMedia := strings.HasPrefix(selector, "@media") || strings.HasPrefix(selector, "@keyframes")

		rules = append(rules, docRule{
			selector: selector,
			body:     rawBody,
			comment:  pendingComment,
			raw:      fullRaw,
			isMedia:  isMedia,
		})
		pendingComment = ""
		i = j
	}

	return rules
}

func extractMediaBody(text string, braceIdx int) string {
	bodyStart := braceIdx + 1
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
		return ""
	}
	return strings.TrimSpace(text[bodyStart : j-1])
}
