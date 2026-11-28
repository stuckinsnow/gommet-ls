package lsp

import (
	"encoding/json"
	"strings"

	"gommet-ls/gommet"
)

type CodeActionParams struct {
	TextDocument struct {
		URI string `json:"uri"`
	} `json:"textDocument"`
	Range   CodeActionRange   `json:"range"`
	Context CodeActionContext `json:"context"`
}

type CodeActionRange struct {
	Start Position `json:"start"`
	End   Position `json:"end"`
}

type CodeActionContext struct {
	Diagnostics []interface{} `json:"diagnostics"`
	Only        []string      `json:"only,omitempty"`
}

type CodeAction struct {
	Title string         `json:"title"`
	Kind  string         `json:"kind,omitempty"`
	Edit  *WorkspaceEdit `json:"edit,omitempty"`
}

type WorkspaceEdit struct {
	Changes map[string][]TextEdit `json:"changes"`
}

type TextEdit struct {
	Range   CodeActionRange `json:"range"`
	NewText string          `json:"newText"`
}

func (s *Server) handleCodeAction(msg *Message) *Message {
	var params CodeActionParams
	if err := json.Unmarshal(msg.Params, &params); err != nil {
		return &Message{ID: msg.ID, Result: []CodeAction{}}
	}

	uri := params.TextDocument.URI
	if !isCSS(uri) && !isHTML(uri) {
		return &Message{ID: msg.ID, Result: []CodeAction{}}
	}

	doc, ok := s.expander.GetDocument(uri)
	if !ok {
		return &Message{ID: msg.ID, Result: []CodeAction{}}
	}

	lines := splitLines(doc)
	selected := extractRange(lines, params.Range)

	var actions []CodeAction

	// HTML/JS: Emmet & BEM code actions
	if isHTML(uri) {
		if selected != "" {
			if bem := gommet.BEMifyHTML(selected); bem != "" {
				actions = append(actions, CodeAction{
					Title: "Convert class names to BEM",
					Kind:  "refactor.rewrite",
					Edit:  makeEdit(uri, params.Range, bem),
				})
			}
			if unwrapped, ok := gommet.RemoveTag(selected); ok {
				actions = append(actions, CodeAction{
					Title: "Emmet: Remove Tag",
					Kind:  "refactor.rewrite",
					Edit:  makeEdit(uri, params.Range, unwrapped),
				})
			}
			if toggled, ok := gommet.SplitJoinTag(selected); ok {
				actions = append(actions, CodeAction{
					Title: "Emmet: Split/Join Tag",
					Kind:  "refactor.rewrite",
					Edit:  makeEdit(uri, params.Range, toggled),
				})
			}
			return &Message{ID: msg.ID, Result: actions}
		}

		// Normal mode (no selection): find innermost enclosing tag under cursor
		pos := gommet.Position{
			Line:      params.Range.Start.Line,
			Character: params.Range.Start.Character,
		}
		if tagRange, tagText, ok := gommet.FindEnclosingTagRange(doc, pos); ok {
			lspRange := CodeActionRange{
				Start: Position{Line: tagRange.Start.Line, Character: tagRange.Start.Character},
				End:   Position{Line: tagRange.End.Line, Character: tagRange.End.Character},
			}
			if unwrapped, ok := gommet.RemoveTag(tagText); ok {
				actions = append(actions, CodeAction{
					Title: "Emmet: Remove Tag",
					Kind:  "refactor.rewrite",
					Edit:  makeEdit(uri, lspRange, unwrapped),
				})
			}
			if toggled, ok := gommet.SplitJoinTag(tagText); ok {
				actions = append(actions, CodeAction{
					Title: "Emmet: Split/Join Tag",
					Kind:  "refactor.rewrite",
					Edit:  makeEdit(uri, lspRange, toggled),
				})
			}
		}
		return &Message{ID: msg.ID, Result: actions}
	}

	if selected == "" {
		return &Message{ID: msg.ID, Result: []CodeAction{}}
	}

	// Nest CSS under common parent
	if nested := gommet.NestCSS(selected); nested != "" {
		actions = append(actions, CodeAction{
			Title: "Nest CSS under common parent",
			Kind:  "refactor.rewrite",
			Edit:  makeEdit(uri, params.Range, nested),
		})
	}

	// Sort properties alphabetically within rules
	if sorted := gommet.SortCSSProperties(selected); sorted != selected {
		actions = append(actions, CodeAction{
			Title: "Sort CSS properties alphabetically",
			Kind:  "refactor.rewrite",
			Edit:  makeEdit(uri, params.Range, sorted),
		})
	}

	// Sort rules by selector
	if sorted := gommet.SortCSSRulesBySelector(selected); sorted != "" && sorted != selected {
		actions = append(actions, CodeAction{
			Title: "Sort CSS rules by selector",
			Kind:  "refactor.rewrite",
			Edit:  makeEdit(uri, params.Range, sorted),
		})
	}

	// Inline media query into base rules
	if inlined := gommet.InlineMediaQuery(selected, doc); inlined != "" {
		actions = append(actions, CodeAction{
			Title: "Inline media query into base rules",
			Kind:  "refactor.rewrite",
			Edit:  makeFullDocEdit(uri, lines, inlined),
		})
	}

	// Nest pseudo-selectors (:hover, :active, ::before, etc.)
	if nested := gommet.NestPseudoSelectors(selected); nested != "" {
		actions = append(actions, CodeAction{
			Title: "Nest pseudo-selectors",
			Kind:  "refactor.rewrite",
			Edit:  makeEdit(uri, params.Range, nested),
		})
	}

	// Nest by hyphenated suffix (&-title, &-subtitle, etc.)
	if nested := gommet.NestBySuffix(selected); nested != "" {
		actions = append(actions, CodeAction{
			Title: "Nest by suffix (&-)",
			Kind:  "refactor.rewrite",
			Edit:  makeEdit(uri, params.Range, nested),
		})
	}

	// Convert to BEM nesting (&__element, &--modifier) — SCSS only
	if isSCSS(uri) {
		if bem := gommet.NestBEM(selected); bem != "" {
			actions = append(actions, CodeAction{
				Title: "Convert to BEM nesting (&__)",
				Kind:  "refactor.rewrite",
				Edit:  makeEdit(uri, params.Range, bem),
			})
		}
	}

	return &Message{ID: msg.ID, Result: actions}
}

func makeEdit(uri string, r CodeActionRange, text string) *WorkspaceEdit {
	return &WorkspaceEdit{Changes: map[string][]TextEdit{
		uri: {{Range: r, NewText: text}},
	}}
}

func makeFullDocEdit(uri string, lines []string, text string) *WorkspaceEdit {
	lastLine := len(lines) - 1
	if lastLine < 0 {
		lastLine = 0
	}
	lastChar := 0
	if lastLine < len(lines) {
		lastChar = len(lines[lastLine])
	}
	return &WorkspaceEdit{Changes: map[string][]TextEdit{
		uri: {{
			Range: CodeActionRange{
				Start: Position{Line: 0, Character: 0},
				End:   Position{Line: lastLine, Character: lastChar},
			},
			NewText: text,
		}},
	}}
}

func isHTML(uri string) bool {
	lower := strings.ToLower(uri)
	return strings.HasSuffix(lower, ".html") ||
		strings.HasSuffix(lower, ".htm") ||
		strings.HasSuffix(lower, ".gohtml") ||
		strings.HasSuffix(lower, ".jsx") ||
		strings.HasSuffix(lower, ".tsx") ||
		strings.HasSuffix(lower, ".js") ||
		strings.HasSuffix(lower, ".ts") ||
		strings.HasSuffix(lower, ".vue") ||
		strings.HasSuffix(lower, ".svelte") ||
		strings.HasSuffix(lower, ".astro") ||
		strings.HasSuffix(lower, ".php") ||
		strings.HasSuffix(lower, ".templ")
}

func isCSS(uri string) bool {
	lower := strings.ToLower(uri)
	return strings.HasSuffix(lower, ".css") ||
		strings.HasSuffix(lower, ".scss") ||
		strings.HasSuffix(lower, ".sass") ||
		strings.HasSuffix(lower, ".less")
}

func isSCSS(uri string) bool {
	lower := strings.ToLower(uri)
	return strings.HasSuffix(lower, ".scss") ||
		strings.HasSuffix(lower, ".sass") ||
		strings.HasSuffix(lower, ".less")
}

func splitLines(text string) []string {
	return strings.Split(text, "\n")
}

func extractRange(lines []string, r CodeActionRange) string {
	if r.Start.Line == r.End.Line && r.Start.Character == r.End.Character {
		return ""
	}
	if r.Start.Line >= len(lines) || r.End.Line >= len(lines) {
		return ""
	}

	if r.Start.Line == r.End.Line {
		line := lines[r.Start.Line]
		end := r.End.Character
		if end > len(line) {
			end = len(line)
		}
		return line[r.Start.Character:end]
	}

	var b []byte
	first := lines[r.Start.Line]
	start := r.Start.Character
	if start > len(first) {
		start = len(first)
	}
	b = append(b, first[start:]...)
	b = append(b, '\n')

	for i := r.Start.Line + 1; i < r.End.Line; i++ {
		b = append(b, lines[i]...)
		b = append(b, '\n')
	}

	last := lines[r.End.Line]
	end := r.End.Character
	if end > len(last) {
		end = len(last)
	}
	b = append(b, last[:end]...)

	return string(b)
}
