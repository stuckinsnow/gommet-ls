package gommet

import (
	"regexp"
	"strings"
)

var classAttrRe = regexp.MustCompile(`class="([^"]*)"`)

// BEMifyHTML takes a block of HTML/JSX and rewrites class names that share
// a common hyphenated prefix to use BEM __ element syntax.
//
//	<div class="widget-header">
//	  <span class="widget-title">
//	  <span class="widget-title-icon">
//	→
//	<div class="widget__header">
//	  <span class="widget__title">
//	  <span class="widget__title-icon">
//
// Returns empty string if no common prefix found.
func BEMifyHTML(text string) string {
	// Collect all class names from class="..." attributes
	matches := classAttrRe.FindAllStringSubmatch(text, -1)
	if len(matches) == 0 {
		return ""
	}

	var allClasses []string
	for _, m := range matches {
		for _, cls := range strings.Fields(m[1]) {
			// Skip dynamic expressions, modifiers, plain words without hyphens
			if strings.Contains(cls, "${") || strings.Contains(cls, "{") {
				continue
			}
			if strings.Contains(cls, "-") {
				allClasses = append(allClasses, cls)
			}
		}
	}

	if len(allClasses) < 2 {
		return ""
	}

	prefix := commonClassPrefix(allClasses)
	if prefix == "" {
		return ""
	}

	// Build replacement map: old class → new BEM class
	replacements := map[string]string{}
	for _, cls := range allClasses {
		suffix := strings.TrimPrefix(cls, prefix+"-")
		if suffix == cls {
			// No prefix match (e.g. the prefix itself)
			continue
		}
		replacements[cls] = prefix + "__" + suffix
	}

	if len(replacements) == 0 {
		return ""
	}

	result := text
	for old, bem := range replacements {
		result = strings.ReplaceAll(result, old, bem)
	}

	if result == text {
		return ""
	}
	return result
}

// commonClassPrefix finds the most frequent hyphenated prefix among class names.
// Classes that don't share the prefix are ignored.
// Requires at least 2 classes matching the prefix.
func commonClassPrefix(classes []string) string {
	if len(classes) < 2 {
		return ""
	}

	// Count prefixes: for each class "foo-bar", record prefix "foo"
	counts := map[string]int{}
	for _, c := range classes {
		idx := strings.Index(c, "-")
		if idx <= 0 {
			continue
		}
		p := c[:idx]
		counts[p]++
	}

	// Find the prefix with the most matches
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
