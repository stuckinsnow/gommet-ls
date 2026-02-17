package gommet

import (
	"testing"
)

func TestNestCSS(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name: "basic common prefix",
			input: `.app .header {
  display: flex;
}

.app .footer {
  padding: 10px;
}`,
			expected: `.app {
  .header {
    display: flex;
  }

  .footer {
    padding: 10px;
  }
}`,
		},
		{
			name: "parent with own properties",
			input: `.card {
  display: flex;
  max-width: 800px;
}

.card .title {
  font-size: 20px;
}

.card .body {
  padding: 16px;
}`,
			expected: `.card {
  display: flex;
  max-width: 800px;

  .title {
    font-size: 20px;
  }

  .body {
    padding: 16px;
  }
}`,
		},
		{
			name:     "no common prefix returns empty",
			input:    ".foo { color: red; }\n.bar { color: blue; }",
			expected: "",
		},
		{
			name:     "single rule returns empty",
			input:    ".app .header { display: flex; }",
			expected: "",
		},
		{
			name: "deeper nesting prefix",
			input: `.nav .menu .item {
  color: red;
}

.nav .menu .link {
  text-decoration: none;
}`,
			expected: `.nav .menu {
  .item {
    color: red;
  }

  .link {
    text-decoration: none;
  }
}`,
		},
		{
			name: "comma-separated selectors",
			input: `.widget .icon-bold,
.widget .icon-light,
.widget .icon-solid,
.widget [class^="icon-"],
.widget [class*=" icon-"] {
  font-family: "CustomIcons" !important;
  font-style: normal;
}`,
			expected: `.widget {
  .icon-bold,
  .icon-light,
  .icon-solid,
  [class^="icon-"],
  [class*=" icon-"] {
    font-family: "CustomIcons" !important;
    font-style: normal;
  }
}`,
		},
		{
			name: "comma-separated selectors with comment",
			input: `/* Ensure icon fonts render correctly */
.widget .icon-bold,
.widget .icon-light,
.widget .icon-solid,
.widget .icon-regular,
.widget .icon-brands,
.widget [class^="icon-"],
.widget [class*=" icon-"] {
  font-family:
    "Custom Icons 6 Free", "Custom Icons 6 Brands", "CustomIcons" !important;
  font-style: normal;
}`,
			expected: `/* Ensure icon fonts render correctly */
.widget {
  .icon-bold,
  .icon-light,
  .icon-solid,
  .icon-regular,
  .icon-brands,
  [class^="icon-"],
  [class*=" icon-"] {
    font-family:
    "Custom Icons 6 Free", "Custom Icons 6 Brands", "CustomIcons" !important;
    font-style: normal;
  }
}`,
		},
		{
			name: "multiple rules with comments",
			input: `/* Loading States */
.widget .loading {
  display: flex;
  align-items: center;
}

/* Error States */
.widget .error {
  color: var(--danger);
  padding: 20px;
}`,
			expected: `/* Loading States */
.widget {
  .loading {
    display: flex;
    align-items: center;
  }

  /* Error States */
  .error {
    color: var(--danger);
    padding: 20px;
  }
}`,
		},
		{
			name: "comma-separated plus already-nested block",
			input: `/* Custom icon overrides */
.dashboard .icon-sm,
.dashboard .icon-lg,
.dashboard [class^="ico-"] {
  font-weight: bold;
  line-height: 1;
}

/* Feedback states */
.dashboard {
  .status-ok,
  .status-warn {
    display: grid;
    gap: 8px;
  }

  .progress-bar {
    height: 6px;
    border-radius: 3px;
  }
}`,
			expected: `/* Custom icon overrides */
.dashboard {
  .icon-sm,
  .icon-lg,
  [class^="ico-"] {
    font-weight: bold;
    line-height: 1;
  }

  /* Feedback states */
  .status-ok,
  .status-warn {
    display: grid;
    gap: 8px;
  }
  .progress-bar {
    height: 6px;
    border-radius: 3px;
  }
}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := NestCSS(tt.input)
			if result != tt.expected {
				t.Errorf("NestCSS() =\n%s\nwant:\n%s", result, tt.expected)
			}
		})
	}
}

func TestParseCSSRules(t *testing.T) {
	input := `.a { color: red; }

/* comment */

.b { color: blue; }`

	rules := ParseCSSRules(input)
	if len(rules) != 2 {
		t.Fatalf("expected 2 rules, got %d", len(rules))
	}
	if rules[0].Selector != ".a" {
		t.Errorf("rule 0 selector = %q, want %q", rules[0].Selector, ".a")
	}
	if rules[1].Selector != ".b" {
		t.Errorf("rule 1 selector = %q, want %q", rules[1].Selector, ".b")
	}
	if rules[1].Comment != "/* comment */" {
		t.Errorf("rule 1 comment = %q, want %q", rules[1].Comment, "/* comment */")
	}
}
