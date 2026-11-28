package gommet

import "testing"

func TestRemoveTag(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "single line element",
			input: `<div class="box">Hello</div>`,
			want:  `Hello`,
		},
		{
			name:  "multiline with tab indentation dedents children",
			input: "<div class=\"wrapper\">\n\t<p>Hello</p>\n\t<span>World</span>\n</div>",
			want:  "<p>Hello</p>\n<span>World</span>",
		},
		{
			name:  "multiline with base indentation preserves base indent",
			input: "  <section>\n    <h1>Title</h1>\n    <p>Body</p>\n  </section>",
			want:  "  <h1>Title</h1>\n  <p>Body</p>",
		},
		{
			name:  "nested same-name tag only strips outer tag",
			input: "<div class=\"outer\">\n\t<div class=\"inner\">Hi</div>\n</div>",
			want:  "<div class=\"inner\">Hi</div>",
		},
		{
			name:  "self-closing tag removes completely",
			input: `<img src="a.png" alt="" />`,
			want:  ``,
		},
		{
			name:  "empty paired tag removes completely",
			input: `<span></span>`,
			want:  ``,
		},
		{
			name:  "plain text returns unchanged empty signal",
			input: `just plain text`,
			want:  ``,
		},
		{
			name:  "mismatched tags returns empty",
			input: `<div><p>hi</div>`,
			want:  ``,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := RemoveTag(tt.input)
			if tt.name == "plain text returns unchanged empty signal" || tt.name == "mismatched tags returns empty" {
				if ok {
					t.Errorf("RemoveTag(%q) = (%q, true), want ok=false", tt.input, got)
				}
				return
			}
			if !ok {
				t.Fatalf("RemoveTag(%q) returned ok=false, want %q", tt.input, tt.want)
			}
			if got != tt.want {
				t.Errorf("RemoveTag(%q)\ngot:\n%q\nwant:\n%q", tt.input, got, tt.want)
			}
		})
	}
}

func TestSplitJoinTag(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
		ok    bool
	}{
		{
			name:  "join empty paired tag",
			input: `<div class="box"></div>`,
			want:  `<div class="box" />`,
			ok:    true,
		},
		{
			name:  "join paired jsx component with content",
			input: "<MyCard className=\"active\">\n\t<p>ignored</p>\n</MyCard>",
			want:  `<MyCard className="active" />`,
			ok:    true,
		},
		{
			name:  "split self-closing tag with space",
			input: `<MyCard className="active" />`,
			want:  `<MyCard className="active"></MyCard>`,
			ok:    true,
		},
		{
			name:  "split self-closing tag without space",
			input: `<div/>`,
			want:  `<div></div>`,
			ok:    true,
		},
		{
			name:  "preserves leading indentation",
			input: "\t<Icon name=\"check\" />",
			want:  "\t<Icon name=\"check\"></Icon>",
			ok:    true,
		},
		{
			name:  "plain text returns false",
			input: `hello world`,
			want:  ``,
			ok:    false,
		},
		{
			name:  "mismatched tags returns false",
			input: `<div></span>`,
			want:  ``,
			ok:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := SplitJoinTag(tt.input)
			if ok != tt.ok {
				t.Fatalf("SplitJoinTag(%q) ok=%v, want %v (got=%q)", tt.input, ok, tt.ok, got)
			}
			if got != tt.want {
				t.Errorf("SplitJoinTag(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestFindEnclosingTagRange(t *testing.T) {
	tsxDoc := `export function App() {
  const [count, setCount] = useState<number>(0);
  return (
    <div className="wrapper">
      <Card title="hi">
        <span>{count}</span>
      </Card>
      <Icon name="check" />
    </div>
  );
}`

	t.Run("cursor on inner span", func(t *testing.T) {
		// Line 5: "        <span>{count}</span>", cursor on "count"
		rng, text, ok := FindEnclosingTagRange(tsxDoc, Position{Line: 5, Character: 16})
		if !ok {
			t.Fatal("expected enclosing tag, got ok=false")
		}
		if text != `<span>{count}</span>` {
			t.Errorf("got text %q, want %q", text, `<span>{count}</span>`)
		}
		if rng.Start != (Position{Line: 5, Character: 8}) || rng.End != (Position{Line: 5, Character: 28}) {
			t.Errorf("unexpected range: %+v", rng)
		}
		unwrapped, ok := RemoveTag(text)
		if !ok || unwrapped != "{count}" {
			t.Errorf("RemoveTag = (%q, %v), want ({count}, true)", unwrapped, ok)
		}
	})

	t.Run("cursor on opening Card tag selects multiline Card with indent", func(t *testing.T) {
		// Line 4: "      <Card title=\"hi\">", cursor on "Card"
		rng, text, ok := FindEnclosingTagRange(tsxDoc, Position{Line: 4, Character: 8})
		if !ok {
			t.Fatal("expected enclosing tag, got ok=false")
		}
		want := "      <Card title=\"hi\">\n        <span>{count}</span>\n      </Card>"
		if text != want {
			t.Errorf("got text:\n%q\nwant:\n%q", text, want)
		}
		if rng.Start != (Position{Line: 4, Character: 0}) || rng.End != (Position{Line: 6, Character: 13}) {
			t.Errorf("unexpected range: %+v", rng)
		}
		unwrapped, ok := RemoveTag(text)
		if !ok || unwrapped != "      <span>{count}</span>" {
			t.Errorf("RemoveTag = (%q, %v), want (\"      <span>{count}</span>\", true)", unwrapped, ok)
		}
	})

	t.Run("cursor on self-closing Icon tag", func(t *testing.T) {
		// Line 7: "      <Icon name=\"check\" />"
		_, text, ok := FindEnclosingTagRange(tsxDoc, Position{Line: 7, Character: 10})
		if !ok {
			t.Fatal("expected enclosing tag, got ok=false")
		}
		if text != `<Icon name="check" />` {
			t.Errorf("got text %q, want %q", text, `<Icon name="check" />`)
		}
		split, ok := SplitJoinTag(text)
		if !ok || split != `<Icon name="check"></Icon>` {
			t.Errorf("SplitJoinTag = (%q, %v), want (<Icon name=\"check\"></Icon>, true)", split, ok)
		}
	})

	t.Run("cursor outside JSX on TypeScript generic returns false", func(t *testing.T) {
		// Line 1: "  const [count, setCount] = useState<number>(0);"
		_, text, ok := FindEnclosingTagRange(tsxDoc, Position{Line: 1, Character: 38})
		if ok {
			t.Errorf("expected ok=false on TS generic, got text=%q", text)
		}
	})
}
