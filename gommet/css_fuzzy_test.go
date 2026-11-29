package gommet

import "testing"

func TestFuzzyCSSMatching(t *testing.T) {
	e := NewExpander()

	tests := []struct {
		name string
		abbr string
		want string
	}{
		// Colon-separated property:value fuzzy matching
		{"display flex via colon", "d:f", "display: flex;"},
		{"display inline-flex", "dif", "display: inline-flex;"},
		{"overflow hidden via colon", "ov:h", "overflow: hidden;"},
		{"overflow hidden compact", "ovh", "overflow: hidden;"},
		{"position absolute via colon", "pos:a", "position: absolute;"},
		{"position absolute compact", "pa", "position: absolute;"},
		{"border-radius via bdr", "bdr", "border-radius: ;"},
		{"border-radius via brs5", "brs5", "border-radius: 5px;"},
		{"border-radius via bdrs5", "bdrs5", "border-radius: 5px;"},
		{"transform rotate", "trf:r", "transform: rotate();"},
		{"pointer-events none via colon", "pe:n", "pointer-events: none;"},
		{"pointer-events none compact", "pen", "pointer-events: none;"},
		{"user-select none via colon", "us:n", "user-select: none;"},
		{"user-select none compact", "usn", "user-select: none;"},

		// Complex values: numeric + keyword + embedded color
		{"border shorthand with color", "bd1-s#f", "border: 1px solid #fff;"},
		{"margin numeric and auto keyword", "m10-a", "margin: 10px auto;"},
		{"margin 0 auto with dash", "m0-a", "margin: 0 auto;"},
		{"border none via keyword", "bd:n", "border: none;"},
		{"align-items center via colon", "ai:c", "align-items: center;"},
		{"justify-content space-between via colon", "jc:sb", "justify-content: space-between;"},
		{"flex-direction column via colon", "fd:c", "flex-direction: column;"},
		{"background-color hex", "bgc#123", "background-color: #123;"},
		{"box-shadow with color alpha", "bxsh0-2-4#0.2", "box-shadow: 0 2px 4px rgba(0, 0, 0, 0.2);"},

		// Important modifier with fuzzy
		{"fuzzy with important", "ovh!", "overflow: hidden !important;"},
		{"fuzzy colon with important", "pe:n!", "pointer-events: none !important;"},

		// Chained fuzzy abbreviations
		{"chained fuzzy", "d:f+ai:c+jc:sb", "display: flex;\nalign-items: center;\njustify-content: space-between;"},

		// Nonsense must NOT produce false positives
		{"nonsense with number", "foo10", ""},
		{"nonsense word", "xyzzy", ""},
		{"nonsense with colon", "qqq:zzz", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := stripTabstops(e.expandCSS(tt.abbr))
			if got != tt.want {
				t.Errorf("expandCSS(%q) = %q, want %q", tt.abbr, got, tt.want)
			}
		})
	}
}
