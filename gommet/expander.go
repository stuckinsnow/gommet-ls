package gommet

import (
	"strings"
	"sync"
)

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
	lines := strings.Split(text, "\n")
	if pos.Line >= len(lines) {
		return []CompletionItem{}
	}
	
	line := lines[pos.Line]
	if pos.Character > len(line) {
		pos.Character = len(line)
	}
	
	abbr := extractAbbreviation(line[:pos.Character])
	
	if abbr == "" {
		return []CompletionItem{}
	}
	
	syntax := detectSyntax(uri)
	expanded := e.expand(abbr, syntax)
	
	if expanded == "" {
		return []CompletionItem{}
	}
	
	// Calculate the range to replace (the abbreviation)
	startChar := pos.Character - len(abbr)
	
	// Format documentation with preview
	documentation := "**Emmet Abbreviation**\n\n```" + syntax + "\n" + expanded + "\n```"
	
	return []CompletionItem{
		{
			Label:            abbr,
			Kind:             15, // Snippet
			Detail:           "Emmet Abbreviation",
			Documentation: &MarkupContent{
				Kind:  "markdown",
				Value: documentation,
			},
			InsertTextFormat: 2, // Snippet format
			SortText:         "0" + abbr,
			FilterText:       abbr,
			TextEdit: &TextEdit{
				Range: Range{
					Start: Position{Line: pos.Line, Character: startChar},
					End:   Position{Line: pos.Line, Character: pos.Character},
				},
				NewText: expanded,
			},
		},
	}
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
	
	// Find the start of abbreviation by looking backwards
	start := len(text) - 1
	for start >= 0 {
		ch := text[start]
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
		ch == '.' || ch == '#' || ch == '>' || ch == '+' ||
		ch == '*' || ch == '[' || ch == ']' || ch == '(' ||
		ch == ')' || ch == '{' || ch == '}' || ch == ':' ||
		ch == '$' || ch == '@' || ch == '!' || ch == '-' ||
		ch == '_' || ch == '=' || ch == '"' || ch == '\''
}

func isValidAbbreviation(abbr string) bool {
	if len(abbr) == 0 {
		return false
	}
	
	first := abbr[0]
	return (first >= 'a' && first <= 'z') ||
		(first >= 'A' && first <= 'Z') ||
		first == '.' || first == '#' || first == '!' ||
		first == '(' || first == '['
}

func detectSyntax(uri string) string {
	lower := strings.ToLower(uri)
	if strings.HasSuffix(lower, ".css") || strings.HasSuffix(lower, ".scss") || strings.HasSuffix(lower, ".sass") || strings.HasSuffix(lower, ".less") {
		return "css"
	}
	if strings.HasSuffix(lower, ".jsx") || strings.HasSuffix(lower, ".tsx") {
		return "jsx"
	}
	if strings.HasSuffix(lower, ".html") || strings.HasSuffix(lower, ".gohtml") {
		return "html"
	}
	return ""
}
