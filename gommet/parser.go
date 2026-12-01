package gommet

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

const (
	maxMultiplier = 500
	maxTotalNodes = 2000
	maxLoremWords = 1000
)

func (e *Expander) expand(abbr, syntax string) string {
	if syntax == "css" {
		return e.expandCSS(abbr)
	}
	return e.expandHTML(abbr, syntax == "jsx")
}

func ExpandForTest(e *Expander, abbr, syntax string) string {
	return e.expand(abbr, syntax)
}

func (e *Expander) expandHTML(abbr string, isJSX bool) string {
	// Check for full-document / exact snippet match first (e.g. "!", "html:5")
	if snippet, ok := e.snippets["html"][abbr]; ok {
		return snippet
	}

	coreAbbr, filters := extractHTMLFilters(abbr)
	nodes := parseHTML(coreAbbr)
	if len(nodes) == 0 {
		return ""
	}

	resolveImplicitTags(nodes, "")

	rendered := 0
	opts := renderOpts{isJSX: isJSX, rendered: &rendered}
	escapeOutput := false
	for _, f := range filters {
		switch f {
		case "bem":
			applyBEMFilter(nodes, nil)
		case "c":
			opts.withComments = true
		case "e":
			escapeOutput = true
		}
	}

	var result strings.Builder
	renderNodeList(&result, nodes, 0, true, opts, 1, 1)
	out := result.String()
	if escapeOutput {
		out = strings.ReplaceAll(out, "&", "&amp;")
		out = strings.ReplaceAll(out, "<", "&lt;")
		out = strings.ReplaceAll(out, ">", "&gt;")
	}
	return out
}

func extractHTMLFilters(abbr string) (string, []string) {
	depth := 0
	for i := 0; i < len(abbr); i++ {
		switch abbr[i] {
		case '(', '[', '{':
			depth++
		case ')', ']', '}':
			if depth > 0 {
				depth--
			}
		case '|':
			if depth == 0 {
				rawFilters := strings.Split(abbr[i+1:], "|")
				var filters []string
				for _, f := range rawFilters {
					f = strings.TrimSpace(f)
					if f != "" {
						filters = append(filters, f)
					}
				}
				return abbr[:i], filters
			}
		}
	}
	return abbr, nil
}

func applyBEMFilter(nodes []*htmlNode, blockStack []string) {
	for _, n := range nodes {
		if n.isTextOnly || n.loremWords > 0 {
			continue
		}
		if n.isGroup {
			applyBEMFilter(n.children, blockStack)
			continue
		}

		var newClasses []string
		seen := make(map[string]bool, len(n.classes)*2)
		addClass := func(c string) {
			if c != "" && !seen[c] {
				seen[c] = true
				newClasses = append(newClasses, c)
			}
		}

		ownBlock := ""
		currentBlock := ""
		if len(blockStack) > 0 {
			currentBlock = blockStack[len(blockStack)-1]
		}
		currentElem := ""

		for _, cls := range n.classes {
			if strings.HasPrefix(cls, "-") {
				level := 0
				for level < len(cls) && cls[level] == '-' {
					level++
				}
				rest := cls[level:]
				block := currentBlock
				if len(blockStack) > 0 {
					idx := len(blockStack) - level
					if idx < 0 {
						idx = 0
					}
					block = blockStack[idx]
				}
				if block == "" {
					addClass(cls)
					continue
				}
				if us := strings.IndexByte(rest, '_'); us != -1 {
					elemName := rest[:us]
					modName := rest[us+1:]
					base := block + "__" + elemName
					addClass(base)
					if modName != "" {
						addClass(base + "_" + modName)
					}
					currentElem = base
				} else {
					base := block + "__" + rest
					addClass(base)
					currentElem = base
				}
			} else if strings.HasPrefix(cls, "_") {
				modName := cls[1:]
				target := currentElem
				if target == "" {
					target = currentBlock
				}
				if target != "" && modName != "" {
					addClass(target + "_" + modName)
				} else {
					addClass(cls)
				}
			} else {
				if us := strings.IndexByte(cls, '_'); us != -1 && !strings.Contains(cls, "__") {
					blkName := cls[:us]
					modName := cls[us+1:]
					addClass(blkName)
					if modName != "" {
						addClass(blkName + "_" + modName)
					}
					ownBlock = blkName
					currentBlock = blkName
				} else {
					addClass(cls)
					ownBlock = cls
					currentBlock = cls
				}
			}
		}
		n.classes = newClasses

		childStack := blockStack
		if ownBlock != "" {
			childStack = append(append([]string(nil), blockStack...), ownBlock)
		}
		applyBEMFilter(n.children, childStack)
	}
}

func (e *Expander) expandCSS(abbr string) string {
	if abbr == "" {
		return ""
	}

	// Support chained CSS abbreviations with '+' outside brackets (e.g. df+jcc+aic)
	if parts := splitCSSChain(abbr); len(parts) > 1 {
		var out strings.Builder
		for i, part := range parts {
			expanded := e.expandSingleCSS(part)
			if expanded == "" {
				return ""
			}
			if i > 0 {
				out.WriteByte('\n')
			}
			out.WriteString(expanded)
		}
		return out.String()
	}

	return e.expandSingleCSS(abbr)
}

func splitCSSChain(abbr string) []string {
	var parts []string
	depth := 0
	start := 0
	for i := 0; i < len(abbr); i++ {
		switch abbr[i] {
		case '[':
			depth++
		case ']':
			if depth > 0 {
				depth--
			}
		case '+':
			if depth == 0 {
				if i > start {
					parts = append(parts, abbr[start:i])
				}
				start = i + 1
			}
		}
	}
	if start < len(abbr) {
		parts = append(parts, abbr[start:])
	}
	return parts
}

func (e *Expander) expandSingleCSS(abbr string) string {
	if abbr == "" {
		return ""
	}

	important := false
	if len(abbr) > 1 && abbr[len(abbr)-1] == '!' {
		important = true
		abbr = abbr[:len(abbr)-1]
	}

	var res string
	if snippet, ok := e.snippets["css"][abbr]; ok {
		res = snippet
	} else if shortcut, ok := classicCSSShortcuts[abbr]; ok {
		res = shortcut
	} else if tw := expandTailwindDynamic(abbr); tw != "" {
		res = tw
	} else {
		res = expandFuzzyCSS(abbr)
		if res == "" {
			return ""
		}
	}

	if important && strings.HasSuffix(res, ";") {
		res = strings.TrimSuffix(res, ";") + " !important;"
	}
	return res
}

func expandTailwindDynamic(abbr string) string {
	neg := false
	raw := abbr
	if strings.HasPrefix(raw, "-") {
		neg = true
		raw = raw[1:]
	}

	// Split prefix and value on last '-' outside brackets
	dash := -1
	bracketDepth := 0
	for i := 0; i < len(raw); i++ {
		switch raw[i] {
		case '[':
			bracketDepth++
		case ']':
			if bracketDepth > 0 {
				bracketDepth--
			}
		case '-':
			if bracketDepth == 0 {
				dash = i
			}
		}
	}
	if dash <= 0 || dash >= len(raw)-1 {
		return ""
	}

	prefix := raw[:dash]
	valToken := raw[dash+1:]

	// Arbitrary value: e.g. w-[320px], p-[10px], bg-[#111], text-[14px]
	var cssVal string
	isArbitrary := len(valToken) >= 3 && valToken[0] == '[' && valToken[len(valToken)-1] == ']'
	if isArbitrary {
		cssVal = strings.ReplaceAll(valToken[1:len(valToken)-1], "_", " ")
		if neg {
			cssVal = "-" + cssVal
		}
	} else {
		// Numeric Tailwind spacing scale (1 unit = 0.25rem)
		n, err := strconv.ParseFloat(valToken, 64)
		if err != nil || n < 0 {
			return ""
		}
		if prefix == "z" {
			if neg {
				cssVal = "-" + valToken
			} else {
				cssVal = valToken
			}
		} else if n == 0 {
			cssVal = "0"
		} else {
			rem := n * 0.25
			if neg {
				rem = -rem
			}
			cssVal = strconv.FormatFloat(rem, 'f', -1, 64) + "rem"
		}
	}

	switch prefix {
	case "m":
		return fmt.Sprintf("margin: %s;", cssVal)
	case "mx":
		return fmt.Sprintf("margin-left: %s; margin-right: %s;", cssVal, cssVal)
	case "my":
		return fmt.Sprintf("margin-top: %s; margin-bottom: %s;", cssVal, cssVal)
	case "mt":
		return fmt.Sprintf("margin-top: %s;", cssVal)
	case "mr":
		return fmt.Sprintf("margin-right: %s;", cssVal)
	case "mb":
		return fmt.Sprintf("margin-bottom: %s;", cssVal)
	case "ml":
		return fmt.Sprintf("margin-left: %s;", cssVal)
	case "p":
		return fmt.Sprintf("padding: %s;", cssVal)
	case "px":
		return fmt.Sprintf("padding-left: %s; padding-right: %s;", cssVal, cssVal)
	case "py":
		return fmt.Sprintf("padding-top: %s; padding-bottom: %s;", cssVal, cssVal)
	case "pt":
		return fmt.Sprintf("padding-top: %s;", cssVal)
	case "pr":
		return fmt.Sprintf("padding-right: %s;", cssVal)
	case "pb":
		return fmt.Sprintf("padding-bottom: %s;", cssVal)
	case "pl":
		return fmt.Sprintf("padding-left: %s;", cssVal)
	case "w":
		return fmt.Sprintf("width: %s;", cssVal)
	case "h":
		return fmt.Sprintf("height: %s;", cssVal)
	case "size":
		return fmt.Sprintf("width: %s; height: %s;", cssVal, cssVal)
	case "min-w":
		return fmt.Sprintf("min-width: %s;", cssVal)
	case "max-w":
		return fmt.Sprintf("max-width: %s;", cssVal)
	case "min-h":
		return fmt.Sprintf("min-height: %s;", cssVal)
	case "max-h":
		return fmt.Sprintf("max-height: %s;", cssVal)
	case "gap":
		return fmt.Sprintf("gap: %s;", cssVal)
	case "gap-x":
		return fmt.Sprintf("column-gap: %s;", cssVal)
	case "gap-y":
		return fmt.Sprintf("row-gap: %s;", cssVal)
	case "top":
		return fmt.Sprintf("top: %s;", cssVal)
	case "right":
		return fmt.Sprintf("right: %s;", cssVal)
	case "bottom":
		return fmt.Sprintf("bottom: %s;", cssVal)
	case "left":
		return fmt.Sprintf("left: %s;", cssVal)
	case "inset":
		return fmt.Sprintf("inset: %s;", cssVal)
	case "inset-x":
		return fmt.Sprintf("left: %s; right: %s;", cssVal, cssVal)
	case "inset-y":
		return fmt.Sprintf("top: %s; bottom: %s;", cssVal, cssVal)
	case "z":
		return fmt.Sprintf("z-index: %s;", cssVal)
	case "rounded":
		if isArbitrary {
			return fmt.Sprintf("border-radius: %s;", cssVal)
		}
	case "bg":
		if isArbitrary {
			return fmt.Sprintf("background-color: %s;", cssVal)
		}
	case "text":
		if isArbitrary {
			if strings.HasPrefix(cssVal, "#") || strings.HasPrefix(cssVal, "rgb") || strings.HasPrefix(cssVal, "hsl") || strings.HasPrefix(cssVal, "var(") {
				return fmt.Sprintf("color: %s;", cssVal)
			}
			return fmt.Sprintf("font-size: %s;", cssVal)
		}
	}
	return ""
}

func parseCSSAbbreviation(abbr string) (string, string) {
	// Find where the property ends and value begins
	i := 0
	for i < len(abbr) && !isDigit(abbr[i]) && abbr[i] != '-' && abbr[i] != ':' && abbr[i] != '#' {
		i++
	}

	if i == 0 {
		return "", ""
	}

	propAbbr := abbr[:i]
	value := ""

	if i < len(abbr) {
		if abbr[i] == ':' {
			value = abbr[i+1:]
		} else {
			value = abbr[i:]
		}
	}

	prop := expandCSSProperty(propAbbr)
	return prop, value
}

func formatCSSValue(prop, raw string) string {
	if raw == "" {
		return ""
	}
	if raw[0] == '#' {
		return expandCSSColor(raw[1:])
	}

	// Split multi-value tokens separated by '-' (e.g. 10-20, 10-20-30-40)
	tokens := strings.Split(raw, "-")
	var formatted []string
	for _, tok := range tokens {
		if tok == "" {
			continue
		}
		formatted = append(formatted, formatSingleCSSValue(prop, tok))
	}
	if len(formatted) == 0 {
		return raw
	}
	return strings.Join(formatted, " ")
}

func formatSingleCSSValue(prop, tok string) string {
	// Parse leading number (with optional decimal point)
	i := 0
	hasDot := false
	for i < len(tok) {
		ch := tok[i]
		if isDigit(ch) {
			i++
		} else if ch == '.' && !hasDot {
			hasDot = true
			i++
		} else {
			break
		}
	}
	if i == 0 {
		return tok
	}

	numStr := tok[:i]
	unit := tok[i:]

	if unit == "" {
		if numStr == "0" || unitlessCSSProps[prop] {
			return numStr
		}
		if hasDot {
			return numStr + "em"
		}
		return numStr + "px"
	}

	switch unit {
	case "p":
		return numStr + "%"
	case "e":
		return numStr + "em"
	case "r":
		return numStr + "rem"
	case "x":
		return numStr + "ex"
	default:
		return numStr + unit
	}
}

func expandCSSColor(spec string) string {
	if spec == "" {
		return "#000"
	}

	hexPart := spec
	alphaPart := ""
	if dot := strings.IndexByte(spec, '.'); dot != -1 {
		hexPart = spec[:dot]
		alphaPart = spec[dot+1:]
	}

	// Expand shorthand hex
	var fullHex string
	switch len(hexPart) {
	case 1:
		c := hexPart
		fullHex = c + c + c
	case 2:
		fullHex = hexPart + hexPart + hexPart
	case 3, 6:
		fullHex = hexPart
	default:
		return "#" + spec
	}

	if alphaPart == "" {
		return "#" + fullHex
	}

	// Convert to rgba(r, g, b, a)
	hex6 := fullHex
	if len(hex6) == 3 {
		hex6 = string([]byte{hex6[0], hex6[0], hex6[1], hex6[1], hex6[2], hex6[2]})
	}
	r, err1 := strconv.ParseUint(hex6[0:2], 16, 8)
	g, err2 := strconv.ParseUint(hex6[2:4], 16, 8)
	b, err3 := strconv.ParseUint(hex6[4:6], 16, 8)
	if err1 != nil || err2 != nil || err3 != nil {
		return "#" + spec
	}
	return fmt.Sprintf("rgba(%d, %d, %d, 0.%s)", r, g, b, alphaPart)
}

var unitlessCSSProps = map[string]bool{
	"z-index":     true,
	"font-weight": true,
	"line-height": true,
	"opacity":     true,
	"flex":        true,
	"flex-grow":   true,
	"flex-shrink": true,
	"order":       true,
	"zoom":        true,
}

func isDigit(ch byte) bool {
	return ch >= '0' && ch <= '9'
}

// ============================================================================
// HTML AST, Parser & Renderer
// ============================================================================

type htmlAttr struct {
	name   string
	value  string
	isBool bool
}

type htmlNode struct {
	tag          string
	implicit     bool
	isGroup      bool
	isTextOnly   bool
	selfClose    bool
	loremWords   int
	id           string
	classes      []string
	defaultAttrs []htmlAttr
	attrs        []htmlAttr
	text         string
	children     []*htmlNode
	multiplier   int
}

var voidHTMLTags = map[string]bool{
	"area":   true,
	"base":   true,
	"br":     true,
	"col":    true,
	"embed":  true,
	"hr":     true,
	"img":    true,
	"input":  true,
	"link":   true,
	"meta":   true,
	"param":  true,
	"source": true,
	"track":  true,
	"wbr":    true,
}

var boolHTMLAttrs = map[string]bool{
	"allowfullscreen": true,
	"async":           true,
	"autofocus":       true,
	"autoplay":        true,
	"checked":         true,
	"controls":        true,
	"default":         true,
	"defer":           true,
	"disabled":        true,
	"download":        true,
	"hidden":          true,
	"inert":           true,
	"ismap":           true,
	"loop":            true,
	"multiple":        true,
	"muted":           true,
	"novalidate":      true,
	"open":            true,
	"playsinline":     true,
	"readonly":        true,
	"required":        true,
	"reversed":        true,
	"selected":        true,
}

var inlineParentTags = map[string]bool{
	"a": true, "abbr": true, "b": true, "button": true, "cite": true,
	"code": true, "em": true, "i": true, "label": true, "mark": true,
	"p": true, "s": true, "small": true, "span": true, "strong": true,
	"sub": true, "sup": true, "u": true,
}

func resolveImplicitTags(nodes []*htmlNode, parentTag string) {
	for _, n := range nodes {
		if n.isTextOnly || n.loremWords > 0 {
			continue
		}
		if n.isGroup {
			resolveImplicitTags(n.children, parentTag)
			continue
		}
		if n.implicit {
			n.tag = implicitTagForParent(parentTag)
			n.implicit = false
			applyElementSnippet(n)
		}
		resolveImplicitTags(n.children, n.tag)
	}
}

func implicitTagForParent(parentTag string) string {
	switch parentTag {
	case "ul", "ol":
		return "li"
	case "table", "tbody", "thead", "tfoot":
		return "tr"
	case "tr":
		return "td"
	case "select", "optgroup":
		return "option"
	case "dl":
		return "dt"
	case "colgroup":
		return "col"
	case "map":
		return "area"
	case "picture":
		return "source"
	case "frameset":
		return "frame"
	default:
		if inlineParentTags[parentTag] {
			return "span"
		}
		return "div"
	}
}

type renderOpts struct {
	isJSX        bool
	withComments bool
	rendered     *int
}

func (o renderOpts) atLimit() bool {
	return o.rendered != nil && *o.rendered >= maxTotalNodes
}

func renderNodeList(b *strings.Builder, nodes []*htmlNode, indent int, isLastBranch bool, opts renderOpts, index, total int) {
	for i, node := range nodes {
		if opts.atLimit() {
			break
		}
		if i > 0 {
			b.WriteByte('\n')
		}
		isLast := isLastBranch && i == len(nodes)-1
		node.renderTo(b, indent, isLast, opts, index, total)
	}
}

func (n *htmlNode) renderTo(b *strings.Builder, indent int, isLast bool, opts renderOpts, parentIdx, parentTotal int) {
	if opts.atLimit() {
		return
	}
	mult := n.multiplier
	if mult < 1 {
		mult = 1
	}

	if n.isGroup {
		for j := 0; j < mult; j++ {
			if opts.atLimit() {
				break
			}
			if j > 0 {
				b.WriteByte('\n')
			}
			idx, tot := parentIdx, parentTotal
			if mult > 1 {
				idx, tot = j+1, mult
			}
			renderNodeList(b, n.children, indent, isLast && j == mult-1, opts, idx, tot)
		}
		return
	}

	if mult > 1 {
		for j := 0; j < mult; j++ {
			if opts.atLimit() {
				break
			}
			if j > 0 {
				b.WriteByte('\n')
			}
			n.renderSingleTo(b, indent, j+1, mult, isLast && j == mult-1, opts)
		}
		return
	}

	n.renderSingleTo(b, indent, parentIdx, parentTotal, isLast, opts)
}

func (n *htmlNode) renderSingleTo(b *strings.Builder, indent, index, total int, isLast bool, opts renderOpts) {
	if opts.rendered != nil {
		if *opts.rendered >= maxTotalNodes {
			return
		}
		*opts.rendered++
	}
	isJSX := opts.isJSX
	tabs := strings.Repeat("\t", indent)

	if n.loremWords > 0 {
		b.WriteString(tabs)
		b.WriteString(generateLorem(n.loremWords, index))
		return
	}

	if n.isTextOnly {
		b.WriteString(tabs)
		b.WriteString(expandNumbering(n.text, index, total))
		return
	}

	tag := expandNumbering(n.tag, index, total)
	b.WriteString(tabs)
	b.WriteByte('<')
	b.WriteString(tag)

	// Build override lookup for custom attributes
	overrides := make(map[string]htmlAttr, len(n.attrs))
	var extraAttrs []htmlAttr
	defaultNames := make(map[string]bool, len(n.defaultAttrs))
	for _, a := range n.defaultAttrs {
		defaultNames[a.name] = true
	}
	for _, a := range n.attrs {
		if defaultNames[a.name] {
			overrides[a.name] = a
		} else {
			extraAttrs = append(extraAttrs, a)
		}
	}

	// 1. Default snippet attributes (with any user overrides applied in-place)
	for _, a := range n.defaultAttrs {
		if ov, ok := overrides[a.name]; ok {
			writeAttr(b, ov, index, total, isJSX)
		} else {
			writeAttr(b, a, index, total, isJSX)
		}
	}

	// 2. id
	if n.id != "" {
		b.WriteString(` id="`)
		b.WriteString(expandNumbering(n.id, index, total))
		b.WriteByte('"')
	}

	// 3. classes
	if len(n.classes) > 0 {
		if isJSX {
			b.WriteString(` className="`)
		} else {
			b.WriteString(` class="`)
		}
		for i, cls := range n.classes {
			if i > 0 {
				b.WriteByte(' ')
			}
			b.WriteString(expandNumbering(cls, index, total))
		}
		b.WriteByte('"')
	}

	// 4. Extra custom attributes
	for _, a := range extraAttrs {
		writeAttr(b, a, index, total, isJSX)
	}

	if n.selfClose {
		b.WriteString(" />")
		return
	}

	if voidHTMLTags[tag] {
		if isJSX {
			b.WriteString(" />")
		} else {
			b.WriteByte('>')
		}
		return
	}

	b.WriteByte('>')

	if n.text != "" {
		b.WriteString(expandNumbering(n.text, index, total))
		if len(n.children) > 0 {
			b.WriteByte('\n')
			renderNodeList(b, n.children, indent+1, isLast, opts, index, total)
			b.WriteByte('\n')
			b.WriteString(tabs)
		}
	} else if len(n.children) == 1 && n.children[0].loremWords > 0 && n.children[0].multiplier <= 1 {
		b.WriteString(generateLorem(n.children[0].loremWords, index))
	} else if len(n.children) > 0 {
		b.WriteByte('\n')
		renderNodeList(b, n.children, indent+1, isLast, opts, index, total)
		b.WriteByte('\n')
		b.WriteString(tabs)
	} else if isLast {
		b.WriteString("$0")
	}

	b.WriteString("</")
	b.WriteString(tag)
	b.WriteByte('>')

	if opts.withComments && (n.id != "" || len(n.classes) > 0) {
		b.WriteByte('\n')
		b.WriteString(tabs)
		b.WriteString("<!-- /")
		if n.id != "" {
			b.WriteByte('#')
			b.WriteString(expandNumbering(n.id, index, total))
		}
		for _, cls := range n.classes {
			b.WriteByte('.')
			b.WriteString(expandNumbering(cls, index, total))
		}
		b.WriteString(" -->")
	}
}

func writeAttr(b *strings.Builder, a htmlAttr, index, total int, isJSX bool) {
	b.WriteByte(' ')
	name := a.name
	if isJSX && name == "for" {
		name = "htmlFor"
	}
	b.WriteString(name)
	if a.isBool {
		return
	}
	val := expandNumbering(a.value, index, total)
	if isJSX && len(val) >= 2 && val[0] == '{' && val[len(val)-1] == '}' {
		b.WriteByte('=')
		b.WriteString(val)
		return
	}
	b.WriteString(`="`)
	b.WriteString(val)
	b.WriteByte('"')
}

// expandNumbering expands Emmet numbering expressions: $, $$$, $@3, $@-, $@-3.
func expandNumbering(s string, index, total int) string {
	if strings.IndexByte(s, '$') == -1 {
		return s
	}

	var b strings.Builder
	b.Grow(len(s) + 4)

	i := 0
	for i < len(s) {
		if s[i] != '$' {
			b.WriteByte(s[i])
			i++
			continue
		}

		// Preserve LSP tabstops like $0, $1, $2 (only when '$' is immediately followed by a digit)
		if i+1 < len(s) && isDigit(s[i+1]) {
			b.WriteByte(s[i])
			i++
			continue
		}

		// Count consecutive '$'
		padWidth := 0
		for i < len(s) && s[i] == '$' {
			padWidth++
			i++
		}

		reverse := false
		base := 1
		if i < len(s) && s[i] == '@' {
			i++
			if i < len(s) && s[i] == '-' {
				reverse = true
				i++
			}
			numStart := i
			for i < len(s) && isDigit(s[i]) {
				i++
			}
			if i > numStart {
				if parsed, err := strconv.Atoi(s[numStart:i]); err == nil {
					base = parsed
				}
			}
		}

		var val int
		if reverse {
			val = base + (total - index)
		} else {
			val = base + (index - 1)
		}

		numStr := strconv.Itoa(val)
		for len(numStr) < padWidth {
			b.WriteByte('0')
			padWidth--
		}
		b.WriteString(numStr)
	}
	return b.String()
}

// ============================================================================
// Recursive-Descent HTML Abbreviation Parser
// ============================================================================

type htmlParser struct {
	src string
	pos int
}

func parseHTML(abbr string) []*htmlNode {
	if abbr == "" {
		return nil
	}
	p := &htmlParser{src: abbr}
	root := &htmlNode{isGroup: true, multiplier: 1}
	p.parseSequence(root, false)
	return root.children
}

func (p *htmlParser) parseSequence(root *htmlNode, stopAtParen bool) {
	stack := []*htmlNode{root}
	var current *htmlNode

	for p.pos < len(p.src) {
		ch := p.src[p.pos]
		if stopAtParen && ch == ')' {
			return
		}

		// Handle operators between nodes
		if ch == '>' {
			p.pos++
			if current != nil {
				stack = append(stack, current)
			}
			continue
		}
		if ch == '+' {
			p.pos++
			// Trailing '+' (e.g. ul+, ol+, table+, dl+, select+)
			if p.pos >= len(p.src) || (stopAtParen && p.src[p.pos] == ')') || p.src[p.pos] == '^' {
				if current != nil {
					applyPlusShortcut(current)
				}
			}
			continue
		}
		if ch == '^' {
			for p.pos < len(p.src) && p.src[p.pos] == '^' {
				p.pos++
				if len(stack) > 1 {
					stack = stack[:len(stack)-1]
				}
			}
			continue
		}

		var node *htmlNode
		if ch == '(' {
			node = p.parseGroup()
		} else {
			node = p.parseElement()
		}
		if node == nil {
			// Avoid infinite loop on unexpected char
			p.pos++
			continue
		}

		parent := stack[len(stack)-1]
		parent.children = append(parent.children, node)
		current = node
	}
}

func (p *htmlParser) parseGroup() *htmlNode {
	// Consume '('
	p.pos++
	group := &htmlNode{
		isGroup:    true,
		multiplier: 1,
	}
	p.parseSequence(group, true)
	if p.pos < len(p.src) && p.src[p.pos] == ')' {
		p.pos++
	}
	group.multiplier = p.parseMultiplier()
	return group
}

func (p *htmlParser) parseElement() *htmlNode {
	startPos := p.pos

	// Pure text node: {some text}
	if p.src[p.pos] == '{' {
		text := p.parseTextBlock()
		mult := p.parseMultiplier()
		return &htmlNode{
			isTextOnly: true,
			text:       text,
			multiplier: mult,
		}
	}

	node := &htmlNode{
		multiplier: 1,
	}

	// Parse tag name
	tagStart := p.pos
	for p.pos < len(p.src) && isTagNameChar(p.src[p.pos]) {
		p.pos++
	}
	if p.pos > tagStart {
		node.tag = p.src[tagStart:p.pos]
	} else {
		node.implicit = true
	}

	// Parse modifiers: #id, .class, [attrs], {text}
	for p.pos < len(p.src) {
		ch := p.src[p.pos]
		switch ch {
		case '#':
			p.pos++
			idStart := p.pos
			for p.pos < len(p.src) && isIDChar(p.src[p.pos]) {
				p.pos++
			}
			node.id = p.src[idStart:p.pos]
		case '.':
			p.pos++
			clsStart := p.pos
			for p.pos < len(p.src) {
				if p.src[p.pos] == '[' {
					depth := 1
					p.pos++
					for p.pos < len(p.src) && depth > 0 {
						if p.src[p.pos] == '[' {
							depth++
						} else if p.src[p.pos] == ']' {
							depth--
						}
						p.pos++
					}
				} else if p.src[p.pos] == '/' {
					// Treat '/' as part of Tailwind class (e.g. w-1/2, bg-black/50)
					// only if followed by a class char or '['; otherwise it's a self-closing '/' suffix.
					if p.pos+1 < len(p.src) && (p.src[p.pos+1] == '[' || (isClassChar(p.src[p.pos+1]) && p.src[p.pos+1] != '/')) {
						p.pos++
					} else {
						break
					}
				} else if isClassChar(p.src[p.pos]) {
					p.pos++
				} else {
					break
				}
			}
			if p.pos > clsStart {
				node.classes = append(node.classes, p.src[clsStart:p.pos])
			}
		case '[':
			attrs := p.parseAttrsBlock()
			node.attrs = append(node.attrs, attrs...)
		case '{':
			node.text = p.parseTextBlock()
		default:
			goto doneModifiers
		}
	}

doneModifiers:
	if p.pos < len(p.src) && p.src[p.pos] == '/' {
		node.selfClose = true
		p.pos++
	}
	node.multiplier = p.parseMultiplier()
	if p.pos < len(p.src) && p.src[p.pos] == '/' {
		node.selfClose = true
		p.pos++
	}

	if p.pos == startPos {
		return nil
	}

	// Check for lorem generator (e.g. lorem, lorem10)
	if words := parseLoremTag(node.tag); words > 0 && node.id == "" && len(node.classes) == 0 && len(node.attrs) == 0 {
		node.loremWords = words
		return node
	}

	// Apply element snippet/alias defaults
	if !node.implicit {
		applyElementSnippet(node)
	}

	return node
}

func (p *htmlParser) parseTextBlock() string {
	p.pos++ // consume '{'
	start := p.pos
	depth := 1
	for p.pos < len(p.src) && depth > 0 {
		if p.src[p.pos] == '{' {
			depth++
		} else if p.src[p.pos] == '}' {
			depth--
			if depth == 0 {
				text := p.src[start:p.pos]
				p.pos++ // consume '}'
				return text
			}
		}
		p.pos++
	}
	return p.src[start:p.pos]
}

func (p *htmlParser) parseAttrsBlock() []htmlAttr {
	p.pos++ // consume '['
	var attrs []htmlAttr

	for p.pos < len(p.src) {
		// Skip whitespace
		for p.pos < len(p.src) && (p.src[p.pos] == ' ' || p.src[p.pos] == '\t') {
			p.pos++
		}
		if p.pos >= len(p.src) {
			break
		}
		if p.src[p.pos] == ']' {
			p.pos++
			break
		}

		// Parse attribute name
		nameStart := p.pos
		for p.pos < len(p.src) && p.src[p.pos] != '=' && p.src[p.pos] != ' ' && p.src[p.pos] != '\t' && p.src[p.pos] != ']' {
			p.pos++
		}
		name := p.src[nameStart:p.pos]
		if name == "" {
			p.pos++
			continue
		}

		if p.pos < len(p.src) && p.src[p.pos] == '=' {
			p.pos++ // consume '='
			var val string
			if p.pos < len(p.src) && (p.src[p.pos] == '"' || p.src[p.pos] == '\'') {
				quote := p.src[p.pos]
				p.pos++
				valStart := p.pos
				for p.pos < len(p.src) && p.src[p.pos] != quote {
					p.pos++
				}
				val = p.src[valStart:p.pos]
				if p.pos < len(p.src) && p.src[p.pos] == quote {
					p.pos++
				}
			} else if p.pos < len(p.src) && p.src[p.pos] == '{' {
				valStart := p.pos
				depth := 1
				p.pos++
				for p.pos < len(p.src) && depth > 0 {
					if p.src[p.pos] == '{' {
						depth++
					} else if p.src[p.pos] == '}' {
						depth--
					}
					p.pos++
				}
				val = p.src[valStart:p.pos]
			} else {
				valStart := p.pos
				for p.pos < len(p.src) && p.src[p.pos] != ' ' && p.src[p.pos] != '\t' && p.src[p.pos] != ']' {
					p.pos++
				}
				val = p.src[valStart:p.pos]
			}
			attrs = append(attrs, htmlAttr{name: name, value: val})
		} else {
			isBool := boolHTMLAttrs[name]
			if strings.HasSuffix(name, ".") {
				name = name[:len(name)-1]
				isBool = true
			}
			attrs = append(attrs, htmlAttr{
				name:   name,
				value:  "",
				isBool: isBool,
			})
		}
	}

	return attrs
}

func (p *htmlParser) parseMultiplier() int {
	if p.pos >= len(p.src) || p.src[p.pos] != '*' {
		return 1
	}
	numStart := p.pos + 1
	numEnd := numStart
	for numEnd < len(p.src) && isDigit(p.src[numEnd]) {
		numEnd++
	}
	if numEnd == numStart {
		return 1
	}
	p.pos = numEnd
	n, err := strconv.Atoi(p.src[numStart:numEnd])
	if err != nil {
		if errors.Is(err, strconv.ErrRange) {
			return maxMultiplier
		}
		return 1
	}
	if n < 1 {
		return 1
	}
	if n > maxMultiplier {
		return maxMultiplier
	}
	return n
}

func isTagNameChar(ch byte) bool {
	return (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') ||
		(ch >= '0' && ch <= '9') || ch == ':' || ch == '-' || ch == '_' ||
		ch == '$' || ch == '@'
}

func isIDChar(ch byte) bool {
	return (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') ||
		(ch >= '0' && ch <= '9') || ch == '-' || ch == '_' || ch == '$' || ch == '@'
}

func isClassChar(ch byte) bool {
	return isIDChar(ch) || ch == ':' || ch == '/' || ch == '!'
}

// ============================================================================
// Element Snippets, Aliases & Lorem Generator
// ============================================================================

type elementSnippetDef struct {
	tag   string
	attrs []htmlAttr
}

var elementSnippets = map[string]elementSnippetDef{
	// Tag aliases
	"bq":    {tag: "blockquote"},
	"hdr":   {tag: "header"},
	"ftr":   {tag: "footer"},
	"sect":  {tag: "section"},
	"art":   {tag: "article"},
	"fig":   {tag: "figure"},
	"figc":  {tag: "figcaption"},
	"pic":   {tag: "picture"},
	"btn":   {tag: "button"},
	"mn":    {tag: "main"},
	"nv":    {tag: "nav"},
	"str":   {tag: "strong"},
	"optg":  {tag: "optgroup"},
	"fset":  {tag: "fieldset"},
	"leg":   {tag: "legend"},
	"cap":   {tag: "caption"},
	"colg":  {tag: "colgroup"},
	"det":   {tag: "details"},
	"sum":   {tag: "summary"},
	"dlg":   {tag: "dialog"},
	"templ": {tag: "template"},
	"src":   {tag: "source"},
	"adr":   {tag: "address"},
	"datal": {tag: "datalist"},
	"prog":  {tag: "progress"},
	"out":   {tag: "output"},

	// Meta & Link
	"base":         {tag: "base", attrs: []htmlAttr{{name: "href", value: "$1"}}},
	"meta":         {tag: "meta", attrs: []htmlAttr{{name: "name", value: "$1"}, {name: "content", value: "$2"}}},
	"meta:vp":      {tag: "meta", attrs: []htmlAttr{{name: "name", value: "viewport"}, {name: "content", value: "width=device-width, initial-scale=1.0"}}},
	"meta:utf":     {tag: "meta", attrs: []htmlAttr{{name: "http-equiv", value: "Content-Type"}, {name: "content", value: "text/html;charset=UTF-8"}}},
	"meta:desc":    {tag: "meta", attrs: []htmlAttr{{name: "name", value: "description"}, {name: "content", value: "$1"}}},
	"meta:kw":      {tag: "meta", attrs: []htmlAttr{{name: "name", value: "keywords"}, {name: "content", value: "$1"}}},
	"link":         {tag: "link", attrs: []htmlAttr{{name: "rel", value: "stylesheet"}, {name: "href", value: "$1"}}},
	"link:css":     {tag: "link", attrs: []htmlAttr{{name: "rel", value: "stylesheet"}, {name: "href", value: "style.css"}}},
	"link:print":   {tag: "link", attrs: []htmlAttr{{name: "rel", value: "stylesheet"}, {name: "href", value: "print.css"}, {name: "media", value: "print"}}},
	"link:favicon": {tag: "link", attrs: []htmlAttr{{name: "rel", value: "shortcut icon"}, {name: "href", value: "favicon.ico"}, {name: "type", value: "image/x-icon"}}},
	"link:touch":   {tag: "link", attrs: []htmlAttr{{name: "rel", value: "apple-touch-icon"}, {name: "href", value: "favicon.png"}}},
	"link:rss":     {tag: "link", attrs: []htmlAttr{{name: "rel", value: "alternate"}, {name: "type", value: "application/rss+xml"}, {name: "title", value: "RSS"}, {name: "href", value: "rss.xml"}}},
	"link:atom":    {tag: "link", attrs: []htmlAttr{{name: "rel", value: "alternate"}, {name: "type", value: "application/atom+xml"}, {name: "title", value: "Atom"}, {name: "href", value: "atom.xml"}}},
	"script:src":   {tag: "script", attrs: []htmlAttr{{name: "src", value: "$1"}}},

	// Links, Media & Text
	"a":          {tag: "a", attrs: []htmlAttr{{name: "href", value: "$1"}}},
	"a:link":     {tag: "a", attrs: []htmlAttr{{name: "href", value: "http://$1"}}},
	"a:blank":    {tag: "a", attrs: []htmlAttr{{name: "href", value: "http://$1"}, {name: "target", value: "_blank"}, {name: "rel", value: "noopener noreferrer"}}},
	"a:mail":     {tag: "a", attrs: []htmlAttr{{name: "href", value: "mailto:$1"}}},
	"a:tel":      {tag: "a", attrs: []htmlAttr{{name: "href", value: "tel:+$1"}}},
	"img":        {tag: "img", attrs: []htmlAttr{{name: "src", value: "$1"}, {name: "alt", value: "$2"}}},
	"img:s":      {tag: "img", attrs: []htmlAttr{{name: "srcset", value: "$1"}, {name: "src", value: "$2"}, {name: "alt", value: "$3"}}},
	"img:srcset": {tag: "img", attrs: []htmlAttr{{name: "srcset", value: "$1"}, {name: "src", value: "$2"}, {name: "alt", value: "$3"}}},
	"img:z":      {tag: "img", attrs: []htmlAttr{{name: "sizes", value: "$1"}, {name: "srcset", value: "$2"}, {name: "src", value: "$3"}, {name: "alt", value: "$4"}}},
	"img:sizes":  {tag: "img", attrs: []htmlAttr{{name: "sizes", value: "$1"}, {name: "srcset", value: "$2"}, {name: "src", value: "$3"}, {name: "alt", value: "$4"}}},
	"audio":      {tag: "audio", attrs: []htmlAttr{{name: "src", value: "$1"}}},
	"aud":        {tag: "audio", attrs: []htmlAttr{{name: "src", value: "$1"}}},
	"video":      {tag: "video", attrs: []htmlAttr{{name: "src", value: "$1"}}},
	"vid":        {tag: "video", attrs: []htmlAttr{{name: "src", value: "$1"}}},
	"iframe":     {tag: "iframe", attrs: []htmlAttr{{name: "src", value: "$1"}, {name: "frameborder", value: "0"}}},
	"ifr":        {tag: "iframe", attrs: []htmlAttr{{name: "src", value: "$1"}, {name: "frameborder", value: "0"}}},
	"embed":      {tag: "embed", attrs: []htmlAttr{{name: "src", value: "$1"}, {name: "type", value: "$2"}}},
	"emb":        {tag: "embed", attrs: []htmlAttr{{name: "src", value: "$1"}, {name: "type", value: "$2"}}},
	"object":     {tag: "object", attrs: []htmlAttr{{name: "data", value: "$1"}, {name: "type", value: "$2"}}},
	"obj":        {tag: "object", attrs: []htmlAttr{{name: "data", value: "$1"}, {name: "type", value: "$2"}}},
	"map":        {tag: "map", attrs: []htmlAttr{{name: "name", value: "$1"}}},
	"area":       {tag: "area", attrs: []htmlAttr{{name: "shape", value: "$1"}, {name: "coords", value: "$2"}, {name: "href", value: "$3"}, {name: "alt", value: "$4"}}},
	"area:d":     {tag: "area", attrs: []htmlAttr{{name: "shape", value: "default"}, {name: "href", value: "$1"}, {name: "alt", value: "$2"}}},
	"area:c":     {tag: "area", attrs: []htmlAttr{{name: "shape", value: "circle"}, {name: "coords", value: "$1"}, {name: "href", value: "$2"}, {name: "alt", value: "$3"}}},
	"area:r":     {tag: "area", attrs: []htmlAttr{{name: "shape", value: "rect"}, {name: "coords", value: "$1"}, {name: "href", value: "$2"}, {name: "alt", value: "$3"}}},
	"area:p":     {tag: "area", attrs: []htmlAttr{{name: "shape", value: "poly"}, {name: "coords", value: "$1"}, {name: "href", value: "$2"}, {name: "alt", value: "$3"}}},
	"param":      {tag: "param", attrs: []htmlAttr{{name: "name", value: "$1"}, {name: "value", value: "$2"}}},
	"abbr":       {tag: "abbr", attrs: []htmlAttr{{name: "title", value: "$1"}}},
	"bdo":        {tag: "bdo", attrs: []htmlAttr{{name: "dir", value: "$1"}}},
	"bdo:r":      {tag: "bdo", attrs: []htmlAttr{{name: "dir", value: "rtl"}}},
	"bdo:l":      {tag: "bdo", attrs: []htmlAttr{{name: "dir", value: "ltr"}}},
	"data":       {tag: "data", attrs: []htmlAttr{{name: "value", value: "$1"}}},
	"label":      {tag: "label", attrs: []htmlAttr{{name: "for", value: "$1"}}},

	// Forms & inputs
	"form":                 {tag: "form", attrs: []htmlAttr{{name: "action", value: "$1"}}},
	"form:get":             {tag: "form", attrs: []htmlAttr{{name: "action", value: "$1"}, {name: "method", value: "get"}}},
	"form:post":            {tag: "form", attrs: []htmlAttr{{name: "action", value: "$1"}, {name: "method", value: "post"}}},
	"textarea":             {tag: "textarea", attrs: []htmlAttr{{name: "name", value: "$1"}, {name: "id", value: "$2"}, {name: "cols", value: "30"}, {name: "rows", value: "10"}}},
	"tarea":                {tag: "textarea", attrs: []htmlAttr{{name: "name", value: "$1"}, {name: "id", value: "$2"}, {name: "cols", value: "30"}, {name: "rows", value: "10"}}},
	"select":               {tag: "select", attrs: []htmlAttr{{name: "name", value: "$1"}, {name: "id", value: "$2"}}},
	"select:d":             {tag: "select", attrs: []htmlAttr{{name: "name", value: "$1"}, {name: "id", value: "$2"}, {name: "disabled", value: "disabled"}}},
	"select:disabled":      {tag: "select", attrs: []htmlAttr{{name: "name", value: "$1"}, {name: "id", value: "$2"}, {name: "disabled", value: "disabled"}}},
	"option":               {tag: "option", attrs: []htmlAttr{{name: "value", value: "$1"}}},
	"opt":                  {tag: "option", attrs: []htmlAttr{{name: "value", value: "$1"}}},
	"input":                {tag: "input", attrs: []htmlAttr{{name: "type", value: "text"}}},
	"inp":                  {tag: "input", attrs: []htmlAttr{{name: "type", value: "text"}, {name: "name", value: "$1"}, {name: "id", value: "$2"}}},
	"input:text":           {tag: "input", attrs: []htmlAttr{{name: "type", value: "text"}, {name: "name", value: "$1"}, {name: "id", value: "$2"}}},
	"input:t":              {tag: "input", attrs: []htmlAttr{{name: "type", value: "text"}, {name: "name", value: "$1"}, {name: "id", value: "$2"}}},
	"input:email":          {tag: "input", attrs: []htmlAttr{{name: "type", value: "email"}, {name: "name", value: "$1"}, {name: "id", value: "$2"}}},
	"input:password":       {tag: "input", attrs: []htmlAttr{{name: "type", value: "password"}, {name: "name", value: "$1"}, {name: "id", value: "$2"}}},
	"input:p":              {tag: "input", attrs: []htmlAttr{{name: "type", value: "password"}, {name: "name", value: "$1"}, {name: "id", value: "$2"}}},
	"input:checkbox":       {tag: "input", attrs: []htmlAttr{{name: "type", value: "checkbox"}, {name: "name", value: "$1"}, {name: "id", value: "$2"}}},
	"input:c":              {tag: "input", attrs: []htmlAttr{{name: "type", value: "checkbox"}, {name: "name", value: "$1"}, {name: "id", value: "$2"}}},
	"input:radio":          {tag: "input", attrs: []htmlAttr{{name: "type", value: "radio"}, {name: "name", value: "$1"}, {name: "id", value: "$2"}}},
	"input:r":              {tag: "input", attrs: []htmlAttr{{name: "type", value: "radio"}, {name: "name", value: "$1"}, {name: "id", value: "$2"}}},
	"input:submit":         {tag: "input", attrs: []htmlAttr{{name: "type", value: "submit"}, {name: "value", value: "$1"}}},
	"input:s":              {tag: "input", attrs: []htmlAttr{{name: "type", value: "submit"}, {name: "value", value: "$1"}}},
	"input:button":         {tag: "input", attrs: []htmlAttr{{name: "type", value: "button"}, {name: "value", value: "$1"}}},
	"input:b":              {tag: "input", attrs: []htmlAttr{{name: "type", value: "button"}, {name: "value", value: "$1"}}},
	"input:hidden":         {tag: "input", attrs: []htmlAttr{{name: "type", value: "hidden"}, {name: "name", value: "$1"}}},
	"input:h":              {tag: "input", attrs: []htmlAttr{{name: "type", value: "hidden"}, {name: "name", value: "$1"}}},
	"input:file":           {tag: "input", attrs: []htmlAttr{{name: "type", value: "file"}, {name: "name", value: "$1"}, {name: "id", value: "$2"}}},
	"input:f":              {tag: "input", attrs: []htmlAttr{{name: "type", value: "file"}, {name: "name", value: "$1"}, {name: "id", value: "$2"}}},
	"input:image":          {tag: "input", attrs: []htmlAttr{{name: "type", value: "image"}, {name: "src", value: "$1"}, {name: "alt", value: "$2"}}},
	"input:i":              {tag: "input", attrs: []htmlAttr{{name: "type", value: "image"}, {name: "src", value: "$1"}, {name: "alt", value: "$2"}}},
	"input:color":          {tag: "input", attrs: []htmlAttr{{name: "type", value: "color"}, {name: "name", value: "$1"}, {name: "id", value: "$2"}}},
	"input:number":         {tag: "input", attrs: []htmlAttr{{name: "type", value: "number"}, {name: "name", value: "$1"}, {name: "id", value: "$2"}}},
	"input:search":         {tag: "input", attrs: []htmlAttr{{name: "type", value: "search"}, {name: "name", value: "$1"}, {name: "id", value: "$2"}}},
	"input:url":            {tag: "input", attrs: []htmlAttr{{name: "type", value: "url"}, {name: "name", value: "$1"}, {name: "id", value: "$2"}}},
	"input:tel":            {tag: "input", attrs: []htmlAttr{{name: "type", value: "tel"}, {name: "name", value: "$1"}, {name: "id", value: "$2"}}},
	"input:date":           {tag: "input", attrs: []htmlAttr{{name: "type", value: "date"}, {name: "name", value: "$1"}, {name: "id", value: "$2"}}},
	"input:datetime-local": {tag: "input", attrs: []htmlAttr{{name: "type", value: "datetime-local"}, {name: "name", value: "$1"}, {name: "id", value: "$2"}}},
	"input:month":          {tag: "input", attrs: []htmlAttr{{name: "type", value: "month"}, {name: "name", value: "$1"}, {name: "id", value: "$2"}}},
	"input:week":           {tag: "input", attrs: []htmlAttr{{name: "type", value: "week"}, {name: "name", value: "$1"}, {name: "id", value: "$2"}}},
	"input:time":           {tag: "input", attrs: []htmlAttr{{name: "type", value: "time"}, {name: "name", value: "$1"}, {name: "id", value: "$2"}}},
	"input:range":          {tag: "input", attrs: []htmlAttr{{name: "type", value: "range"}, {name: "name", value: "$1"}, {name: "id", value: "$2"}}},
	"input:reset":          {tag: "input", attrs: []htmlAttr{{name: "type", value: "reset"}, {name: "value", value: "$1"}}},
	"btn:s":                {tag: "button", attrs: []htmlAttr{{name: "type", value: "submit"}}},
	"button:s":             {tag: "button", attrs: []htmlAttr{{name: "type", value: "submit"}}},
	"button:submit":        {tag: "button", attrs: []htmlAttr{{name: "type", value: "submit"}}},
	"btn:r":                {tag: "button", attrs: []htmlAttr{{name: "type", value: "reset"}}},
	"button:r":             {tag: "button", attrs: []htmlAttr{{name: "type", value: "reset"}}},
	"button:reset":         {tag: "button", attrs: []htmlAttr{{name: "type", value: "reset"}}},
	"btn:b":                {tag: "button", attrs: []htmlAttr{{name: "type", value: "button"}}},
	"button:b":             {tag: "button", attrs: []htmlAttr{{name: "type", value: "button"}}},
	"button:button":        {tag: "button", attrs: []htmlAttr{{name: "type", value: "button"}}},
	"btn:d":                {tag: "button", attrs: []htmlAttr{{name: "disabled", value: "disabled"}}},
	"button:d":             {tag: "button", attrs: []htmlAttr{{name: "disabled", value: "disabled"}}},
	"button:disabled":      {tag: "button", attrs: []htmlAttr{{name: "disabled", value: "disabled"}}},
}

func applyElementSnippet(node *htmlNode) {
	if def, ok := elementSnippets[node.tag]; ok {
		node.tag = def.tag
		if len(def.attrs) > 0 {
			node.defaultAttrs = append(node.defaultAttrs, def.attrs...)
		}
	}
}

func applyPlusShortcut(node *htmlNode) {
	switch node.tag {
	case "ul", "ol":
		node.children = append(node.children, &htmlNode{tag: "li", multiplier: 1})
	case "table":
		tr := &htmlNode{tag: "tr", multiplier: 1}
		tr.children = append(tr.children, &htmlNode{tag: "td", multiplier: 1})
		node.children = append(node.children, tr)
	case "tr":
		node.children = append(node.children, &htmlNode{tag: "td", multiplier: 1})
	case "dl":
		node.children = append(node.children,
			&htmlNode{tag: "dt", multiplier: 1},
			&htmlNode{tag: "dd", multiplier: 1},
		)
	case "select", "optgroup":
		opt := &htmlNode{tag: "option", multiplier: 1}
		applyElementSnippet(opt)
		node.children = append(node.children, opt)
	case "fieldset":
		node.children = append(node.children, &htmlNode{tag: "legend", multiplier: 1})
	case "figure":
		node.children = append(node.children, &htmlNode{tag: "figcaption", multiplier: 1})
	case "details":
		node.children = append(node.children, &htmlNode{tag: "summary", multiplier: 1})
	case "picture":
		src := &htmlNode{tag: "source", defaultAttrs: []htmlAttr{{name: "srcset", value: "$1"}}, multiplier: 1}
		img := &htmlNode{tag: "img", multiplier: 1}
		applyElementSnippet(img)
		node.children = append(node.children, src, img)
	case "map":
		area := &htmlNode{tag: "area", multiplier: 1}
		applyElementSnippet(area)
		node.children = append(node.children, area)
	case "audio", "video":
		src := &htmlNode{tag: "source", defaultAttrs: []htmlAttr{{name: "src", value: "$1"}, {name: "type", value: "$2"}}, multiplier: 1}
		node.children = append(node.children, src)
	case "colgroup":
		node.children = append(node.children, &htmlNode{tag: "col", multiplier: 1})
	}
}

func parseLoremTag(tag string) int {
	if tag == "lorem" || tag == "lipsum" {
		return 30
	}
	var rest string
	if strings.HasPrefix(tag, "lorem") {
		rest = tag[5:]
	} else if strings.HasPrefix(tag, "lipsum") {
		rest = tag[6:]
	} else {
		return 0
	}
	if rest == "" {
		return 30
	}
	n, err := strconv.Atoi(rest)
	if err != nil {
		if errors.Is(err, strconv.ErrRange) {
			return maxLoremWords
		}
		return 0
	}
	if n <= 0 {
		return 0
	}
	if n > maxLoremWords {
		return maxLoremWords
	}
	return n
}

var loremWordsList = []string{
	"lorem", "ipsum", "dolor", "sit", "amet", "consectetur", "adipisicing", "elit",
	"sed", "do", "eiusmod", "tempor", "incididunt", "ut", "labore", "et", "dolore",
	"magna", "aliqua", "enim", "ad", "minim", "veniam", "quis", "nostrud",
	"exercitation", "ullamco", "laboris", "nisi", "aliquip", "ex", "ea", "commodo",
	"consequat", "duis", "aute", "irure", "in", "reprehenderit", "voluptate",
	"velit", "esse", "cillum", "fugiat", "nulla", "pariatur", "excepteur", "sint",
	"occaecat", "cupidatat", "non", "proident", "sunt", "culpa", "qui", "officia",
	"deserunt", "mollit", "anim", "id", "est", "laborum",
}

func generateLorem(count, seed int) string {
	if count <= 0 {
		return ""
	}
	offset := 0
	if seed > 1 {
		offset = ((seed - 1) * 7) % len(loremWordsList)
	}
	var b strings.Builder
	for i := 0; i < count; i++ {
		if i > 0 {
			b.WriteByte(' ')
		}
		w := loremWordsList[(offset+i)%len(loremWordsList)]
		if i == 0 {
			b.WriteByte(w[0] - 'a' + 'A')
			b.WriteString(w[1:])
		} else {
			b.WriteString(w)
		}
	}
	b.WriteByte('.')
	return b.String()
}

// ============================================================================
// Classic CSS Property & Shortcut Maps
// ============================================================================

var classicCSSShortcuts = map[string]string{
	// Display
	"df":  "display: flex;",
	"db":  "display: block;",
	"dn":  "display: none;",
	"di":  "display: inline;",
	"dib": "display: inline-block;",
	"dg":  "display: grid;",
	"dif": "display: inline-flex;",
	"dig": "display: inline-grid;",
	"dt":  "display: table;",

	// Flexbox & Grid
	"jcc":  "justify-content: center;",
	"jcsb": "justify-content: space-between;",
	"jcsa": "justify-content: space-around;",
	"jcse": "justify-content: space-evenly;",
	"jcfs": "justify-content: flex-start;",
	"jcfe": "justify-content: flex-end;",
	"aic":  "align-items: center;",
	"aifs": "align-items: flex-start;",
	"aife": "align-items: flex-end;",
	"ais":  "align-items: stretch;",
	"aib":  "align-items: baseline;",
	"fdc":  "flex-direction: column;",
	"fdr":  "flex-direction: row;",
	"fdcr": "flex-direction: column-reverse;",
	"fdrr": "flex-direction: row-reverse;",
	"fww":  "flex-wrap: wrap;",
	"fwn":  "flex-wrap: nowrap;",

	// Position
	"pa":    "position: absolute;",
	"poa":   "position: absolute;",
	"por":   "position: relative;",
	"pof":   "position: fixed;",
	"pos":   "position: static;",
	"post":  "position: sticky;",
	"pos:a": "position: absolute;",
	"pos:r": "position: relative;",
	"pos:f": "position: fixed;",
	"pos:s": "position: static;",

	// Text
	"tac": "text-align: center;",
	"tal": "text-align: left;",
	"tar": "text-align: right;",
	"taj": "text-align: justify;",
	"tdn": "text-decoration: none;",
	"tdu": "text-decoration: underline;",
	"ttu": "text-transform: uppercase;",
	"ttl": "text-transform: lowercase;",
	"ttc": "text-transform: capitalize;",

	// Misc
	"curp":   "cursor: pointer;",
	"curd":   "cursor: default;",
	"oh":     "overflow: hidden;",
	"oa":     "overflow: auto;",
	"os":     "overflow: scroll;",
	"ovv":    "overflow: visible;",
	"bxz":    "box-sizing: border-box;",
	"bxz:cb": "box-sizing: content-box;",
	"fl":     "float: left;",
	"fr":     "float: right;",
	"fn":     "float: none;",
	"clb":    "clear: both;",
	"vh":     "visibility: hidden;",
	"vv":     "visibility: visible;",
	"m0a":    "margin: 0 auto;",
}

func expandCSSProperty(abbr string) string {
	cssProps := map[string]string{
		"m":    "margin",
		"mt":   "margin-top",
		"mr":   "margin-right",
		"mb":   "margin-bottom",
		"ml":   "margin-left",
		"p":    "padding",
		"pt":   "padding-top",
		"pr":   "padding-right",
		"pb":   "padding-bottom",
		"pl":   "padding-left",
		"w":    "width",
		"h":    "height",
		"maw":  "max-width",
		"miw":  "min-width",
		"mah":  "max-height",
		"mih":  "min-height",
		"d":    "display",
		"bg":   "background",
		"bgc":  "background-color",
		"c":    "color",
		"fz":   "font-size",
		"fw":   "font-weight",
		"ff":   "font-family",
		"lh":   "line-height",
		"ls":   "letter-spacing",
		"ta":   "text-align",
		"td":   "text-decoration",
		"pos":  "position",
		"t":    "top",
		"r":    "right",
		"b":    "bottom",
		"l":    "left",
		"z":    "z-index",
		"fl":   "float",
		"cl":   "clear",
		"o":    "opacity",
		"op":   "opacity",
		"v":    "visibility",
		"ov":   "overflow",
		"bd":   "border",
		"bdrs": "border-radius",
		"bxz":  "box-sizing",
		"cur":  "cursor",
		"g":    "gap",
	}

	if prop, ok := cssProps[abbr]; ok {
		return prop
	}

	return abbr
}
