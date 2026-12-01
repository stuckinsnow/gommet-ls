package gommet

import (
	"fmt"
	"sort"
	"strings"
	"sync"
)

const maxDocPreviewLines = 100

func truncateDocPreview(s string, maxLines int) string {
	if maxLines <= 0 {
		return s
	}
	lines := strings.Split(s, "\n")
	if len(lines) <= maxLines {
		return s
	}
	remaining := len(lines) - maxLines
	return strings.Join(lines[:maxLines], "\n") + fmt.Sprintf("\n... (%d more lines)", remaining)
}

type Expander struct {
	documents sync.Map
	snippets  map[string]map[string]string
}

func NewExpander() *Expander {
	return &Expander{
		snippets: defaultSnippets(),
	}
}

type Position struct {
	Line      int `json:"line"`
	Character int `json:"character"`
}

type MarkupContent struct {
	Kind  string `json:"kind"`
	Value string `json:"value"`
}

type CompletionItem struct {
	Label            string         `json:"label"`
	Kind             int            `json:"kind"`
	Detail           string         `json:"detail,omitempty"`
	Documentation    *MarkupContent `json:"documentation,omitempty"`
	InsertText       string         `json:"insertText,omitempty"`
	InsertTextFormat int            `json:"insertTextFormat"`
	SortText         string         `json:"sortText,omitempty"`
	FilterText       string         `json:"filterText,omitempty"`
	TextEdit         *TextEdit      `json:"textEdit,omitempty"`
}

type TextEdit struct {
	Range   Range  `json:"range"`
	NewText string `json:"newText"`
}

type Range struct {
	Start Position `json:"start"`
	End   Position `json:"end"`
}

func (e *Expander) Complete(uri string, pos Position, ctx interface{}) []CompletionItem {
	doc, ok := e.documents.Load(uri)
	if !ok {
		return []CompletionItem{}
	}

	text := doc.(string)
	cctx := detectCompletionContext(uri, text, pos)
	if cctx.syntax == "" {
		return []CompletionItem{}
	}

	lines := strings.Split(text, "\n")
	if pos.Line >= len(lines) {
		return []CompletionItem{}
	}

	line := lines[pos.Line]
	if pos.Character > len(line) {
		pos.Character = len(line)
	}

	cursor, ok := positionToOffset(text, pos)
	if !ok {
		return []CompletionItem{}
	}
	lineStart := cursor - pos.Character
	extractStart := lineStart
	if cctx.regionStart > extractStart {
		extractStart = cctx.regionStart
	}
	if extractStart > cursor {
		return []CompletionItem{}
	}

	abbr := extractAbbreviation(text[extractStart:cursor])
	if abbr == "" {
		return []CompletionItem{}
	}

	syntax := cctx.syntax
	if (syntax == "html" || syntax == "jsx") && !e.shouldCompleteHTML(abbr) {
		return []CompletionItem{}
	}

	startChar := pos.Character - len(abbr)
	editRange := Range{
		Start: Position{Line: pos.Line, Character: startChar},
		End:   Position{Line: pos.Line, Character: pos.Character},
	}

	docLang := syntax
	if docLang == "jsx" {
		docLang = "html"
	}

	makeItem := func(label, expanded, sortPrefix string) CompletionItem {
		preview := truncateDocPreview(expanded, maxDocPreviewLines)
		documentation := "**Emmet Abbreviation**\n\n```" + docLang + "\n" + preview + "\n```"
		return CompletionItem{
			Label:  label,
			Kind:   15, // Snippet
			Detail: "Emmet Abbreviation",
			Documentation: &MarkupContent{
				Kind:  "markdown",
				Value: documentation,
			},
			InsertTextFormat: 2, // Snippet format
			SortText:         sortPrefix + label,
			FilterText:       label,
			TextEdit: &TextEdit{
				Range:   editRange,
				NewText: expanded,
			},
		}
	}

	var items []CompletionItem
	if expanded := e.expand(abbr, syntax); expanded != "" {
		items = append(items, makeItem(abbr, expanded, "0"))
	}

	if syntax == "css" && len(abbr) >= 2 {
		const maxPrefixItems = 15
		var keys []string
		for k := range e.snippets["css"] {
			if k != abbr && strings.HasPrefix(k, abbr) {
				keys = append(keys, k)
			}
		}
		sort.Strings(keys)
		if len(keys) > maxPrefixItems {
			keys = keys[:maxPrefixItems]
		}
		for _, k := range keys {
			items = append(items, makeItem(k, e.snippets["css"][k], "1"))
		}
	}

	if len(items) == 0 {
		return []CompletionItem{}
	}
	return items
}

func (e *Expander) UpdateDocument(uri, text string) {
	e.documents.Store(uri, text)
}

func (e *Expander) GetDocument(uri string) (string, bool) {
	doc, ok := e.documents.Load(uri)
	if !ok {
		return "", false
	}
	return doc.(string), true
}

func extractAbbreviation(text string) string {
	if text == "" {
		return ""
	}

	// Scan backwards from cursor, keeping track of {...} and [...] nesting
	// so spaces and arbitrary characters inside text blocks or attributes don't break extraction.
	braceDepth := 0
	bracketDepth := 0
	start := len(text) - 1
	for start >= 0 {
		ch := text[start]
		if ch == '}' {
			braceDepth++
			start--
			continue
		}
		if ch == '{' {
			if braceDepth > 0 {
				braceDepth--
				start--
				continue
			}
			// Unmatched '{' outside braces stops extraction
			start++
			break
		}
		if ch == ']' {
			bracketDepth++
			start--
			continue
		}
		if ch == '[' {
			if bracketDepth > 0 {
				bracketDepth--
				start--
				continue
			}
			// Could be start of an implicit-div attribute abbreviation like [data-id=1]
			start--
			continue
		}

		if braceDepth > 0 || bracketDepth > 0 {
			start--
			continue
		}

		if !isAbbreviationChar(ch) || ch == ' ' || ch == '\t' || ch == '<' {
			start++
			break
		}
		start--
	}

	if start < 0 {
		start = 0
	}

	abbr := strings.TrimSpace(text[start:])
	if len(abbr) == 0 || !isValidAbbreviation(abbr) {
		return ""
	}

	return abbr
}

func isAbbreviationChar(ch byte) bool {
	return (ch >= 'a' && ch <= 'z') ||
		(ch >= 'A' && ch <= 'Z') ||
		(ch >= '0' && ch <= '9') ||
		ch == '.' || ch == '#' || ch == '>' || ch == '+' || ch == '^' ||
		ch == '*' || ch == '[' || ch == ']' || ch == '(' ||
		ch == ')' || ch == '{' || ch == '}' || ch == ':' ||
		ch == '$' || ch == '@' || ch == '!' || ch == '-' ||
		ch == '_' || ch == '=' || ch == '"' || ch == '\'' ||
		ch == '/' || ch == '%' || ch == '|'
}

func isValidAbbreviation(abbr string) bool {
	if len(abbr) == 0 {
		return false
	}

	first := abbr[0]
	return (first >= 'a' && first <= 'z') ||
		(first >= 'A' && first <= 'Z') ||
		first == '.' || first == '#' || first == '!' ||
		first == '(' || first == '[' || first == '{' || first == '-'
}

func detectSyntax(uri string) string {
	lower := strings.ToLower(uri)
	if strings.HasSuffix(lower, ".css") || strings.HasSuffix(lower, ".scss") || strings.HasSuffix(lower, ".sass") || strings.HasSuffix(lower, ".less") {
		return "css"
	}
	if strings.HasSuffix(lower, ".jsx") || strings.HasSuffix(lower, ".tsx") {
		return "jsx"
	}
	if strings.HasSuffix(lower, ".html") || strings.HasSuffix(lower, ".htm") ||
		strings.HasSuffix(lower, ".gohtml") || strings.HasSuffix(lower, ".vue") ||
		strings.HasSuffix(lower, ".svelte") || strings.HasSuffix(lower, ".astro") ||
		strings.HasSuffix(lower, ".php") || strings.HasSuffix(lower, ".erb") ||
		strings.HasSuffix(lower, ".hbs") || strings.HasSuffix(lower, ".ejs") ||
		strings.HasSuffix(lower, ".templ") {
		return "html"
	}
	return ""
}

func (e *Expander) shouldCompleteHTML(abbr string) bool {
	// Any Emmet operator means the user is explicitly writing an Emmet abbreviation
	for i := 0; i < len(abbr); i++ {
		switch abbr[i] {
		case '.', '#', '>', '+', '^', '*', '[', ']', '(', ')', '{', '}', ':', '$', '@', '!', '/', '|':
			return true
		}
	}

	// Bare word: only complete known HTML/SVG tags, Emmet HTML snippets, or lorem generators
	if _, ok := knownHTMLTags[abbr]; ok {
		return true
	}
	if _, ok := e.snippets["html"][abbr]; ok {
		return true
	}
	if _, ok := elementSnippets[abbr]; ok {
		return true
	}
	return parseLoremTag(abbr) > 0
}

var knownHTMLTags = map[string]bool{
	"a": true, "abbr": true, "address": true, "area": true, "article": true,
	"aside": true, "audio": true, "b": true, "base": true, "bdi": true,
	"bdo": true, "blockquote": true, "body": true, "br": true, "button": true,
	"canvas": true, "caption": true, "cite": true, "code": true, "col": true,
	"colgroup": true, "data": true, "datalist": true, "dd": true, "del": true,
	"details": true, "dfn": true, "dialog": true, "div": true, "dl": true,
	"dt": true, "em": true, "embed": true, "fieldset": true, "figcaption": true,
	"figure": true, "footer": true, "form": true, "h1": true, "h2": true,
	"h3": true, "h4": true, "h5": true, "h6": true, "head": true,
	"header": true, "hgroup": true, "hr": true, "html": true, "i": true,
	"iframe": true, "img": true, "input": true, "ins": true, "kbd": true,
	"label": true, "legend": true, "li": true, "link": true, "main": true,
	"map": true, "mark": true, "menu": true, "meta": true, "meter": true,
	"nav": true, "noscript": true, "object": true, "ol": true, "optgroup": true,
	"option": true, "output": true, "p": true, "param": true, "picture": true,
	"pre": true, "progress": true, "q": true, "rp": true, "rt": true,
	"ruby": true, "s": true, "samp": true, "script": true, "search": true,
	"section": true, "select": true, "slot": true, "small": true, "source": true,
	"span": true, "strong": true, "style": true, "sub": true, "summary": true,
	"sup": true, "table": true, "tbody": true, "td": true, "template": true,
	"textarea": true, "tfoot": true, "th": true, "thead": true, "time": true,
	"title": true, "tr": true, "track": true, "u": true, "ul": true,
	"var": true, "video": true, "wbr": true,
	// Common SVG elements
	"svg": true, "path": true, "circle": true, "rect": true, "line": true,
	"polygon": true, "polyline": true, "ellipse": true, "g": true, "defs": true,
	"use": true, "symbol": true, "text": true, "tspan": true, "clipPath": true,
	"linearGradient": true, "radialGradient": true, "stop": true, "mask": true,
	"filter": true, "foreignObject": true,
}
