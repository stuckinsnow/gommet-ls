package gommet

import (
	"fmt"
	"strconv"
	"strings"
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
	// Check for snippet match first
	if snippet, ok := e.snippets["html"][abbr]; ok {
		return snippet
	}

	nodes := parseHTML(abbr)
	if len(nodes) == 0 {
		return ""
	}

	var result strings.Builder
	for i, node := range nodes {
		isLast := i == len(nodes)-1
		// Use render() to handle multipliers, but pass isLast for $0 placement
		if node.multiplier > 1 {
			for j := 0; j < node.multiplier; j++ {
				isLastMult := j == node.multiplier-1
				result.WriteString(node.renderSingle(0, j+1, isLast && isLastMult, isJSX))
				if j < node.multiplier-1 {
					result.WriteString("\n")
				}
			}
		} else {
			result.WriteString(node.renderSingle(0, 1, isLast, isJSX))
		}
		if i < len(nodes)-1 {
			result.WriteString("\n")
		}
	}
	return result.String()
}

func (e *Expander) expandCSS(abbr string) string {
	if snippet, ok := e.snippets["css"][abbr]; ok {
		return snippet
	}

	if tw := expandTailwindDynamic(abbr); tw != "" {
		return tw
	}

	// Extract property and value (e.g., m10 -> margin: 10)
	prop, value := parseCSSAbbreviation(abbr)
	if prop == "" {
		return ""
	}

	if value == "" {
		value = "$1"
	}

	return fmt.Sprintf("%s: %s;", prop, value)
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
	for i < len(abbr) && !isDigit(abbr[i]) && abbr[i] != '-' && abbr[i] != ':' {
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

func isDigit(ch byte) bool {
	return ch >= '0' && ch <= '9'
}

type htmlNode struct {
	tag        string
	id         string
	classes    []string
	attrs      map[string]string
	text       string
	children   []*htmlNode
	multiplier int
}

func (n *htmlNode) render(indent int, isJSX bool) string {
	if n.multiplier > 1 {
		var result strings.Builder
		for i := 0; i < n.multiplier; i++ {
			isLast := i == n.multiplier-1
			result.WriteString(n.renderSingle(indent, i+1, isLast, isJSX))
			if i < n.multiplier-1 {
				result.WriteString("\n")
			}
		}
		return result.String()
	}
	return n.renderSingle(indent, 1, true, isJSX)
}

func (n *htmlNode) renderSingle(indent, index int, isLast bool, isJSX bool) string {
	var result strings.Builder

	tabs := strings.Repeat("\t", indent)
	result.WriteString(tabs)
	result.WriteString("<")
	result.WriteString(n.tag)

	if n.id != "" {
		id := strings.ReplaceAll(n.id, "$", strconv.Itoa(index))
		result.WriteString(fmt.Sprintf(` id="%s"`, id))
	}

	if len(n.classes) > 0 {
		classAttr := "class"
		if isJSX {
			classAttr = "className"
		}
		result.WriteString(fmt.Sprintf(` %s="`, classAttr))
		for i, cls := range n.classes {
			if i > 0 {
				result.WriteString(" ")
			}
			cls = strings.ReplaceAll(cls, "$", strconv.Itoa(index))
			result.WriteString(cls)
		}
		result.WriteString(`"`)
	}

	for k, v := range n.attrs {
		v = strings.ReplaceAll(v, "$", strconv.Itoa(index))
		result.WriteString(fmt.Sprintf(` %s="%s"`, k, v))
	}

	result.WriteString(">")

	if n.text != "" {
		text := strings.ReplaceAll(n.text, "$", strconv.Itoa(index))
		result.WriteString(text)
	} else if len(n.children) > 0 {
		result.WriteString("\n")
		for i, child := range n.children {
			isLastChild := i == len(n.children)-1
			// Pass isLast down to children - only last child of last parent gets $0
			result.WriteString(child.renderSingle(indent+1, 1, isLast && isLastChild, isJSX))
			result.WriteString("\n")
		}
		result.WriteString(tabs)
	} else {
		// Only add $0 to the last element
		if isLast {
			result.WriteString("$0")
		}
	}

	result.WriteString("</")
	result.WriteString(n.tag)
	result.WriteString(">")

	return result.String()
}

func parseHTML(abbr string) []*htmlNode {
	if abbr == "" {
		return nil
	}

	// Handle sibling operator first - split into multiple root nodes
	siblings := splitSiblings(abbr)
	if len(siblings) > 1 {
		var nodes []*htmlNode
		for _, sib := range siblings {
			parsed := parseSingleHTML(sib)
			if parsed != nil {
				nodes = append(nodes, parsed)
			}
		}
		return nodes
	}

	// Single node
	node := parseSingleHTML(abbr)
	if node == nil {
		return nil
	}
	return []*htmlNode{node}
}

func splitSiblings(abbr string) []string {
	var siblings []string
	var current strings.Builder
	depth := 0

	for i := 0; i < len(abbr); i++ {
		ch := abbr[i]
		if ch == '(' || ch == '[' {
			depth++
		} else if ch == ')' || ch == ']' {
			depth--
		} else if ch == '+' && depth == 0 {
			if current.Len() > 0 {
				siblings = append(siblings, current.String())
				current.Reset()
			}
			continue
		}
		current.WriteByte(ch)
	}

	if current.Len() > 0 {
		siblings = append(siblings, current.String())
	}

	if len(siblings) == 0 {
		return []string{abbr}
	}
	return siblings
}

func parseSingleHTML(abbr string) *htmlNode {
	if abbr == "" {
		return nil
	}

	// Handle multiplication - find *N where N is a number
	multIdx := strings.LastIndex(abbr, "*")
	if multIdx != -1 && multIdx < len(abbr)-1 {
		// Extract just the number after *
		numEnd := multIdx + 1
		for numEnd < len(abbr) && abbr[numEnd] >= '0' && abbr[numEnd] <= '9' {
			numEnd++
		}
		if numEnd > multIdx+1 {
			if n, err := strconv.Atoi(abbr[multIdx+1 : numEnd]); err == nil {
				// Reconstruct without the *N part
				remaining := abbr[:multIdx] + abbr[numEnd:]
				node := parseSingleHTML(remaining)
				if node != nil {
					node.multiplier = n
				}
				return node
			}
		}
	}

	// Handle child operator (find first unescaped > outside brackets/braces)
	depth := 0
	for i := 0; i < len(abbr); i++ {
		switch abbr[i] {
		case '(', '[', '{':
			depth++
		case ')', ']', '}':
			depth--
		case '>':
			if depth == 0 && i > 0 && i < len(abbr)-1 {
				parent := parseSingleHTML(abbr[:i])
				children := parseHTML(abbr[i+1:])
				if parent != nil && len(children) > 0 {
					parent.children = append(parent.children, children...)
				}
				return parent
			}
		}
	}

	// Parse single element
	node := &htmlNode{
		tag:        "div",
		classes:    []string{},
		attrs:      make(map[string]string),
		multiplier: 1,
	}

	// Extract tag name
	i := 0
	for i < len(abbr) && isTagChar(abbr[i]) {
		i++
	}

	if i > 0 {
		node.tag = abbr[:i]
	}

	// Parse id and classes
	for i < len(abbr) {
		if abbr[i] == '#' {
			i++
			start := i
			for i < len(abbr) && isIDClassChar(abbr[i]) {
				i++
			}
			node.id = abbr[start:i]
		} else if abbr[i] == '.' {
			i++
			start := i
			for i < len(abbr) {
				if abbr[i] == '[' {
					depth := 1
					i++
					for i < len(abbr) && depth > 0 {
						if abbr[i] == '[' {
							depth++
						} else if abbr[i] == ']' {
							depth--
						}
						i++
					}
				} else if isClassChar(abbr[i]) {
					i++
				} else {
					break
				}
			}
			if i > start {
				node.classes = append(node.classes, abbr[start:i])
			}
		} else if abbr[i] == '{' {
			i++
			start := i
			for i < len(abbr) && abbr[i] != '}' {
				i++
			}
			node.text = abbr[start:i]
			if i < len(abbr) {
				i++
			}
		} else {
			break
		}
	}

	return node
}

func isTagChar(ch byte) bool {
	return (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || (ch >= '0' && ch <= '9')
}

func isIDClassChar(ch byte) bool {
	return (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || (ch >= '0' && ch <= '9') || ch == '-' || ch == '_' || ch == '$'
}

func isClassChar(ch byte) bool {
	return isIDClassChar(ch) || ch == ':' || ch == '/' || ch == '!'
}

func expandCSSProperty(abbr string) string {
	cssProps := map[string]string{
		"m":   "margin",
		"mt":  "margin-top",
		"mr":  "margin-right",
		"mb":  "margin-bottom",
		"ml":  "margin-left",
		"p":   "padding",
		"pt":  "padding-top",
		"pr":  "padding-right",
		"pb":  "padding-bottom",
		"pl":  "padding-left",
		"w":   "width",
		"h":   "height",
		"d":   "display",
		"bg":  "background",
		"c":   "color",
		"fz":  "font-size",
		"fw":  "font-weight",
		"ta":  "text-align",
		"td":  "text-decoration",
		"pos": "position",
		"t":   "top",
		"r":   "right",
		"b":   "bottom",
		"l":   "left",
		"z":   "z-index",
		"fl":  "float",
		"cl":  "clear",
		"o":   "opacity",
		"v":   "visibility",
		"ov":  "overflow",
	}

	if prop, ok := cssProps[abbr]; ok {
		return prop
	}

	return abbr
}
