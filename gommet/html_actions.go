package gommet

import "strings"

// RemoveTag implements Emmet's "Remove Tag" action: strips the outer HTML/JSX
// tag while preserving and re-indenting its inner content.
func RemoveTag(input string) (string, bool) {
	leadingWS, _, _, body, isSelfClosing, ok := parseOuterTag(input)
	if !ok {
		return "", false
	}
	if isSelfClosing || body == "" {
		return "", true
	}

	if !strings.Contains(body, "\n") {
		return body, true
	}

	// Strip leading newline after opening tag and trailing indentation line before closing tag
	body = strings.TrimPrefix(body, "\r\n")
	body = strings.TrimPrefix(body, "\n")
	if lastNL := strings.LastIndexByte(body, '\n'); lastNL != -1 {
		if strings.TrimSpace(body[lastNL+1:]) == "" {
			body = body[:lastNL]
			body = strings.TrimSuffix(body, "\r")
		}
	}

	lines := strings.Split(body, "\n")
	minIndent := -1
	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			continue
		}
		indent := countLeadingWS(line)
		if minIndent == -1 || indent < minIndent {
			minIndent = indent
		}
	}
	if minIndent < 0 {
		minIndent = 0
	}

	var out strings.Builder
	for i, line := range lines {
		if i > 0 {
			out.WriteByte('\n')
		}
		if strings.TrimSpace(line) == "" {
			continue
		}
		out.WriteString(leadingWS)
		if len(line) >= minIndent {
			out.WriteString(line[minIndent:])
		} else {
			out.WriteString(strings.TrimLeft(line, " \t"))
		}
	}
	return out.String(), true
}

// SplitJoinTag implements Emmet's "Split/Join Tag" action: toggles between
// self-closing (<tag />) and paired (<tag></tag>) forms.
func SplitJoinTag(input string) (string, bool) {
	leadingWS, tagName, openInner, _, isSelfClosing, ok := parseOuterTag(input)
	if !ok {
		return "", false
	}
	if isSelfClosing {
		return leadingWS + "<" + openInner + "></" + tagName + ">", true
	}
	return leadingWS + "<" + openInner + " />", true
}

func countLeadingWS(s string) int {
	i := 0
	for i < len(s) && (s[i] == ' ' || s[i] == '\t') {
		i++
	}
	return i
}

// parseOuterTag parses a single well-formed outer HTML/JSX tag from input.
func parseOuterTag(input string) (leadingWS, tagName, openInner, body string, isSelfClosing, ok bool) {
	trimmedRight := strings.TrimRight(input, " \t\r\n")
	if trimmedRight == "" {
		return
	}

	// Capture leading horizontal whitespace
	wsEnd := countLeadingWS(trimmedRight)
	leadingWS = trimmedRight[:wsEnd]
	s := trimmedRight[wsEnd:]

	if len(s) < 3 || s[0] != '<' || s[1] == '/' || s[1] == '!' || s[1] == '?' {
		return
	}

	// Parse opening tag name
	nameStart := 1
	nameEnd := nameStart
	for nameEnd < len(s) && isHTMLTagIdentChar(s[nameEnd]) {
		nameEnd++
	}
	if nameEnd == nameStart {
		return
	}
	tagName = s[nameStart:nameEnd]

	// Find end of opening tag '>'
	openEnd := findTagClose(s, nameEnd)
	if openEnd == -1 {
		return
	}

	// Check for self-closing tag
	if openEnd > nameEnd && s[openEnd-1] == '/' {
		if openEnd == len(s)-1 {
			openInner = strings.TrimRight(s[1:openEnd-1], " \t")
			return leadingWS, tagName, openInner, "", true, true
		}
		return
	}

	openInner = strings.TrimRight(s[1:openEnd], " \t")

	// Verify balanced tags through the rest of the string and that the outer tag closes at the very end
	stack := []string{tagName}
	pos := openEnd + 1
	for pos < len(s) {
		lt := strings.IndexByte(s[pos:], '<')
		if lt == -1 {
			break
		}
		pos += lt

		// Skip HTML comments
		if strings.HasPrefix(s[pos:], "<!--") {
			endComment := strings.Index(s[pos+4:], "-->")
			if endComment == -1 {
				return
			}
			pos = pos + 4 + endComment + 3
			continue
		}

		// Closing tag
		if pos+1 < len(s) && s[pos+1] == '/' {
			cNameStart := pos + 2
			cNameEnd := cNameStart
			for cNameEnd < len(s) && isHTMLTagIdentChar(s[cNameEnd]) {
				cNameEnd++
			}
			cClose := strings.IndexByte(s[cNameEnd:], '>')
			if cClose == -1 {
				return
			}
			cName := s[cNameStart:cNameEnd]
			closeEnd := cNameEnd + cClose

			if len(stack) == 0 || stack[len(stack)-1] != cName {
				return
			}
			stack = stack[:len(stack)-1]
			if len(stack) == 0 {
				// Outer tag closed; must be at the very end of the selection
				if closeEnd != len(s)-1 {
					return
				}
				body = s[openEnd+1 : pos]
				return leadingWS, tagName, openInner, body, false, true
			}
			pos = closeEnd + 1
			continue
		}

		// Nested opening tag
		if pos+1 < len(s) && isHTMLTagStartChar(s[pos+1]) {
			nStart := pos + 1
			nEnd := nStart
			for nEnd < len(s) && isHTMLTagIdentChar(s[nEnd]) {
				nEnd++
			}
			nClose := findTagClose(s, nEnd)
			if nClose == -1 {
				return
			}
			nName := s[nStart:nEnd]
			selfClosed := nClose > nEnd && s[nClose-1] == '/'
			if !selfClosed && !voidHTMLTags[strings.ToLower(nName)] {
				stack = append(stack, nName)
			}
			pos = nClose + 1
			continue
		}

		pos++
	}

	return
}

func findTagClose(s string, from int) int {
	inSingle := false
	inDouble := false
	braceDepth := 0
	for i := from; i < len(s); i++ {
		ch := s[i]
		if inSingle {
			if ch == '\'' {
				inSingle = false
			}
			continue
		}
		if inDouble {
			if ch == '"' {
				inDouble = false
			}
			continue
		}
		switch ch {
		case '\'':
			inSingle = true
		case '"':
			inDouble = true
		case '{':
			braceDepth++
		case '}':
			if braceDepth > 0 {
				braceDepth--
			}
		case '>':
			if braceDepth == 0 {
				return i
			}
		}
	}
	return -1
}

func isHTMLTagStartChar(ch byte) bool {
	return (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z')
}

func isHTMLTagIdentChar(ch byte) bool {
	return isHTMLTagStartChar(ch) || (ch >= '0' && ch <= '9') || ch == '-' || ch == '_' || ch == ':' || ch == '.'
}

// FindEnclosingTagRange finds the innermost well-formed HTML/JSX tag enclosing
// the given cursor position in doc. For multi-line tags that start on their own
// indented line, the returned range includes leading horizontal whitespace so
// RemoveTag/SplitJoinTag preserve indentation cleanly.
func FindEnclosingTagRange(doc string, pos Position) (Range, string, bool) {
	cursor, ok := positionToOffset(doc, pos)
	if !ok {
		return Range{}, "", false
	}

	type openEntry struct {
		name  string
		start int
	}
	type tagSpan struct {
		start int
		end   int
	}

	var stack []openEntry
	var candidates []tagSpan

	n := len(doc)
	i := 0
	for i < n {
		if doc[i] != '<' {
			i++
			continue
		}

		// Skip HTML comments
		if strings.HasPrefix(doc[i:], "<!--") {
			endComment := strings.Index(doc[i+4:], "-->")
			if endComment == -1 {
				break
			}
			i = i + 4 + endComment + 3
			continue
		}

		// Closing tag </Tag>
		if i+1 < n && doc[i+1] == '/' {
			nameStart := i + 2
			nameEnd := nameStart
			for nameEnd < n && isHTMLTagIdentChar(doc[nameEnd]) {
				nameEnd++
			}
			closeGT := strings.IndexByte(doc[nameEnd:], '>')
			if closeGT == -1 {
				i++
				continue
			}
			closeEnd := nameEnd + closeGT
			name := doc[nameStart:nameEnd]

			// Match against closest open tag of the same name (resilient to TS generics like useState<number>)
			for sIdx := len(stack) - 1; sIdx >= 0; sIdx-- {
				if stack[sIdx].name == name {
					candidates = append(candidates, tagSpan{
						start: stack[sIdx].start,
						end:   closeEnd + 1,
					})
					stack = stack[:sIdx]
					break
				}
			}
			i = closeEnd + 1
			continue
		}

		// Opening or self-closing tag <Tag ...>
		if i+1 < n && isHTMLTagStartChar(doc[i+1]) {
			nameStart := i + 1
			nameEnd := nameStart
			for nameEnd < n && isHTMLTagIdentChar(doc[nameEnd]) {
				nameEnd++
			}
			tagClose := findTagClose(doc, nameEnd)
			if tagClose == -1 {
				i++
				continue
			}
			name := doc[nameStart:nameEnd]
			selfClosed := tagClose > nameEnd && doc[tagClose-1] == '/'
			if selfClosed || voidHTMLTags[strings.ToLower(name)] {
				candidates = append(candidates, tagSpan{
					start: i,
					end:   tagClose + 1,
				})
			} else {
				stack = append(stack, openEntry{name: name, start: i})
			}
			i = tagClose + 1
			continue
		}

		i++
	}

	best := tagSpan{start: -1, end: -1}
	for _, c := range candidates {
		if c.start <= cursor && cursor <= c.end {
			if best.start == -1 || (c.end-c.start) < (best.end-best.start) {
				best = c
			}
		}
	}
	if best.start == -1 {
		return Range{}, "", false
	}

	// For multi-line tags, include leading horizontal whitespace on the opening line
	// if the opening '<' is the first non-whitespace character on that line.
	if strings.Contains(doc[best.start:best.end], "\n") {
		lineStart := strings.LastIndexByte(doc[:best.start], '\n') + 1
		if strings.Trim(doc[lineStart:best.start], " \t") == "" {
			best.start = lineStart
		}
	}

	rng := Range{
		Start: offsetToPosition(doc, best.start),
		End:   offsetToPosition(doc, best.end),
	}
	return rng, doc[best.start:best.end], true
}

func positionToOffset(doc string, pos Position) (int, bool) {
	if pos.Line < 0 || pos.Character < 0 {
		return 0, false
	}
	line := 0
	offset := 0
	for line < pos.Line {
		nl := strings.IndexByte(doc[offset:], '\n')
		if nl == -1 {
			return 0, false
		}
		offset += nl + 1
		line++
	}
	lineEnd := strings.IndexByte(doc[offset:], '\n')
	if lineEnd == -1 {
		lineEnd = len(doc) - offset
	}
	ch := pos.Character
	if ch > lineEnd {
		ch = lineEnd
	}
	return offset + ch, true
}

func offsetToPosition(doc string, offset int) Position {
	if offset < 0 {
		offset = 0
	}
	if offset > len(doc) {
		offset = len(doc)
	}
	line := 0
	lastNL := -1
	for i := 0; i < offset; i++ {
		if doc[i] == '\n' {
			line++
			lastNL = i
		}
	}
	return Position{
		Line:      line,
		Character: offset - (lastNL + 1),
	}
}
