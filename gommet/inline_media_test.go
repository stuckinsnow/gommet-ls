package gommet

import (
	"testing"
)

func TestInlineMediaQuery(t *testing.T) {
	tests := []struct {
		name     string
		selected string
		fullDoc  string
		expected string
	}{
		{
			name: "flat inline",
			selected: `@media (width <= 900px) {
  .card {
    padding: 12px;
  }

  .title {
    font-size: 13px;
  }
}`,
			fullDoc: `.card {
  padding: 20px;
  display: flex;
}

.title {
  font-size: 16px;
  font-weight: 600;
}

@media (width <= 900px) {
  .card {
    padding: 12px;
  }

  .title {
    font-size: 13px;
  }
}`,
			expected: `.card {
  padding: 20px;
  display: flex;

  @media (width <= 900px) {
    padding: 12px;
  }
}

.title {
  font-size: 16px;
  font-weight: 600;

  @media (width <= 900px) {
    font-size: 13px;
  }
}
`,
		},
		{
			name: "nested wrapper with children",
			selected: `@media (width <= 900px) {
  .parent {
    flex-direction: column;

    .child-a {
      padding: 12px;
    }

    .child-b {
      font-size: 13px;
    }
  }
}`,
			fullDoc: `.parent {
  display: flex;

  .child-a {
    padding: 20px;
    color: red;
  }

  .child-b {
    font-size: 16px;
    font-weight: 600;
  }
}

@media (width <= 900px) {
  .parent {
    flex-direction: column;

    .child-a {
      padding: 12px;
    }

    .child-b {
      font-size: 13px;
    }
  }
}`,
			expected: `.parent {
  display: flex;

  @media (width <= 900px) {
    flex-direction: column;
  }

  .child-a {
    padding: 20px;
    color: red;
  }

    @media (width <= 900px) {
      padding: 12px;
    }

  .child-b {
    font-size: 16px;
    font-weight: 600;
  }

    @media (width <= 900px) {
      font-size: 13px;
    }
}
`,
		},
		{
			name:     "not a media query",
			selected: `.card { padding: 12px; }`,
			fullDoc:  `.card { padding: 12px; }`,
			expected: "",
		},
		{
			name: "no matching base rule",
			selected: `@media (width <= 900px) {
  .orphan {
    color: red;
  }
}`,
			fullDoc: `.card {
  display: flex;
}

@media (width <= 900px) {
  .orphan {
    color: red;
  }
}`,
			expected: "",
		},
		{
			name: "nested with multi-line comma selector",
			selected: `@media (width <= 900px) {
  .widget {
    flex-direction: column;

    .grid {
      gap: 8px;
    }
  }
}`,
			fullDoc: `.widget {
  .icon-a,
  .icon-b,
  [class^="fa-"],
  [class*=" fa-"] {
    font-family: Icons !important;
  }

  .grid {
    display: grid;
    gap: 16px;
  }
}

@media (width <= 900px) {
  .widget {
    flex-direction: column;

    .grid {
      gap: 8px;
    }
  }
}`,
			expected: `.widget {
  .icon-a,
  .icon-b,
  [class^="fa-"],
  [class*=" fa-"] {
    font-family: Icons !important;
  }

  @media (width <= 900px) {
    flex-direction: column;
  }

  .grid {
    display: grid;
    gap: 16px;
  }

    @media (width <= 900px) {
      gap: 8px;
    }
}
`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := InlineMediaQuery(tt.selected, tt.fullDoc)
			if result != tt.expected {
				t.Errorf("InlineMediaQuery() =\n%q\nwant:\n%q", result, tt.expected)
			}
		})
	}
}
