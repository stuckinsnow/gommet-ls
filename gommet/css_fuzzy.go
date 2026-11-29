package gommet

import (
	"fmt"
	"strings"
)

type cssPropSpec struct {
	name     string
	aliases  []string // canonical Emmet short aliases
	keywords []string // valid keyword or function values (functions include "($1)")
}

// cssPropSpecs is the CSS property + keyword dictionary used by the fuzzy CSS resolver.
var cssPropSpecs = []cssPropSpec{
	// Layout & Display
	{name: "display", aliases: []string{"d"}, keywords: []string{"none", "block", "inline", "inline-block", "flex", "inline-flex", "grid", "inline-grid", "contents", "table", "table-cell", "table-row", "flow-root", "list-item"}},
	{name: "position", aliases: []string{"pos"}, keywords: []string{"static", "relative", "absolute", "fixed", "sticky"}},
	{name: "top", aliases: []string{"t"}, keywords: []string{"auto"}},
	{name: "right", aliases: []string{"r"}, keywords: []string{"auto"}},
	{name: "bottom", aliases: []string{"b"}, keywords: []string{"auto"}},
	{name: "left", aliases: []string{"l"}, keywords: []string{"auto"}},
	{name: "inset", aliases: []string{"ins"}, keywords: []string{"auto"}},
	{name: "z-index", aliases: []string{"z", "zi"}, keywords: []string{"auto"}},
	{name: "float", aliases: []string{"fl"}, keywords: []string{"none", "left", "right", "inline-start", "inline-end"}},
	{name: "clear", aliases: []string{"cl"}, keywords: []string{"none", "left", "right", "both"}},
	{name: "visibility", aliases: []string{"v", "vis"}, keywords: []string{"visible", "hidden", "collapse"}},
	{name: "overflow", aliases: []string{"ov"}, keywords: []string{"visible", "hidden", "scroll", "auto", "clip"}},
	{name: "overflow-x", aliases: []string{"ovx"}, keywords: []string{"visible", "hidden", "scroll", "auto", "clip"}},
	{name: "overflow-y", aliases: []string{"ovy"}, keywords: []string{"visible", "hidden", "scroll", "auto", "clip"}},
	{name: "box-sizing", aliases: []string{"bxz"}, keywords: []string{"border-box", "content-box"}},
	{name: "isolation", aliases: []string{"iso"}, keywords: []string{"auto", "isolate"}},
	{name: "object-fit", aliases: []string{"obf"}, keywords: []string{"fill", "contain", "cover", "none", "scale-down"}},
	{name: "object-position", aliases: []string{"obp"}, keywords: []string{"center", "top", "bottom", "left", "right"}},
	{name: "aspect-ratio", aliases: []string{"ar"}, keywords: []string{"auto"}},

	// Flexbox & Grid
	{name: "flex", aliases: []string{"fx"}, keywords: []string{"none", "auto"}},
	{name: "flex-direction", aliases: []string{"fd", "fxd"}, keywords: []string{"row", "row-reverse", "column", "column-reverse"}},
	{name: "flex-wrap", aliases: []string{"fxw"}, keywords: []string{"nowrap", "wrap", "wrap-reverse"}},
	{name: "flex-grow", aliases: []string{"fxg"}, keywords: nil},
	{name: "flex-shrink", aliases: []string{"fxs"}, keywords: nil},
	{name: "flex-basis", aliases: []string{"fxb"}, keywords: []string{"auto", "content", "fit-content", "max-content", "min-content"}},
	{name: "justify-content", aliases: []string{"jc"}, keywords: []string{"flex-start", "flex-end", "center", "space-between", "space-around", "space-evenly", "start", "end", "stretch"}},
	{name: "justify-items", aliases: []string{"ji"}, keywords: []string{"start", "end", "center", "stretch"}},
	{name: "justify-self", aliases: []string{"js"}, keywords: []string{"auto", "start", "end", "center", "stretch"}},
	{name: "align-items", aliases: []string{"ai"}, keywords: []string{"stretch", "flex-start", "flex-end", "center", "baseline", "start", "end"}},
	{name: "align-content", aliases: []string{"ac"}, keywords: []string{"flex-start", "flex-end", "center", "space-between", "space-around", "space-evenly", "stretch"}},
	{name: "align-self", aliases: []string{"as"}, keywords: []string{"auto", "flex-start", "flex-end", "center", "baseline", "stretch"}},
	{name: "place-items", aliases: []string{"pi"}, keywords: []string{"center", "start", "end", "stretch"}},
	{name: "place-content", aliases: []string{"pc"}, keywords: []string{"center", "start", "end", "space-between", "space-around", "space-evenly", "stretch"}},
	{name: "place-self", aliases: []string{"ps"}, keywords: []string{"auto", "center", "start", "end", "stretch"}},
	{name: "order", aliases: []string{"ord"}, keywords: nil},
	{name: "gap", aliases: []string{"g"}, keywords: []string{"normal"}},
	{name: "row-gap", aliases: []string{"rg"}, keywords: []string{"normal"}},
	{name: "column-gap", aliases: []string{"cg"}, keywords: []string{"normal"}},
	{name: "grid-template-columns", aliases: []string{"gtc"}, keywords: []string{"none", "subgrid", "repeat($1)", "minmax($1)"}},
	{name: "grid-template-rows", aliases: []string{"gtr"}, keywords: []string{"none", "subgrid", "repeat($1)", "minmax($1)"}},
	{name: "grid-auto-flow", aliases: []string{"gaf"}, keywords: []string{"row", "column", "dense", "row dense", "column dense"}},
	{name: "grid-column", aliases: []string{"gc"}, keywords: []string{"auto"}},
	{name: "grid-row", aliases: []string{"gr"}, keywords: []string{"auto"}},

	// Spacing
	{name: "margin", aliases: []string{"m"}, keywords: []string{"auto"}},
	{name: "margin-top", aliases: []string{"mt"}, keywords: []string{"auto"}},
	{name: "margin-right", aliases: []string{"mr"}, keywords: []string{"auto"}},
	{name: "margin-bottom", aliases: []string{"mb"}, keywords: []string{"auto"}},
	{name: "margin-left", aliases: []string{"ml"}, keywords: []string{"auto"}},
	{name: "margin-inline", aliases: []string{"mi"}, keywords: []string{"auto"}},
	{name: "margin-block", aliases: []string{"mbl"}, keywords: []string{"auto"}},
	{name: "padding", aliases: []string{"p"}, keywords: nil},
	{name: "padding-top", aliases: []string{"pt"}, keywords: nil},
	{name: "padding-right", aliases: []string{"pr"}, keywords: nil},
	{name: "padding-bottom", aliases: []string{"pb"}, keywords: nil},
	{name: "padding-left", aliases: []string{"pl"}, keywords: nil},
	{name: "padding-inline", aliases: []string{"pin"}, keywords: nil},
	{name: "padding-block", aliases: []string{"pbl"}, keywords: nil},

	// Sizing
	{name: "width", aliases: []string{"w"}, keywords: []string{"auto", "fit-content", "max-content", "min-content"}},
	{name: "height", aliases: []string{"h"}, keywords: []string{"auto", "fit-content", "max-content", "min-content"}},
	{name: "min-width", aliases: []string{"miw"}, keywords: []string{"auto", "fit-content", "max-content", "min-content"}},
	{name: "max-width", aliases: []string{"maw"}, keywords: []string{"none", "fit-content", "max-content", "min-content"}},
	{name: "min-height", aliases: []string{"mih"}, keywords: []string{"auto", "fit-content", "max-content", "min-content"}},
	{name: "max-height", aliases: []string{"mah"}, keywords: []string{"none", "fit-content", "max-content", "min-content"}},

	// Typography
	{name: "color", aliases: []string{"c"}, keywords: []string{"transparent", "currentColor", "inherit"}},
	{name: "font-size", aliases: []string{"fz"}, keywords: []string{"xx-small", "x-small", "small", "medium", "large", "x-large", "xx-large", "smaller", "larger"}},
	{name: "font-weight", aliases: []string{"fw"}, keywords: []string{"normal", "bold", "bolder", "lighter"}},
	{name: "font-style", aliases: []string{"fs"}, keywords: []string{"normal", "italic", "oblique"}},
	{name: "font-family", aliases: []string{"ff"}, keywords: []string{"sans-serif", "serif", "monospace", "system-ui", "cursive", "fantasy"}},
	{name: "line-height", aliases: []string{"lh"}, keywords: []string{"normal"}},
	{name: "letter-spacing", aliases: []string{"ls"}, keywords: []string{"normal"}},
	{name: "word-spacing", aliases: []string{"ws"}, keywords: []string{"normal"}},
	{name: "text-align", aliases: []string{"ta"}, keywords: []string{"left", "right", "center", "justify", "start", "end"}},
	{name: "text-decoration", aliases: []string{"td"}, keywords: []string{"none", "underline", "overline", "line-through"}},
	{name: "text-transform", aliases: []string{"tt"}, keywords: []string{"none", "uppercase", "lowercase", "capitalize"}},
	{name: "text-overflow", aliases: []string{"tov"}, keywords: []string{"clip", "ellipsis"}},
	{name: "text-indent", aliases: []string{"ti"}, keywords: nil},
	{name: "text-wrap", aliases: []string{"tw"}, keywords: []string{"wrap", "nowrap", "balance", "pretty"}},
	{name: "white-space", aliases: []string{"whs"}, keywords: []string{"normal", "nowrap", "pre", "pre-wrap", "pre-line", "break-spaces"}},
	{name: "word-break", aliases: []string{"wob"}, keywords: []string{"normal", "break-all", "keep-all", "break-word"}},
	{name: "overflow-wrap", aliases: []string{"ovw"}, keywords: []string{"normal", "break-word", "anywhere"}},
	{name: "vertical-align", aliases: []string{"va"}, keywords: []string{"baseline", "top", "middle", "bottom", "text-top", "text-bottom", "sub", "super"}},
	{name: "list-style", aliases: []string{"lis"}, keywords: []string{"none", "disc", "circle", "square", "decimal"}},
	{name: "list-style-type", aliases: []string{"list"}, keywords: []string{"none", "disc", "circle", "square", "decimal"}},

	// Background & Borders
	{name: "background", aliases: []string{"bg"}, keywords: []string{"none", "transparent", "url($1)", "linear-gradient($1)", "radial-gradient($1)"}},
	{name: "background-color", aliases: []string{"bgc"}, keywords: []string{"transparent", "currentColor"}},
	{name: "background-image", aliases: []string{"bgi"}, keywords: []string{"none", "url($1)", "linear-gradient($1)", "radial-gradient($1)"}},
	{name: "background-size", aliases: []string{"bgsz"}, keywords: []string{"auto", "cover", "contain"}},
	{name: "background-position", aliases: []string{"bgp"}, keywords: []string{"center", "top", "bottom", "left", "right"}},
	{name: "background-repeat", aliases: []string{"bgr"}, keywords: []string{"repeat", "no-repeat", "repeat-x", "repeat-y", "round", "space"}},
	{name: "border", aliases: []string{"bd"}, keywords: []string{"none", "solid", "dashed", "dotted", "double", "hidden", "transparent"}},
	{name: "border-top", aliases: []string{"bdt"}, keywords: []string{"none", "solid", "dashed", "dotted", "double"}},
	{name: "border-right", aliases: []string{"bdri"}, keywords: []string{"none", "solid", "dashed", "dotted", "double"}},
	{name: "border-bottom", aliases: []string{"bdb"}, keywords: []string{"none", "solid", "dashed", "dotted", "double"}},
	{name: "border-left", aliases: []string{"bdl"}, keywords: []string{"none", "solid", "dashed", "dotted", "double"}},
	{name: "border-color", aliases: []string{"bdc"}, keywords: []string{"transparent", "currentColor"}},
	{name: "border-width", aliases: []string{"bdw"}, keywords: []string{"thin", "medium", "thick"}},
	{name: "border-style", aliases: []string{"bds"}, keywords: []string{"none", "solid", "dashed", "dotted", "double", "hidden"}},
	{name: "border-radius", aliases: []string{"bdrs", "bdr", "brs"}, keywords: nil},
	{name: "border-collapse", aliases: []string{"bdcl"}, keywords: []string{"collapse", "separate"}},
	{name: "outline", aliases: []string{"ol"}, keywords: []string{"none", "solid", "dashed", "dotted"}},
	{name: "outline-offset", aliases: []string{"olo"}, keywords: nil},

	// Effects, Transforms & Transitions
	{name: "opacity", aliases: []string{"op", "o"}, keywords: nil},
	{name: "box-shadow", aliases: []string{"bxsh"}, keywords: []string{"none", "inset"}},
	{name: "text-shadow", aliases: []string{"tsh"}, keywords: []string{"none"}},
	{name: "transform", aliases: []string{"trf"}, keywords: []string{"none", "rotate($1)", "rotateX($1)", "rotateY($1)", "scale($1)", "scaleX($1)", "scaleY($1)", "translate($1)", "translateX($1)", "translateY($1)", "skew($1)", "skewX($1)", "skewY($1)", "matrix($1)"}},
	{name: "transform-origin", aliases: []string{"trfo"}, keywords: []string{"center", "top", "bottom", "left", "right"}},
	{name: "transition", aliases: []string{"trs"}, keywords: []string{"none", "all", "ease", "ease-in", "ease-out", "ease-in-out", "linear"}},
	{name: "transition-duration", aliases: []string{"trsdu"}, keywords: nil},
	{name: "transition-timing-function", aliases: []string{"trstf"}, keywords: []string{"ease", "ease-in", "ease-out", "ease-in-out", "linear", "cubic-bezier($1)"}},
	{name: "animation", aliases: []string{"anim"}, keywords: []string{"none", "infinite", "linear", "ease", "ease-in", "ease-out", "ease-in-out", "forwards", "backwards", "both"}},
	{name: "filter", aliases: []string{"fltr"}, keywords: []string{"none", "blur($1)", "brightness($1)", "contrast($1)", "grayscale($1)", "invert($1)", "opacity($1)", "saturate($1)", "sepia($1)", "drop-shadow($1)"}},
	{name: "backdrop-filter", aliases: []string{"bdfl"}, keywords: []string{"none", "blur($1)", "brightness($1)", "contrast($1)"}},
	{name: "mix-blend-mode", aliases: []string{"mbm"}, keywords: []string{"normal", "multiply", "screen", "overlay", "darken", "lighten", "difference", "exclusion"}},

	// Interactivity & Misc
	{name: "cursor", aliases: []string{"cur"}, keywords: []string{"auto", "default", "pointer", "wait", "text", "move", "not-allowed", "grab", "grabbing", "crosshair", "help", "none", "zoom-in", "zoom-out"}},
	{name: "pointer-events", aliases: []string{"pe"}, keywords: []string{"auto", "none", "all"}},
	{name: "user-select", aliases: []string{"us"}, keywords: []string{"auto", "none", "text", "all", "contain"}},
	{name: "resize", aliases: []string{"rsz"}, keywords: []string{"none", "both", "horizontal", "vertical"}},
	{name: "appearance", aliases: []string{"ap"}, keywords: []string{"none", "auto"}},
	{name: "scroll-behavior", aliases: []string{"scb"}, keywords: []string{"auto", "smooth"}},
	{name: "overscroll-behavior", aliases: []string{"osb"}, keywords: []string{"auto", "contain", "none"}},
	{name: "touch-action", aliases: []string{"tcha"}, keywords: []string{"auto", "none", "pan-x", "pan-y", "manipulation"}},
	{name: "will-change", aliases: []string{"wc"}, keywords: []string{"auto", "transform", "opacity", "contents", "scroll-position"}},
	{name: "content", aliases: []string{"cnt"}, keywords: []string{"none", "normal", `""`}},
	{name: "fill", aliases: []string{"fill"}, keywords: []string{"none", "currentColor", "transparent"}},
	{name: "stroke", aliases: []string{"strk"}, keywords: []string{"none", "currentColor", "transparent"}},
	{name: "stroke-width", aliases: []string{"strkw"}, keywords: nil},
}

// expandFuzzyCSS resolves a CSS abbreviation using fuzzy property and keyword
// matching. Returns "" when no valid CSS property matches (preventing false positives).
func expandFuzzyCSS(abbr string) string {
	if abbr == "" {
		return ""
	}

	// Path A: Explicit colon separator (e.g. d:f, ov:h, trf:r, pe:n, ai:c, jc:sb, bd:n)
	if colon := strings.IndexByte(abbr, ':'); colon > 0 {
		propPart := abbr[:colon]
		valPart := abbr[colon+1:]

		spec, score := matchCSSProperty(propPart, valPart != "")
		if spec == nil || score < 0.35 {
			return ""
		}
		if valPart == "" {
			return fmt.Sprintf("%s: $1;", spec.name)
		}
		val := formatFuzzyCSSValue(spec, valPart)
		if val == "" {
			return ""
		}
		return fmt.Sprintf("%s: %s;", spec.name, val)
	}

	// Path B: Property prefix followed by numeric or color value (e.g. brs5, bd1-s#f, m10-a, bgc#123, bxsh0-2-4#0.2)
	valIdx := findCSSValueStart(abbr)
	if valIdx > 0 && valIdx < len(abbr) {
		propPart := abbr[:valIdx]
		valPart := abbr[valIdx:]

		spec, score := matchCSSProperty(propPart, false)
		if spec == nil || score < 0.35 {
			return ""
		}
		val := formatFuzzyCSSValue(spec, valPart)
		if val == "" {
			return ""
		}
		return fmt.Sprintf("%s: %s;", spec.name, val)
	}

	// Path C: Pure alphabetic abbreviation without colon or digits (e.g. ovh, pa, pen, usn, bdr, xyzzy)
	// Consider both:
	//   1) Property-only match (e.g. bdr -> border-radius: $1;)
	//   2) Combined prop+keyword split (e.g. ovh -> overflow: hidden;, pa -> position: absolute;, pen -> pointer-events: none;)
	bestPropOnly, propOnlyScore := matchCSSProperty(abbr, false)

	var bestComboSpec *cssPropSpec
	var bestComboVal string
	bestComboScore := 0.0

	for split := 1; split < len(abbr); split++ {
		pPart := abbr[:split]
		vPart := abbr[split:]
		for i := range cssPropSpecs {
			spec := &cssPropSpecs[i]
			if len(spec.keywords) == 0 {
				continue
			}
			pScore := scoreCSSProperty(pPart, spec)
			if pScore < 0.45 {
				continue
			}
			kw, kScore := matchCSSKeyword(vPart, spec.keywords)
			if kw == "" || kScore < 0.45 {
				continue
			}
			// Combined score favors exact alias / strong property + strong keyword match
			combined := pScore*0.6 + kScore*0.4
			if combined > bestComboScore {
				bestComboScore = combined
				bestComboSpec = spec
				bestComboVal = kw
			}
		}
	}

	// Prefer exact alias or exact property name match over a split combo
	if bestPropOnly != nil && propOnlyScore >= 0.95 {
		return fmt.Sprintf("%s: $1;", bestPropOnly.name)
	}
	if bestComboSpec != nil && bestComboScore >= 0.55 && bestComboScore >= propOnlyScore {
		return fmt.Sprintf("%s: %s;", bestComboSpec.name, bestComboVal)
	}
	if bestPropOnly != nil && propOnlyScore >= 0.50 {
		return fmt.Sprintf("%s: $1;", bestPropOnly.name)
	}
	return ""
}

// findCSSValueStart returns the index where a numeric or '#color' value begins,
// or -1 if the abbreviation has no numeric/color value portion.
func findCSSValueStart(abbr string) int {
	for i := 0; i < len(abbr); i++ {
		ch := abbr[i]
		if isDigit(ch) || ch == '#' {
			return i
		}
	}
	return -1
}

// matchCSSProperty finds the best matching CSS property for query.
func matchCSSProperty(query string, preferWithKeywords bool) (*cssPropSpec, float64) {
	if query == "" {
		return nil, 0
	}
	q := strings.ToLower(query)

	var best *cssPropSpec
	bestScore := 0.0
	for i := range cssPropSpecs {
		spec := &cssPropSpecs[i]
		sc := scoreCSSProperty(q, spec)
		if preferWithKeywords && len(spec.keywords) > 0 && sc > 0 {
			sc += 0.02
		}
		if sc > bestScore {
			bestScore = sc
			best = spec
		}
	}
	return best, bestScore
}

func scoreCSSProperty(q string, spec *cssPropSpec) float64 {
	if q == "" {
		return 0
	}
	if q == spec.name {
		return 1.0
	}
	best := 0.0
	for _, alias := range spec.aliases {
		if q == alias {
			return 0.98
		}
		if sc := fuzzyScore(q, alias); sc > best {
			// Scale alias fuzzy matches slightly below exact
			best = sc * 0.92
		}
	}
	if sc := fuzzyScore(q, spec.name); sc > best {
		best = sc * 0.90
	}
	return best
}

// matchCSSKeyword fuzzy-matches query against a property's keyword list.
func matchCSSKeyword(query string, keywords []string) (string, float64) {
	if query == "" || len(keywords) == 0 {
		return "", 0
	}
	q := strings.ToLower(query)

	bestKW := ""
	bestScore := 0.0
	for _, kw := range keywords {
		target := strings.ToLower(kw)
		// Strip function placeholder like "($1)" when scoring
		if paren := strings.IndexByte(target, '('); paren != -1 {
			target = target[:paren]
		}
		sc := fuzzyScore(q, target)
		if sc > bestScore {
			bestScore = sc
			bestKW = kw
		}
	}
	return bestKW, bestScore
}

// fuzzyScore computes an Emmet-style subsequence match score in [0, 1].
// Returns 0 if the first character does not match or query is not a subsequence of target.
func fuzzyScore(query, target string) float64 {
	if len(query) == 0 || len(target) == 0 || len(query) > len(target) {
		return 0
	}
	if query[0] != target[0] {
		return 0
	}
	if query == target {
		return 1.0
	}

	// Greedy subsequence match preferring word boundaries (after '-')
	qi := 0
	boundaryMatches := 0
	consecutiveMatches := 0
	prevMatch := -2

	for ti := 0; ti < len(target) && qi < len(query); ti++ {
		if target[ti] != query[qi] {
			continue
		}
		// If this is not a boundary match, check if the same char appears at a later word boundary
		// while still leaving room for remaining query chars.
		isBoundary := ti == 0 || target[ti-1] == '-'
		if !isBoundary {
			if later := findBoundaryChar(target, ti+1, query[qi]); later != -1 && len(target)-later >= len(query)-qi {
				// Prefer boundary match if remaining chars still fit
				if isSubsequence(query[qi+1:], target[later+1:]) {
					ti = later
					isBoundary = true
				}
			}
		}

		if isBoundary {
			boundaryMatches++
		}
		if ti == prevMatch+1 {
			consecutiveMatches++
		}
		prevMatch = ti
		qi++
	}

	if qi < len(query) {
		return 0
	}

	// Score combines coverage ratio, word-boundary ratio, and consecutive match ratio
	coverage := float64(len(query)) / float64(len(target))
	boundaryRatio := float64(boundaryMatches) / float64(len(query))
	consecRatio := float64(consecutiveMatches) / float64(len(query))

	// Count total words in target (segments separated by '-')
	wordCount := 1 + strings.Count(target, "-")
	wordCoverage := float64(boundaryMatches) / float64(wordCount)
	if wordCoverage > 1 {
		wordCoverage = 1
	}

	score := 0.30*coverage + 0.35*boundaryRatio + 0.25*wordCoverage + 0.10*consecRatio
	if score > 0.95 {
		score = 0.95
	}
	return score
}

func findBoundaryChar(s string, from int, ch byte) int {
	for i := from; i < len(s); i++ {
		if s[i] == ch && i > 0 && s[i-1] == '-' {
			return i
		}
	}
	return -1
}

func isSubsequence(q, t string) bool {
	qi := 0
	for ti := 0; ti < len(t) && qi < len(q); ti++ {
		if t[ti] == q[qi] {
			qi++
		}
	}
	return qi == len(q)
}

// formatFuzzyCSSValue formats single or multi-token CSS values with support for:
// - Property keyword/function fuzzy matching (e.g. "f" -> "flex", "r" -> "rotate($1)", "a" -> "auto")
// - Numeric units (e.g. "10" -> "10px", "1.5" -> "1.5em", "50p" -> "50%")
// - Embedded hex/alpha colors (e.g. "1-s#f" -> "1px solid #fff", "0-2-4#0.2" -> "0 2px 4px rgba(0, 0, 0, 0.2)")
func formatFuzzyCSSValue(spec *cssPropSpec, raw string) string {
	if raw == "" {
		return ""
	}
	if raw[0] == '#' {
		return expandCSSColor(raw[1:])
	}

	// Single alphabetic value: try keyword fuzzy match first
	if !strings.ContainsAny(raw, "-#") && !isDigit(raw[0]) {
		if kw, sc := matchCSSKeyword(raw, spec.keywords); kw != "" && sc >= 0.40 {
			return kw
		}
		// If it's a valid CSS keyword-like literal for properties without strict keyword lists, allow exact global keywords
		switch strings.ToLower(raw) {
		case "inherit", "initial", "unset", "revert", "auto", "none":
			return strings.ToLower(raw)
		}
		return ""
	}

	// Tokenize on '-' and split embedded '#color' suffixes (e.g. "1-s#f" -> ["1", "s", "#f"])
	rawParts := strings.Split(raw, "-")
	var tokens []string
	for _, part := range rawParts {
		if part == "" {
			continue
		}
		if hash := strings.IndexByte(part, '#'); hash > 0 {
			tokens = append(tokens, part[:hash], part[hash:])
		} else {
			tokens = append(tokens, part)
		}
	}
	if len(tokens) == 0 {
		return ""
	}

	var formatted []string
	for _, tok := range tokens {
		if tok[0] == '#' {
			formatted = append(formatted, expandCSSColor(tok[1:]))
			continue
		}
		if isDigit(tok[0]) {
			formatted = append(formatted, formatSingleCSSValue(spec.name, tok))
			continue
		}
		// Alphabetic token inside multi-value shorthand (e.g. "s" in "bd1-s#f", "a" in "m10-a")
		if kw, sc := matchCSSKeyword(tok, spec.keywords); kw != "" && sc >= 0.40 {
			formatted = append(formatted, kw)
			continue
		}
		switch strings.ToLower(tok) {
		case "auto", "none", "solid", "dashed", "dotted", "transparent", "inherit", "initial":
			formatted = append(formatted, strings.ToLower(tok))
		default:
			formatted = append(formatted, tok)
		}
	}

	return strings.Join(formatted, " ")
}
