package gommet

import (
	"testing"
)

func TestNestPseudoSelectors(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name: "hover and active",
			input: `.cta-button {
  padding: 16px 24px;
  color: white;
}

.cta-button:hover {
  opacity: 0.9;
  transform: translateY(-1px);
}

.cta-button:active {
  transform: translateY(0);
}`,
			expected: `.cta-button {
  padding: 16px 24px;
  color: white;

  &:hover {
    opacity: 0.9;
    transform: translateY(-1px);
  }

  &:active {
    transform: translateY(0);
  }
}`,
		},
		{
			name: "pseudo-element",
			input: `.option-color {
  border-radius: 50%;
  width: 36px;
}

.option-color::after {
  content: "";
  position: absolute;
}`,
			expected: `.option-color {
  border-radius: 50%;
  width: 36px;

  &::after {
    content: "";
    position: absolute;
  }
}`,
		},
		{
			name: "no pseudos returns empty",
			input: `.foo {
  color: red;
}

.bar {
  color: blue;
}`,
			expected: "",
		},
		{
			name: "single rule returns empty",
			input: `.foo:hover { color: red; }`,
			expected: "",
		},
		{
			name: "pseudos without base rule",
			input: `.btn:hover {
  opacity: 0.9;
}

.btn:active {
  opacity: 1;
}`,
			expected: `.btn {
  &:hover {
    opacity: 0.9;
  }

  &:active {
    opacity: 1;
  }
}`,
		},
		{
			name: "preserves blank lines and comments in body",
			input: `.gallery {
  display: flex;
  gap: 12px;

  /* scrollbar styling */
  scrollbar-width: thin;
}

.gallery::-webkit-scrollbar {
  height: 6px;
}`,
			expected: `.gallery {
  display: flex;
  gap: 12px;

  /* scrollbar styling */
  scrollbar-width: thin;

  &::-webkit-scrollbar {
    height: 6px;
  }
}`,
		},
		{
			name: "mixed base and non-base rules",
			input: `.card {
  display: flex;
}

.card:hover {
  box-shadow: 0 4px 12px;
}

.title {
  font-size: 16px;
}`,
			expected: `.card {
  display: flex;

  &:hover {
    box-shadow: 0 4px 12px;
  }
}

.title {
  font-size: 16px;
}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := NestPseudoSelectors(tt.input)
			if result != tt.expected {
				t.Errorf("NestPseudoSelectors() =\n%q\nwant:\n%q", result, tt.expected)
			}
		})
	}
}
