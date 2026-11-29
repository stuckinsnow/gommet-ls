package gommet

import (
	"strings"
	"testing"
)

// helper to place a '|' cursor marker in a document and run Complete at that position.
func completeAtCursor(t *testing.T, e *Expander, uri, docWithCursor string) []CompletionItem {
	t.Helper()
	idx := strings.IndexByte(docWithCursor, '|')
	if idx == -1 {
		t.Fatalf("missing '|' cursor marker in test document")
	}
	doc := docWithCursor[:idx] + docWithCursor[idx+1:]
	pos := offsetToPosition(doc, idx)
	e.UpdateDocument(uri, doc)
	return e.Complete(uri, pos, nil)
}

func TestContextAwareHTML(t *testing.T) {
	e := NewExpander()

	t.Run("suppressed inside opening tag attributes", func(t *testing.T) {
		items := completeAtCursor(t, e, "file:///index.html", `<div class="btn" id|>`)
		if len(items) != 0 {
			t.Errorf("expected 0 completions inside HTML tag attributes, got %d (%+v)", len(items), items)
		}
	})

	t.Run("suppressed inside attribute value", func(t *testing.T) {
		items := completeAtCursor(t, e, "file:///index.html", `<div class="btn|"></div>`)
		if len(items) != 0 {
			t.Errorf("expected 0 completions inside class attribute value, got %d", len(items))
		}
	})

	t.Run("suppressed inside HTML comment", func(t *testing.T) {
		items := completeAtCursor(t, e, "file:///index.html", `<!-- div.card| -->`)
		if len(items) != 0 {
			t.Errorf("expected 0 completions inside HTML comment, got %d", len(items))
		}
	})

	t.Run("suppressed inside script tag", func(t *testing.T) {
		doc := "<script>\n  const div|\n</script>"
		items := completeAtCursor(t, e, "file:///index.html", doc)
		if len(items) != 0 {
			t.Errorf("expected 0 completions inside <script>, got %d", len(items))
		}
	})

	t.Run("active in HTML body between tags", func(t *testing.T) {
		items := completeAtCursor(t, e, "file:///index.html", `<div class="card">p.lead|</div>`)
		if len(items) == 0 {
			t.Fatalf("expected HTML completion between tags, got 0")
		}
		got := stripTabstops(items[0].TextEdit.NewText)
		want := `<p class="lead"></p>`
		if got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	})

	t.Run("switches to CSS inside style tag rule body", func(t *testing.T) {
		doc := "<style>\n  .card {\n    df|\n  }\n</style>"
		items := completeAtCursor(t, e, "file:///index.html", doc)
		if len(items) == 0 {
			t.Fatalf("expected CSS completion inside <style> rule body, got 0")
		}
		got := stripTabstops(items[0].TextEdit.NewText)
		if got != "display: flex;" {
			t.Errorf("got %q, want %q", got, "display: flex;")
		}
	})

	t.Run("suppressed in selector inside style tag", func(t *testing.T) {
		doc := "<style>\n  .card p| {\n    margin: 0;\n  }\n</style>"
		items := completeAtCursor(t, e, "file:///index.html", doc)
		if len(items) != 0 {
			t.Errorf("expected 0 completions in CSS selector inside <style>, got %d (%+v)", len(items), items)
		}
	})

	t.Run("switches to CSS inside inline style attribute", func(t *testing.T) {
		items := completeAtCursor(t, e, "file:///index.html", `<div style="df|"></div>`)
		if len(items) == 0 {
			t.Fatalf("expected CSS completion inside style attribute, got 0")
		}
		got := stripTabstops(items[0].TextEdit.NewText)
		if got != "display: flex;" {
			t.Errorf("got %q, want %q", got, "display: flex;")
		}
	})

	t.Run("switches to CSS inside inline style attribute after semicolon", func(t *testing.T) {
		items := completeAtCursor(t, e, "file:///index.html", `<div style="color: red; p10|"></div>`)
		if len(items) == 0 {
			t.Fatalf("expected CSS completion after ';' in style attribute, got 0")
		}
		got := stripTabstops(items[0].TextEdit.NewText)
		if got != "padding: 10px;" {
			t.Errorf("got %q, want %q", got, "padding: 10px;")
		}
	})

	t.Run("switches to CSS inside Vue style block", func(t *testing.T) {
		doc := "<template>\n  <div></div>\n</template>\n<style scoped>\n.btn {\n  jcc|\n}\n</style>"
		items := completeAtCursor(t, e, "file:///App.vue", doc)
		if len(items) == 0 {
			t.Fatalf("expected CSS completion inside Vue <style scoped>, got 0")
		}
		got := stripTabstops(items[0].TextEdit.NewText)
		if got != "justify-content: center;" {
			t.Errorf("got %q, want %q", got, "justify-content: center;")
		}
	})
}

func TestContextAwareCSS(t *testing.T) {
	e := NewExpander()

	t.Run("suppressed in CSS selector", func(t *testing.T) {
		doc := ".card p| {\n  margin: 0;\n}"
		items := completeAtCursor(t, e, "file:///style.css", doc)
		if len(items) != 0 {
			t.Errorf("expected 0 completions in CSS selector, got %d (%+v)", len(items), items)
		}
	})

	t.Run("active inside CSS rule body", func(t *testing.T) {
		doc := ".card p {\n  p10|\n}"
		items := completeAtCursor(t, e, "file:///style.css", doc)
		if len(items) == 0 {
			t.Fatalf("expected CSS completion inside rule body, got 0")
		}
		got := stripTabstops(items[0].TextEdit.NewText)
		if got != "padding: 10px;" {
			t.Errorf("got %q, want %q", got, "padding: 10px;")
		}
	})

	t.Run("suppressed inside CSS comment", func(t *testing.T) {
		doc := ".card {\n  /* p10| */\n}"
		items := completeAtCursor(t, e, "file:///style.css", doc)
		if len(items) != 0 {
			t.Errorf("expected 0 completions inside CSS comment, got %d", len(items))
		}
	})

	t.Run("suppressed after property colon and space", func(t *testing.T) {
		doc := ".card {\n  color: red|\n}"
		items := completeAtCursor(t, e, "file:///style.css", doc)
		if len(items) != 0 {
			t.Errorf("expected 0 completions inside CSS property value, got %d (%+v)", len(items), items)
		}
	})

	t.Run("active inside nested SCSS rule body", func(t *testing.T) {
		doc := ".card {\n  .title {\n    df|\n  }\n}"
		items := completeAtCursor(t, e, "file:///style.scss", doc)
		if len(items) == 0 {
			t.Fatalf("expected CSS completion inside nested SCSS rule, got 0")
		}
		got := stripTabstops(items[0].TextEdit.NewText)
		if got != "display: flex;" {
			t.Errorf("got %q, want %q", got, "display: flex;")
		}
	})
}

func TestContextAwareJSX(t *testing.T) {
	e := NewExpander()

	t.Run("suppressed in JS/TS variable declaration", func(t *testing.T) {
		doc := "function App() {\n  const count| = useState(0);\n  return <div className=\"box\"></div>;\n}"
		items := completeAtCursor(t, e, "file:///App.tsx", doc)
		if len(items) != 0 {
			t.Errorf("expected 0 completions in TS declaration, got %d (%+v)", len(items), items)
		}
	})

	t.Run("suppressed in JS/TS expression outside JSX", func(t *testing.T) {
		doc := "function App() {\n  const x = foo|\n  return <div />;\n}"
		items := completeAtCursor(t, e, "file:///App.tsx", doc)
		if len(items) != 0 {
			t.Errorf("expected 0 completions in JS expression, got %d (%+v)", len(items), items)
		}
	})

	t.Run("active inside JSX element", func(t *testing.T) {
		doc := "function App() {\n  const count = useState(0);\n  return <div className=\"box\">p|</div>;\n}"
		items := completeAtCursor(t, e, "file:///App.tsx", doc)
		if len(items) == 0 {
			t.Fatalf("expected JSX completion inside <div>, got 0")
		}
		got := stripTabstops(items[0].TextEdit.NewText)
		if got != "<p></p>" {
			t.Errorf("got %q, want %q", got, "<p></p>")
		}
	})

	t.Run("suppressed inside JSX opening tag attributes", func(t *testing.T) {
		doc := "function App() {\n  return <div className=\"btn\" id|></div>;\n}"
		items := completeAtCursor(t, e, "file:///App.tsx", doc)
		if len(items) != 0 {
			t.Errorf("expected 0 completions inside JSX opening tag, got %d (%+v)", len(items), items)
		}
	})

	t.Run("suppressed inside JSX expression braces", func(t *testing.T) {
		doc := "function App() {\n  return <div>{count|}</div>;\n}"
		items := completeAtCursor(t, e, "file:///App.tsx", doc)
		if len(items) != 0 {
			t.Errorf("expected 0 completions inside JSX {expr}, got %d (%+v)", len(items), items)
		}
	})

	t.Run("active inside nested JSX inside expression braces", func(t *testing.T) {
		doc := "function App() {\n  return <ul>{items.map(i => <li>span.label|</li>)}</ul>;\n}"
		items := completeAtCursor(t, e, "file:///App.tsx", doc)
		if len(items) == 0 {
			t.Fatalf("expected JSX completion inside nested <li>, got 0")
		}
		got := stripTabstops(items[0].TextEdit.NewText)
		if got != `<span className="label"></span>` {
			t.Errorf("got %q, want %q", got, `<span className="label"></span>`)
		}
	})

	t.Run("active directly inside return parens", func(t *testing.T) {
		doc := "function App() {\n  return (\n    div.card|\n  );\n}"
		items := completeAtCursor(t, e, "file:///App.tsx", doc)
		if len(items) == 0 {
			t.Fatalf("expected JSX completion inside return (...), got 0")
		}
		got := stripTabstops(items[0].TextEdit.NewText)
		if got != `<div className="card"></div>` {
			t.Errorf("got %q, want %q", got, `<div className="card"></div>`)
		}
	})
}
