package gommet

import (
	"strings"
	"testing"
)

func TestExpandHTML(t *testing.T) {
	e := NewExpander()

	tests := []struct {
		abbr     string
		isJSX    bool
		contains []string
	}{
		{"div", false, []string{"<div>$0</div>"}},
		{"div.container", false, []string{`<div class="container">$0</div>`}},
		{"div.container", true, []string{`<div className="container">$0</div>`}},
		{"div#main", false, []string{`<div id="main">$0</div>`}},
		{"div.foo.bar", false, []string{`<div class="foo bar">$0</div>`}},
		{"p.hi", false, []string{`<p class="hi">$0</p>`}},
		{"div*2", false, []string{"<div></div>", "<div>$0</div>"}},
		{"div*2+p.hello", false, []string{"<div></div>", `<p class="hello">$0</p>`}},
		{"div*2+p.hello>div>article*2", false, []string{"<div></div>", `<p class="hello">`, "<article></article>", "<article>$0</article>"}},
		{"div.w-1/2.bg-black/50.hover:bg-blue-500", true, []string{`<div className="w-1/2 bg-black/50 hover:bg-blue-500">$0</div>`}},
		{"div.w-[200px].bg-[#111].!p-4", true, []string{`<div className="w-[200px] bg-[#111] !p-4">$0</div>`}},
		{"!", false, []string{"<!DOCTYPE html>"}},
	}

	for _, tt := range tests {
		t.Run(tt.abbr, func(t *testing.T) {
			result := e.expandHTML(tt.abbr, tt.isJSX)
			for _, expected := range tt.contains {
				if !strings.Contains(result, expected) {
					t.Errorf("expandHTML(%q, %v) = %q, want to contain %q", tt.abbr, tt.isJSX, result, expected)
				}
			}
		})
	}
}

func TestExpandCSS(t *testing.T) {
	e := NewExpander()

	tests := []struct {
		abbr     string
		expected string
	}{
		{"flex", "display: flex;"},
		{"text-center", "text-align: center;"},
		{"m-4", "margin: 1rem;"},
		{"absolute", "position: absolute;"},
		{"m-7", "margin: 1.75rem;"},
		{"p-1.5", "padding: 0.375rem;"},
		{"-mt-4", "margin-top: -1rem;"},
		{"size-6", "width: 1.5rem; height: 1.5rem;"},
		{"w-[320px]", "width: 320px;"},
		{"bg-[#111]", "background-color: #111;"},
		{"text-[14px]", "font-size: 14px;"},
		{"text-[#fff]", "color: #fff;"},
		{"truncate", "overflow: hidden; text-overflow: ellipsis; white-space: nowrap;"},
		{"place-items-center", "place-items: center;"},
	}

	for _, tt := range tests {
		t.Run(tt.abbr, func(t *testing.T) {
			result := e.expandCSS(tt.abbr)
			if result != tt.expected {
				t.Errorf("expandCSS(%q) = %q, want %q", tt.abbr, result, tt.expected)
			}
		})
	}
}

func TestCompleteTailwindAndPrefix(t *testing.T) {
	e := NewExpander()

	// HTML/JSX with slash + arbitrary brackets
	uriTSX := "file:///App.tsx"
	lineTSX := "    div.w-1/2.bg-black/50.w-[200px]"
	e.UpdateDocument(uriTSX, lineTSX)
	items := e.Complete(uriTSX, Position{Line: 0, Character: len(lineTSX)}, nil)
	if len(items) != 1 || items[0].TextEdit.NewText != `<div className="w-1/2 bg-black/50 w-[200px]">$0</div>` {
		t.Fatalf("unexpected TSX completion: %+v", items)
	}

	// CSS prefix completion
	uriCSS := "file:///style.css"
	lineCSS := "  justify-"
	e.UpdateDocument(uriCSS, lineCSS)
	cssItems := e.Complete(uriCSS, Position{Line: 0, Character: len(lineCSS)}, nil)
	if len(cssItems) < 5 {
		t.Fatalf("expected prefix completions for justify-, got %d", len(cssItems))
	}
}

func TestCompleteWithSpacesInBracesAndBrackets(t *testing.T) {
	e := NewExpander()

	tests := []struct {
		name string
		uri  string
		line string
		want string
	}{
		{
			name: "grouped multiplier with spaces in text",
			uri:  "file:///index.html",
			line: "  (dt{Term $}+dd{Def $})*2",
			want: "<dt>Term 1</dt>\n<dd>Def 1</dd>\n<dt>Term 2</dt>\n<dd>Def 2</dd>",
		},
		{
			name: "nested list with space in text",
			uri:  "file:///index.html",
			line: "  div#page>div.logo+ul#navigation>li*3>a{Item $}",
			want: "<div id=\"page\">\n\t<div class=\"logo\"></div>\n\t<ul id=\"navigation\">\n\t\t<li>\n\t\t\t<a href=\"\">Item 1</a>\n\t\t</li>\n\t\t<li>\n\t\t\t<a href=\"\">Item 2</a>\n\t\t</li>\n\t\t<li>\n\t\t\t<a href=\"\">Item 3</a>\n\t\t</li>\n\t</ul>\n</div>",
		},
		{
			name: "quoted attribute with space",
			uri:  "file:///index.html",
			line: `  p[title="Hello world" data-test=1]`,
			want: `<p title="Hello world" data-test="1"></p>`,
		},
		{
			name: "jsx expression prop with space",
			uri:  "file:///App.tsx",
			line: `  button[onClick={() => save()}]{Save item}`,
			want: `<button onClick={() => save()}>Save item</button>`,
		},
		{
			name: "vue file html completion",
			uri:  "file:///App.vue",
			line: `  ul>li*2>a{Link $}`,
			want: "<ul>\n\t<li>\n\t\t<a href=\"\">Link 1</a>\n\t</li>\n\t<li>\n\t\t<a href=\"\">Link 2</a>\n\t</li>\n</ul>",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e.UpdateDocument(tt.uri, tt.line)
			items := e.Complete(tt.uri, Position{Line: 0, Character: len(tt.line)}, nil)
			if len(items) == 0 {
				t.Fatalf("Complete(%q) returned 0 items", tt.line)
			}
			got := stripTabstops(items[0].TextEdit.NewText)
			if got != tt.want {
				t.Errorf("Complete(%q)\ngot:\n%s\nwant:\n%s", tt.line, got, tt.want)
			}
		})
	}
}

func TestCompleteHTMLBareWordFiltering(t *testing.T) {
	e := NewExpander()
	uri := "file:///index.html"

	shouldIgnore := []string{"d", "di", "he", "hello", "foobar", "MyComponent"}
	for _, word := range shouldIgnore {
		e.UpdateDocument(uri, word)
		if items := e.Complete(uri, Position{Line: 0, Character: len(word)}, nil); len(items) != 0 {
			t.Errorf("Complete(%q) returned %d items, want 0", word, len(items))
		}
	}

	shouldExpand := []string{"div", "p", "span", "svg", "div.box", "div#app", "div*2", "ul>li", "lorem", "lorem5", "btn", "foo.bar", "card*3", "MyComponent.box"}
	for _, abbr := range shouldExpand {
		e.UpdateDocument(uri, abbr)
		if items := e.Complete(uri, Position{Line: 0, Character: len(abbr)}, nil); len(items) == 0 {
			t.Errorf("Complete(%q) returned 0 items, want >= 1", abbr)
		}
	}
}

func TestMultiplierAndDocPreviewCap(t *testing.T) {
	e := NewExpander()
	uri := "file:///index.html"

	for _, abbr := range []string{"div*1000", "div*2000000000000000000000"} {
		e.UpdateDocument(uri, abbr)
		items := e.Complete(uri, Position{Line: 0, Character: len(abbr)}, nil)
		if len(items) == 0 {
			t.Fatalf("Complete(%q) returned 0 items", abbr)
		}
		lines := strings.Split(items[0].TextEdit.NewText, "\n")
		if len(lines) != maxMultiplier {
			t.Errorf("Complete(%q) produced %d lines, want %d", abbr, len(lines), maxMultiplier)
		}
	}

	// Nested multipliers should be bounded by maxTotalNodes and docs truncated at maxDocPreviewLines
	nested := "div*100>span*100"
	e.UpdateDocument(uri, nested)
	items := e.Complete(uri, Position{Line: 0, Character: len(nested)}, nil)
	if len(items) == 0 {
		t.Fatalf("Complete(%q) returned 0 items", nested)
	}
	if count := strings.Count(items[0].TextEdit.NewText, "<div") + strings.Count(items[0].TextEdit.NewText, "<span"); count > maxTotalNodes {
		t.Errorf("Complete(%q) rendered %d elements, want <= %d", nested, count, maxTotalNodes)
	}
	if !strings.Contains(items[0].Documentation.Value, "more lines)") {
		t.Errorf("Complete(%q) documentation was not truncated", nested)
	}
}
