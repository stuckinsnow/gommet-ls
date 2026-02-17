package gommet

import (
	"testing"
)

func TestSortCSSProperties(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name: "sorts properties alphabetically",
			input: `.card {
  z-index: 10;
  display: flex;
  align-items: center;
  padding: 16px;
}`,
			expected: `.card {
  align-items: center;
  display: flex;
  padding: 16px;
  z-index: 10;
}`,
		},
		{
			name: "preserves nested blocks",
			input: `.nav {
  z-index: 5;
  display: flex;
  .link {
    color: red;
    background: blue;
  }
}`,
			expected: `.nav {
  display: flex;
  z-index: 5;
  .link {
    background: blue;
    color: red;
  }
}`,
		},
		{
			name: "already sorted unchanged",
			input: `.box {
  color: red;
  display: flex;
}`,
			expected: `.box {
  color: red;
  display: flex;
}`,
		},
		{
			name: "preserves multi-line values",
			input: `.card {
  z-index: 10;
  font-family:
    "Poppins", sans-serif;
  color: red;
}`,
			expected: `.card {
  color: red;
  font-family:
    "Poppins", sans-serif;
  z-index: 10;
}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := SortCSSProperties(tt.input)
			if result != tt.expected {
				t.Errorf("SortCSSProperties() =\n%s\nwant:\n%s", result, tt.expected)
			}
		})
	}
}

func TestSortCSSRulesBySelector(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:  "sorts rules alphabetically",
			input: ".footer { padding: 10px; }\n\n.card { display: flex; }\n\n.aside { width: 200px; }",
			expected: `.aside {
  width: 200px;
}

.card {
  display: flex;
}

.footer {
  padding: 10px;
}`,
		},
		{
			name:     "single rule returns empty",
			input:    ".card { display: flex; }",
			expected: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := SortCSSRulesBySelector(tt.input)
			if result != tt.expected {
				t.Errorf("SortCSSRulesBySelector() =\n%s\nwant:\n%s", result, tt.expected)
			}
		})
	}
}
