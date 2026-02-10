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
