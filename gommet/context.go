package gommet

import "strings"

type completionContext struct {
	syntax      string // "html", "jsx", "css", or "" (suppressed)
	regionStart int    // byte offset where current editable region starts
}

// detectCompletionContext determines whether Emmet completion should be active
// at pos in doc, which syntax applies (e.g. CSS inside <style> or style=""),
// and the earliest byte offset for abbreviation extraction.
func detectCompletionContext(uri, doc string, pos Position) completionContext {
	baseSyntax := detectSyntax(uri)
	if baseSyntax == "" {
		return completionContext{}
	}

	cursor, ok := positionToOffset(doc, pos)
	if !ok {
		return completionContext{}
	}

	switch baseSyntax {
	case "css":
		return detectCSSContext(doc, 0, len(doc), cursor)
	case "html":
		return detectHTMLContext(doc, cursor)
	case "jsx":
		return detectJSXContext(doc, cursor)
	default:
		return completionContext{}
	}
}

func detectCSSContext(doc string, blockStart, blockEnd, cursor int) completionContext {
	inComment := false
	inSingle := false
	inDouble := false
	braceDepth := 0
	lastDeclStart := blockStart

	for i := blockStart; i < cursor; i++ {
		ch := doc[i]
		if inComment {
			if ch == '*' && i+1 < cursor && doc[i+1] == '/' {
				inComment = false
				i++
				lastDeclStart = i + 1
			}
			continue
		}
		if inSingle {
			if ch == '\\' && i+1 < cursor {
				i++
				continue
			}
			if ch == '\'' {
				inSingle = false
			}
			continue
		}
		if inDouble {
			if ch == '\\' && i+1 < cursor {
				i++
				continue
			}
			if ch == '"' {
				inDouble = false
			}
			continue
		}

		if ch == '/' && i+1 < cursor && doc[i+1] == '*' {
			inComment = true
			i++
			continue
		}
		if ch == '\'' {
			inSingle = true
			continue
		}
		if ch == '"' {
			inDouble = true
			continue
		}

		switch ch {
		case '{':
			braceDepth++
			lastDeclStart = i + 1
		case '}':
			if braceDepth > 0 {
				braceDepth--
			}
			lastDeclStart = i + 1
		case ';', '\n':
			lastDeclStart = i + 1
		}
	}

	if inComment || inSingle || inDouble {
		return completionContext{}
	}

	if braceDepth > 0 {
		declText := doc[lastDeclStart:cursor]
		if isInsideCSSPropertyValue(declText) {
			return completionContext{}
		}
		return completionContext{syntax: "css", regionStart: lastDeclStart}
	}

	// braceDepth == 0: outside any rule block.
	// Suppress if the CSS block contains '{' (normal stylesheet, cursor is in selector/top-level)
	// or if there are already selector tokens on the current line before the abbreviation.
	if strings.IndexByte(doc[blockStart:blockEnd], '{') != -1 {
		return completionContext{}
	}
	lineStart := lastLineStart(doc, blockStart, cursor)
	if hasPrecedingTokenOnLine(doc[lineStart:cursor]) {
		return completionContext{}
	}
	return completionContext{syntax: "css", regionStart: lineStart}
}

func isInsideCSSPropertyValue(declText string) bool {
	// A CSS property value has "<prop>: <val>" (colon followed by whitespace).
	// Emmet abbreviations like "d:f" or "pos:a" have no whitespace after ':'.
	trimmed := strings.TrimLeft(declText, " \t")
	colon := strings.IndexByte(trimmed, ':')
	if colon <= 0 || colon+1 >= len(trimmed) {
		return false
	}
	return trimmed[colon+1] == ' ' || trimmed[colon+1] == '\t'
}

func detectHTMLContext(doc string, cursor int) completionContext {
	regionStart := 0
	i := 0

	for i < cursor {
		if doc[i] != '<' {
			i++
			continue
		}

		// HTML comment <!-- ... -->
		if strings.HasPrefix(doc[i:], "<!--") {
			endComment := strings.Index(doc[i+4:], "-->")
			if endComment == -1 || i+4+endComment+3 > cursor {
				return completionContext{}
			}
			i = i + 4 + endComment + 3
			regionStart = i
			continue
		}

		if i+1 >= cursor {
			// Cursor right after '<'
			return completionContext{}
		}

		next := doc[i+1]
		if !isHTMLTagStartChar(next) && next != '/' && next != '!' && next != '?' {
			i++
			continue
		}

		// Closing tag </...> or declaration <!...> / <?...>
		if next == '/' || next == '!' || next == '?' {
			gt := strings.IndexByte(doc[i+1:], '>')
			if gt == -1 || i+1+gt >= cursor {
				return completionContext{}
			}
			i = i + 1 + gt + 1
			regionStart = i
			continue
		}

		// Opening tag <tagName ...>
		nameStart := i + 1
		nameEnd := nameStart
		for nameEnd < len(doc) && isHTMLTagIdentChar(doc[nameEnd]) {
			nameEnd++
		}
		tagName := strings.ToLower(doc[nameStart:nameEnd])

		// Scan attributes until '>'
		tagClose, styleCtx, inTag := scanHTMLOpeningTag(doc, nameEnd, cursor)
		if styleCtx.syntax != "" {
			return styleCtx
		}
		if inTag {
			return completionContext{}
		}
		if tagClose == -1 {
			return completionContext{}
		}

		selfClosed := tagClose > nameEnd && doc[tagClose-1] == '/'
		afterTag := tagClose + 1
		regionStart = afterTag

		if !selfClosed && (tagName == "style" || tagName == "script") {
			closeIdx, closeEnd := findClosingRawTag(doc, afterTag, tagName)
			if closeIdx == -1 || cursor <= closeIdx {
				if tagName == "style" {
					end := len(doc)
					if closeIdx != -1 {
						end = closeIdx
					}
					return detectCSSContext(doc, afterTag, end, cursor)
				}
				return completionContext{}
			}
			i = closeEnd
			regionStart = i
			continue
		}

		i = afterTag
	}

	return completionContext{syntax: "html", regionStart: regionStart}
}

// scanHTMLOpeningTag scans from right after the tag name until '>'.
// If cursor falls inside a style="..." or style='...' attribute value, it returns a CSS context.
// If cursor falls anywhere else inside the opening tag, inTag is true.
func scanHTMLOpeningTag(doc string, from, cursor int) (tagClose int, styleCtx completionContext, inTag bool) {
	i := from
	n := len(doc)

	for i < n {
		if i >= cursor {
			return -1, completionContext{}, true
		}

		// Skip whitespace
		for i < n && (doc[i] == ' ' || doc[i] == '\t' || doc[i] == '\n' || doc[i] == '\r') {
			i++
			if i >= cursor {
				return -1, completionContext{}, true
			}
		}
		if i >= n {
			return -1, completionContext{}, true
		}
		if doc[i] == '>' {
			return i, completionContext{}, false
		}
		if doc[i] == '/' && i+1 < n && doc[i+1] == '>' {
			if cursor == i+1 {
				return -1, completionContext{}, true
			}
			return i + 1, completionContext{}, false
		}

		// Parse attribute name
		attrStart := i
		for i < n && doc[i] != '=' && doc[i] != '>' && doc[i] != ' ' && doc[i] != '\t' && doc[i] != '\n' && doc[i] != '\r' {
			i++
		}
		attrName := strings.ToLower(doc[attrStart:i])
		if i >= cursor {
			return -1, completionContext{}, true
		}

		// Skip whitespace before '='
		for i < n && (doc[i] == ' ' || doc[i] == '\t') {
			i++
		}
		if i >= cursor {
			return -1, completionContext{}, true
		}
		if i >= n || doc[i] != '=' {
			continue
		}
		i++ // consume '='
		for i < n && (doc[i] == ' ' || doc[i] == '\t') {
			i++
		}
		if i >= cursor {
			return -1, completionContext{}, true
		}

		if i < n && (doc[i] == '"' || doc[i] == '\'') {
			quote := doc[i]
			valStart := i + 1
			valEnd := valStart
			for valEnd < n && doc[valEnd] != quote {
				valEnd++
			}
			if cursor >= valStart && cursor <= valEnd {
				if attrName == "style" {
					// Inline style attribute: CSS declarations separated by ';'
					declStart := valStart
					if semi := strings.LastIndexByte(doc[valStart:cursor], ';'); semi != -1 {
						declStart = valStart + semi + 1
					}
					if isInsideCSSPropertyValue(doc[declStart:cursor]) {
						return -1, completionContext{}, true
					}
					return -1, completionContext{syntax: "css", regionStart: declStart}, false
				}
				return -1, completionContext{}, true
			}
			if valEnd < n {
				i = valEnd + 1
			} else {
				return -1, completionContext{}, true
			}
		} else {
			// Unquoted attribute value
			for i < n && doc[i] != ' ' && doc[i] != '\t' && doc[i] != '\n' && doc[i] != '\r' && doc[i] != '>' {
				i++
			}
			if i >= cursor {
				return -1, completionContext{}, true
			}
		}
	}

	return -1, completionContext{}, true
}

func findClosingRawTag(doc string, from int, tagName string) (openIdx, closeEnd int) {
	lower := strings.ToLower(doc[from:])
	needle := "</" + tagName
	searchFrom := 0
	for {
		idx := strings.Index(lower[searchFrom:], needle)
		if idx == -1 {
			return -1, -1
		}
		pos := searchFrom + idx
		afterName := pos + len(needle)
		if afterName < len(lower) && (lower[afterName] == '>' || lower[afterName] == ' ' || lower[afterName] == '\t' || lower[afterName] == '\n') {
			gt := strings.IndexByte(lower[afterName:], '>')
			if gt == -1 {
				return -1, -1
			}
			return from + pos, from + afterName + gt + 1
		}
		searchFrom = afterName
	}
}

type jsxFrameMode int

const (
	jsxModeCode jsxFrameMode = iota
	jsxModeMarkup
)

type jsxFrame struct {
	mode        jsxFrameMode
	braceDepth  int
	tagName     string
	regionStart int
}

func detectJSXContext(doc string, cursor int) completionContext {
	stack := []jsxFrame{{mode: jsxModeCode, braceDepth: 0}}
	i := 0

	for i < cursor {
		top := &stack[len(stack)-1]

		if top.mode == jsxModeCode {
			ch := doc[i]

			// Line comment // ...
			if ch == '/' && i+1 < cursor && doc[i+1] == '/' {
				nl := strings.IndexByte(doc[i+2:], '\n')
				if nl == -1 || i+2+nl >= cursor {
					return completionContext{}
				}
				i = i + 2 + nl + 1
				continue
			}

			// Block comment /* ... */
			if ch == '/' && i+1 < cursor && doc[i+1] == '*' {
				end := strings.Index(doc[i+2:], "*/")
				if end == -1 || i+2+end+2 > cursor {
					return completionContext{}
				}
				i = i + 2 + end + 2
				continue
			}

			// String literals
			if ch == '\'' || ch == '"' || ch == '`' {
				quote := ch
				i++
				for i < len(doc) && doc[i] != quote {
					if doc[i] == '\\' {
						i += 2
						continue
					}
					i++
				}
				if i >= cursor {
					return completionContext{}
				}
				i++ // consume closing quote
				continue
			}

			if ch == '{' {
				top.braceDepth++
				i++
				continue
			}
			if ch == '}' {
				if top.braceDepth > 0 {
					top.braceDepth--
				} else if len(stack) > 1 {
					stack = stack[:len(stack)-1]
					if stack[len(stack)-1].mode == jsxModeMarkup {
						stack[len(stack)-1].regionStart = i + 1
					}
				}
				i++
				continue
			}

			// Potential JSX opening tag or fragment
			if ch == '<' && canStartJSX(doc, i) {
				if i+1 < len(doc) && doc[i+1] == '>' {
					if i+2 > cursor {
						return completionContext{}
					}
					stack = append(stack, jsxFrame{mode: jsxModeMarkup, tagName: "", regionStart: i + 2})
					i += 2
					continue
				}
				if i+1 < len(doc) && isHTMLTagStartChar(doc[i+1]) {
					nameStart := i + 1
					nameEnd := nameStart
					for nameEnd < len(doc) && isHTMLTagIdentChar(doc[nameEnd]) {
						nameEnd++
					}
					tagClose := findTagClose(doc, nameEnd)
					if tagClose == -1 || tagClose >= cursor {
						return completionContext{}
					}
					tagName := doc[nameStart:nameEnd]
					selfClosed := tagClose > nameEnd && doc[tagClose-1] == '/'
					if !selfClosed && !voidHTMLTags[strings.ToLower(tagName)] {
						stack = append(stack, jsxFrame{mode: jsxModeMarkup, tagName: tagName, regionStart: tagClose + 1})
					}
					i = tagClose + 1
					continue
				}
			}

			i++
			continue
		}

		// jsxModeMarkup
		ch := doc[i]
		if ch == '{' {
			stack = append(stack, jsxFrame{mode: jsxModeCode, braceDepth: 0})
			i++
			continue
		}
		if ch == '<' {
			// Closing tag </Tag> or </>
			if i+1 < len(doc) && doc[i+1] == '/' {
				nameStart := i + 2
				nameEnd := nameStart
				for nameEnd < len(doc) && isHTMLTagIdentChar(doc[nameEnd]) {
					nameEnd++
				}
				gt := strings.IndexByte(doc[nameEnd:], '>')
				if gt == -1 || nameEnd+gt >= cursor {
					return completionContext{}
				}
				closeName := doc[nameStart:nameEnd]
				closeEnd := nameEnd + gt + 1
				// Pop matching markup frame
				for sIdx := len(stack) - 1; sIdx >= 0; sIdx-- {
					if stack[sIdx].mode == jsxModeMarkup && stack[sIdx].tagName == closeName {
						stack = stack[:sIdx]
						break
					}
				}
				if len(stack) == 0 {
					stack = []jsxFrame{{mode: jsxModeCode}}
				} else if stack[len(stack)-1].mode == jsxModeMarkup {
					stack[len(stack)-1].regionStart = closeEnd
				}
				i = closeEnd
				continue
			}

			// Fragment <>
			if i+1 < len(doc) && doc[i+1] == '>' {
				if i+2 > cursor {
					return completionContext{}
				}
				stack = append(stack, jsxFrame{mode: jsxModeMarkup, tagName: "", regionStart: i + 2})
				i += 2
				continue
			}

			// Nested opening tag <Tag ...>
			if i+1 < len(doc) && isHTMLTagStartChar(doc[i+1]) {
				nameStart := i + 1
				nameEnd := nameStart
				for nameEnd < len(doc) && isHTMLTagIdentChar(doc[nameEnd]) {
					nameEnd++
				}
				tagClose := findTagClose(doc, nameEnd)
				if tagClose == -1 || tagClose >= cursor {
					return completionContext{}
				}
				tagName := doc[nameStart:nameEnd]
				selfClosed := tagClose > nameEnd && doc[tagClose-1] == '/'
				if selfClosed || voidHTMLTags[strings.ToLower(tagName)] {
					top.regionStart = tagClose + 1
				} else {
					stack = append(stack, jsxFrame{mode: jsxModeMarkup, tagName: tagName, regionStart: tagClose + 1})
				}
				i = tagClose + 1
				continue
			}
		}

		i++
	}

	top := stack[len(stack)-1]
	if top.mode == jsxModeMarkup {
		return completionContext{syntax: "jsx", regionStart: top.regionStart}
	}

	// In jsxModeCode: allow completion in two specific cases:
	// 1. Directly inside `return (` / `return ` / `=> (` with only whitespace before the abbreviation
	// 2. Standalone single-expression snippet with no JS/TS statement structure (e.g. scratch buffer / unit tests)
	lineStart := lastLineStart(doc, 0, cursor)
	lineBefore := doc[lineStart:cursor]
	abbr := extractAbbreviation(lineBefore)
	if abbr == "" {
		return completionContext{}
	}
	beforeAbbrOffset := cursor - len(abbr)
	if isJSXReturnPosition(doc, beforeAbbrOffset) {
		return completionContext{syntax: "jsx", regionStart: lineStart}
	}
	if len(stack) == 1 && top.braceDepth == 0 && strings.TrimSpace(doc[:beforeAbbrOffset]) == "" {
		return completionContext{syntax: "jsx", regionStart: lineStart}
	}

	return completionContext{}
}

func canStartJSX(doc string, ltPos int) bool {
	j := ltPos - 1
	for j >= 0 && (doc[j] == ' ' || doc[j] == '\t' || doc[j] == '\n' || doc[j] == '\r') {
		j--
	}
	if j < 0 {
		return true
	}
	switch doc[j] {
	case '(', '[', '{', ',', ';', ':', '=', '?', '!', '&', '|', '>':
		return true
	}
	// Check keyword "return"
	if j >= 5 && doc[j-5:j+1] == "return" {
		if j-6 < 0 || !isHTMLTagIdentChar(doc[j-6]) {
			return true
		}
	}
	return false
}

func isJSXReturnPosition(doc string, beforeAbbr int) bool {
	j := beforeAbbr - 1
	for j >= 0 && (doc[j] == ' ' || doc[j] == '\t' || doc[j] == '\n' || doc[j] == '\r') {
		j--
	}
	if j < 0 {
		return false
	}
	if doc[j] == '(' {
		j--
		for j >= 0 && (doc[j] == ' ' || doc[j] == '\t' || doc[j] == '\n' || doc[j] == '\r') {
			j--
		}
		if j < 0 {
			return false
		}
	}
	// Preceded by "return" or "=>"
	if j >= 1 && doc[j-1:j+1] == "=>" {
		return true
	}
	if j >= 5 && doc[j-5:j+1] == "return" {
		if j-6 < 0 || !isHTMLTagIdentChar(doc[j-6]) {
			return true
		}
	}
	return false
}

func lastLineStart(doc string, minStart, cursor int) int {
	if cursor <= minStart {
		return minStart
	}
	nl := strings.LastIndexByte(doc[minStart:cursor], '\n')
	if nl == -1 {
		return minStart
	}
	return minStart + nl + 1
}

func hasPrecedingTokenOnLine(lineBeforeCursor string) bool {
	abbr := extractAbbreviation(lineBeforeCursor)
	if abbr == "" {
		return false
	}
	prefix := lineBeforeCursor[:len(lineBeforeCursor)-len(abbr)]
	return strings.TrimSpace(prefix) != ""
}
