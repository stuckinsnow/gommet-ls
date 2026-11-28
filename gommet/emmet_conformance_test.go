package gommet

import (
	"regexp"
	"strings"
	"testing"
)

var tabstopRe = regexp.MustCompile(`\$\d+`)

func stripTabstops(s string) string {
	return tabstopRe.ReplaceAllString(s, "")
}

func TestEmmetHTMLOperators(t *testing.T) {
	e := NewExpander()

	tests := []struct {
		name string
		abbr string
		want string
	}{
		{
			name: "child operator",
			abbr: "div>ul>li",
			want: "<div>\n\t<ul>\n\t\t<li></li>\n\t</ul>\n</div>",
		},
		{
			name: "sibling operator",
			abbr: "div+p+bq",
			want: "<div></div>\n<p></p>\n<blockquote></blockquote>",
		},
		{
			name: "climb-up single",
			abbr: "div+div>p>span+em^bq",
			want: "<div></div>\n<div>\n\t<p>\n\t\t<span></span>\n\t\t<em></em>\n\t</p>\n\t<blockquote></blockquote>\n</div>",
		},
		{
			name: "climb-up multiple",
			abbr: "div+div>p>span+em^^bq",
			want: "<div></div>\n<div>\n\t<p>\n\t\t<span></span>\n\t\t<em></em>\n\t</p>\n</div>\n<blockquote></blockquote>",
		},
		{
			name: "grouping basic",
			abbr: "div>(header>ul>li*2>a)+footer>p",
			want: "<div>\n\t<header>\n\t\t<ul>\n\t\t\t<li>\n\t\t\t\t<a href=\"\"></a>\n\t\t\t</li>\n\t\t\t<li>\n\t\t\t\t<a href=\"\"></a>\n\t\t\t</li>\n\t\t</ul>\n\t</header>\n\t<footer>\n\t\t<p></p>\n\t</footer>\n</div>",
		},
		{
			name: "grouping with multiplier",
			abbr: "(div>dl>(dt+dd)*2)+footer>p",
			want: "<div>\n\t<dl>\n\t\t<dt></dt>\n\t\t<dd></dd>\n\t\t<dt></dt>\n\t\t<dd></dd>\n\t</dl>\n</div>\n<footer>\n\t<p></p>\n</footer>",
		},
		{
			name: "text content",
			abbr: "a{Click me}",
			want: `<a href="">Click me</a>`,
		},
		{
			name: "text with sibling",
			abbr: "p>{Click }+a{here}+{ to continue}",
			want: "<p>\n\tClick \n\t<a href=\"\">here</a>\n\t to continue\n</p>",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := stripTabstops(e.expandHTML(tt.abbr, false))
			if got != tt.want {
				t.Errorf("expandHTML(%q)\ngot:\n%s\nwant:\n%s", tt.abbr, got, tt.want)
			}
		})
	}
}

func TestEmmetHTMLMultiplicationAndNumbering(t *testing.T) {
	e := NewExpander()

	tests := []struct {
		name string
		abbr string
		want string
	}{
		{
			name: "child multiplier",
			abbr: "ul>li*3",
			want: "<ul>\n\t<li></li>\n\t<li></li>\n\t<li></li>\n</ul>",
		},
		{
			name: "parent multiplier with child",
			abbr: "div*2>p",
			want: "<div>\n\t<p></p>\n</div>\n<div>\n\t<p></p>\n</div>",
		},
		{
			name: "nested multipliers",
			abbr: "table>tr*2>td*2",
			want: "<table>\n\t<tr>\n\t\t<td></td>\n\t\t<td></td>\n\t</tr>\n\t<tr>\n\t\t<td></td>\n\t\t<td></td>\n\t</tr>\n</table>",
		},
		{
			name: "basic numbering",
			abbr: "ul>li.item$*3",
			want: "<ul>\n\t<li class=\"item1\"></li>\n\t<li class=\"item2\"></li>\n\t<li class=\"item3\"></li>\n</ul>",
		},
		{
			name: "zero-padded numbering",
			abbr: "ul>li.item$$$*3",
			want: "<ul>\n\t<li class=\"item001\"></li>\n\t<li class=\"item002\"></li>\n\t<li class=\"item003\"></li>\n</ul>",
		},
		{
			name: "numbering with start offset",
			abbr: "ul>li.item$@3*3",
			want: "<ul>\n\t<li class=\"item3\"></li>\n\t<li class=\"item4\"></li>\n\t<li class=\"item5\"></li>\n</ul>",
		},
		{
			name: "reverse numbering",
			abbr: "ul>li.item$@-*3",
			want: "<ul>\n\t<li class=\"item3\"></li>\n\t<li class=\"item2\"></li>\n\t<li class=\"item1\"></li>\n</ul>",
		},
		{
			name: "reverse numbering with base",
			abbr: "ul>li.item$@-3*3",
			want: "<ul>\n\t<li class=\"item5\"></li>\n\t<li class=\"item4\"></li>\n\t<li class=\"item3\"></li>\n</ul>",
		},
		{
			name: "numbering in text and id",
			abbr: "h$[title=topic$]{Headline $}*2",
			want: "<h1 title=\"topic1\">Headline 1</h1>\n<h2 title=\"topic2\">Headline 2</h2>",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := stripTabstops(e.expandHTML(tt.abbr, false))
			if got != tt.want {
				t.Errorf("expandHTML(%q)\ngot:\n%s\nwant:\n%s", tt.abbr, got, tt.want)
			}
		})
	}
}

func TestEmmetHTMLAttributes(t *testing.T) {
	e := NewExpander()

	tests := []struct {
		name string
		abbr string
		want string
	}{
		{
			name: "single attribute quoted",
			abbr: `a[href="#"]`,
			want: `<a href="#"></a>`,
		},
		{
			name: "multiple attributes with spaces in value",
			abbr: `p[title="Hello world" data-test=1]`,
			want: `<p title="Hello world" data-test="1"></p>`,
		},
		{
			name: "empty attribute",
			abbr: `td[rowspan=2 colspan=3 title]`,
			want: `<td rowspan="2" colspan="3" title=""></td>`,
		},
		{
			name: "boolean attribute on void tag",
			abbr: `input[type=email required]`,
			want: `<input type="email" required>`,
		},
		{
			name: "implicit div with attribute",
			abbr: `[data-id=42]`,
			want: `<div data-id="42"></div>`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := stripTabstops(e.expandHTML(tt.abbr, false))
			if got != tt.want {
				t.Errorf("expandHTML(%q)\ngot:\n%s\nwant:\n%s", tt.abbr, got, tt.want)
			}
		})
	}
}

func TestEmmetHTMLVoidAndJSXTags(t *testing.T) {
	e := NewExpander()

	tests := []struct {
		name  string
		abbr  string
		isJSX bool
		want  string
	}{
		{
			name:  "img with class in html",
			abbr:  "img.hero",
			isJSX: false,
			want:  `<img src="" alt="" class="hero">`,
		},
		{
			name:  "img with class in jsx",
			abbr:  "img.hero",
			isJSX: true,
			want:  `<img src="" alt="" className="hero" />`,
		},
		{
			name:  "br in html",
			abbr:  "br",
			isJSX: false,
			want:  `<br>`,
		},
		{
			name:  "br in jsx",
			abbr:  "br",
			isJSX: true,
			want:  `<br />`,
		},
		{
			name:  "hr in html",
			abbr:  "hr",
			isJSX: false,
			want:  `<hr>`,
		},
		{
			name:  "input with id in html",
			abbr:  "input#email",
			isJSX: false,
			want:  `<input type="text" id="email">`,
		},
		{
			name:  "input with id in jsx",
			abbr:  "input#email",
			isJSX: true,
			want:  `<input type="text" id="email" />`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := stripTabstops(e.expandHTML(tt.abbr, tt.isJSX))
			if got != tt.want {
				t.Errorf("expandHTML(%q, jsx=%v)\ngot:\n%s\nwant:\n%s", tt.abbr, tt.isJSX, got, tt.want)
			}
		})
	}
}

func TestEmmetHTMLImplicitTags(t *testing.T) {
	e := NewExpander()

	tests := []struct {
		name string
		abbr string
		want string
	}{
		{
			name: "root class defaults to div",
			abbr: ".wrap",
			want: `<div class="wrap"></div>`,
		},
		{
			name: "ul child defaults to li",
			abbr: "ul>.item*2",
			want: "<ul>\n\t<li class=\"item\"></li>\n\t<li class=\"item\"></li>\n</ul>",
		},
		{
			name: "ol child defaults to li",
			abbr: "ol>.step",
			want: "<ol>\n\t<li class=\"step\"></li>\n</ol>",
		},
		{
			name: "table child defaults to tr and td",
			abbr: "table>.row>.col",
			want: "<table>\n\t<tr class=\"row\">\n\t\t<td class=\"col\"></td>\n\t</tr>\n</table>",
		},
		{
			name: "inline parent defaults to span",
			abbr: "em>.info",
			want: "<em>\n\t<span class=\"info\"></span>\n</em>",
		},
		{
			name: "select child defaults to option",
			abbr: "select>.opt*2",
			want: "<select name=\"\" id=\"\">\n\t<option value=\"\" class=\"opt\"></option>\n\t<option value=\"\" class=\"opt\"></option>\n</select>",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := stripTabstops(e.expandHTML(tt.abbr, false))
			if got != tt.want {
				t.Errorf("expandHTML(%q)\ngot:\n%s\nwant:\n%s", tt.abbr, got, tt.want)
			}
		})
	}
}

func TestEmmetHTMLSnippets(t *testing.T) {
	e := NewExpander()

	tests := []struct {
		name string
		abbr string
		want string
	}{
		{
			name: "html:5 boilerplate",
			abbr: "html:5",
			want: "<!DOCTYPE html>\n<html lang=\"en\">\n<head>\n\t<meta charset=\"UTF-8\">\n\t<meta name=\"viewport\" content=\"width=device-width, initial-scale=1.0\">\n\t<title></title>\n</head>\n<body>\n\t\n</body>\n</html>",
		},
		{
			name: "link:css",
			abbr: "link:css",
			want: `<link rel="stylesheet" href="style.css">`,
		},
		{
			name: "script:src",
			abbr: "script:src",
			want: `<script src=""></script>`,
		},
		{
			name: "form:post with nested input snippets",
			abbr: "form:post>input:text+input:submit",
			want: "<form action=\"\" method=\"post\">\n\t<input type=\"text\" name=\"\" id=\"\">\n\t<input type=\"submit\" value=\"\">\n</form>",
		},
		{
			name: "input:checkbox",
			abbr: "input:checkbox",
			want: `<input type="checkbox" name="" id="">`,
		},
		{
			name: "input:email",
			abbr: "input:email",
			want: `<input type="email" name="" id="">`,
		},
		{
			name: "btn:s",
			abbr: "btn:s",
			want: `<button type="submit"></button>`,
		},
		{
			name: "semantic aliases",
			abbr: "hdr+main>sect>art+ftr",
			want: "<header></header>\n<main>\n\t<section>\n\t\t<article></article>\n\t\t<footer></footer>\n\t</section>\n</main>",
		},
		{
			name: "ul+ expands with child li",
			abbr: "ul+",
			want: "<ul>\n\t<li></li>\n</ul>",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := stripTabstops(e.expandHTML(tt.abbr, false))
			if got != tt.want {
				t.Errorf("expandHTML(%q)\ngot:\n%s\nwant:\n%s", tt.abbr, got, tt.want)
			}
		})
	}
}

func TestEmmetHTMLLorem(t *testing.T) {
	e := NewExpander()

	t.Run("lorem default word count", func(t *testing.T) {
		got := strings.TrimSpace(stripTabstops(e.expandHTML("lorem", false)))
		words := strings.Fields(got)
		if len(words) != 30 {
			t.Errorf("expandHTML(\"lorem\") produced %d words (%q), want 30", len(words), got)
		}
		if !strings.HasPrefix(got, "Lorem ipsum") {
			t.Errorf("expandHTML(\"lorem\") = %q, want prefix \"Lorem ipsum\"", got)
		}
	})

	t.Run("lorem exact word count", func(t *testing.T) {
		got := strings.TrimSpace(stripTabstops(e.expandHTML("lorem5", false)))
		words := strings.Fields(got)
		if len(words) != 5 {
			t.Errorf("expandHTML(\"lorem5\") produced %d words (%q), want 5", len(words), got)
		}
	})

	t.Run("lorem inside list", func(t *testing.T) {
		got := stripTabstops(e.expandHTML("ul>li*3>lorem4", false))
		if strings.Count(got, "<li>") != 3 || strings.Count(got, "</li>") != 3 {
			t.Errorf("expandHTML(\"ul>li*3>lorem4\") = %q, want 3 <li> items with lorem text", got)
		}
	})
}

func TestEmmetCSSClassic(t *testing.T) {
	e := NewExpander()

	tests := []struct {
		name string
		abbr string
		want string
	}{
		// Units & numeric values
		{"zero no unit", "m0", "margin: 0;"},
		{"integer defaults to px", "m10", "margin: 10px;"},
		{"float defaults to em", "m1.5", "margin: 1.5em;"},
		{"percent alias", "p10p", "padding: 10%;"},
		{"rem alias", "w100r", "width: 100rem;"},
		{"em alias", "fz2e", "font-size: 2em;"},
		{"explicit unit", "h50vh", "height: 50vh;"},
		{"multi-value shorthand", "m10-20", "margin: 10px 20px;"},
		{"four-value shorthand", "p10-20-30-40", "padding: 10px 20px 30px 40px;"},
		{"unitless z-index", "z10", "z-index: 10;"},
		{"unitless font-weight", "fw700", "font-weight: 700;"},
		{"unitless line-height", "lh1.5", "line-height: 1.5;"},
		{"unitless opacity", "o0.5", "opacity: 0.5;"},

		// Important modifier
		{"important numeric", "m10!", "margin: 10px !important;"},
		{"important keyword shortcut", "df!", "display: flex !important;"},

		// Color shorthands
		{"color 1 hex digit", "c#3", "color: #333;"},
		{"color 2 hex digits", "c#e0", "color: #e0e0e0;"},
		{"color 3 hex digits", "c#fc0", "color: #fc0;"},
		{"bg hex shorthand", "bg#f", "background: #fff;"},
		{"color with alpha", "c#0.5", "color: rgba(0, 0, 0, 0.5);"},

		// Classic display / layout / typography shortcuts
		{"display flex", "df", "display: flex;"},
		{"display block", "db", "display: block;"},
		{"display none", "dn", "display: none;"},
		{"display inline-block", "dib", "display: inline-block;"},
		{"display grid", "dg", "display: grid;"},
		{"justify-content center", "jcc", "justify-content: center;"},
		{"justify-content space-between", "jcsb", "justify-content: space-between;"},
		{"align-items center", "aic", "align-items: center;"},
		{"flex-direction column", "fdc", "flex-direction: column;"},
		{"position absolute", "poa", "position: absolute;"},
		{"position relative", "por", "position: relative;"},
		{"position fixed", "pof", "position: fixed;"},
		{"text-align center", "tac", "text-align: center;"},
		{"text-decoration none", "tdn", "text-decoration: none;"},
		{"cursor pointer", "curp", "cursor: pointer;"},
		{"overflow hidden", "oh", "overflow: hidden;"},
		{"box-sizing border-box", "bxz", "box-sizing: border-box;"},

		// Chained CSS abbreviations
		{"chained flex centering", "df+jcc+aic", "display: flex;\njustify-content: center;\nalign-items: center;"},
		{"chained spacing", "m10+p20", "margin: 10px;\npadding: 20px;"},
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

func TestEmmetHTMLAdvancedSyntax(t *testing.T) {
	e := NewExpander()

	tests := []struct {
		name  string
		abbr  string
		isJSX bool
		want  string
	}{
		{
			name: "inherited numbering in child",
			abbr: `ul>li*3>a[href="page$.html"]{Page $}`,
			want: "<ul>\n\t<li>\n\t\t<a href=\"page1.html\">Page 1</a>\n\t</li>\n\t<li>\n\t\t<a href=\"page2.html\">Page 2</a>\n\t</li>\n\t<li>\n\t\t<a href=\"page3.html\">Page 3</a>\n\t</li>\n</ul>",
		},
		{
			name: "inherited numbering in multiplied group",
			abbr: `(dt{Term $}+dd{Def $})*2`,
			want: "<dt>Term 1</dt>\n<dd>Def 1</dd>\n<dt>Term 2</dt>\n<dd>Def 2</dd>",
		},
		{
			name: "classic emmet homepage example",
			abbr: `div#page>div.logo+ul#navigation>li*3>a{Item $}`,
			want: "<div id=\"page\">\n\t<div class=\"logo\"></div>\n\t<ul id=\"navigation\">\n\t\t<li>\n\t\t\t<a href=\"\">Item 1</a>\n\t\t</li>\n\t\t<li>\n\t\t\t<a href=\"\">Item 2</a>\n\t\t</li>\n\t\t<li>\n\t\t\t<a href=\"\">Item 3</a>\n\t\t</li>\n\t</ul>\n</div>",
		},
		{
			name: "self-closing slash override",
			abbr: `div/`,
			want: `<div />`,
		},
		{
			name:  "self-closing custom component in jsx",
			abbr:  `MyCard.active/`,
			isJSX: true,
			want:  `<MyCard className="active" />`,
		},
		{
			name: "emmet boolean attribute dot shorthand",
			abbr: `div[data-open. role=dialog]`,
			want: `<div data-open role="dialog"></div>`,
		},
		{
			name:  "jsx label uses htmlFor",
			abbr:  `label[for=email]{Email}`,
			isJSX: true,
			want:  `<label htmlFor="email">Email</label>`,
		},
		{
			name:  "jsx expression attribute unquoted",
			abbr:  `button[onClick={handleClick}]{Save}`,
			isJSX: true,
			want:  `<button onClick={handleClick}>Save</button>`,
		},
		{
			name: "implicit tag in colgroup",
			abbr: `colgroup>.col*2`,
			want: "<colgroup>\n\t<col class=\"col\">\n\t<col class=\"col\">\n</colgroup>",
		},
		{
			name: "implicit tag in dl",
			abbr: `dl>.term`,
			want: "<dl>\n\t<dt class=\"term\"></dt>\n</dl>",
		},
		{
			name: "implicit tag in tbody",
			abbr: `tbody>.row>.cell`,
			want: "<tbody>\n\t<tr class=\"row\">\n\t\t<td class=\"cell\"></td>\n\t</tr>\n</tbody>",
		},
		{
			name: "implicit tag in map",
			abbr: `map>.zone`,
			want: "<map name=\"\">\n\t<area shape=\"\" coords=\"\" href=\"\" alt=\"\" class=\"zone\">\n</map>",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := stripTabstops(e.expandHTML(tt.abbr, tt.isJSX))
			if got != tt.want {
				t.Errorf("expandHTML(%q, jsx=%v)\ngot:\n%s\nwant:\n%s", tt.abbr, tt.isJSX, got, tt.want)
			}
		})
	}
}

func TestEmmetHTMLAbbreviations(t *testing.T) {
	e := NewExpander()

	tests := []struct {
		name string
		abbr string
		want string
	}{
		// Meta & Link
		{"meta:vp", "meta:vp", `<meta name="viewport" content="width=device-width, initial-scale=1.0">`},
		{"meta:utf", "meta:utf", `<meta http-equiv="Content-Type" content="text/html;charset=UTF-8">`},
		{"meta:desc", "meta:desc", `<meta name="description" content="">`},
		{"meta:kw", "meta:kw", `<meta name="keywords" content="">`},
		{"link:print", "link:print", `<link rel="stylesheet" href="print.css" media="print">`},
		{"link:touch", "link:touch", `<link rel="apple-touch-icon" href="favicon.png">`},
		{"link:rss", "link:rss", `<link rel="alternate" type="application/rss+xml" title="RSS" href="rss.xml">`},
		{"link:atom", "link:atom", `<link rel="alternate" type="application/atom+xml" title="Atom" href="atom.xml">`},
		{"base", "base", `<base href="">`},

		// Links & Media
		{"a:blank", "a:blank", `<a href="http://" target="_blank" rel="noopener noreferrer"></a>`},
		{"a:tel", "a:tel", `<a href="tel:+"></a>`},
		{"img:s", "img:s", `<img srcset="" src="" alt="">`},
		{"img:z", "img:z", `<img sizes="" srcset="" src="" alt="">`},
		{"audio", "audio", `<audio src=""></audio>`},
		{"video", "video", `<video src=""></video>`},
		{"iframe", "iframe", `<iframe src="" frameborder="0"></iframe>`},
		{"abbr", "abbr", `<abbr title=""></abbr>`},
		{"bdo:r", "bdo:r", `<bdo dir="rtl"></bdo>`},
		{"bdo:l", "bdo:l", `<bdo dir="ltr"></bdo>`},
		{"data", "data", `<data value=""></data>`},
		{"html comment", "c", `<!--  -->`},

		// Forms & Controls
		{"textarea", "textarea", `<textarea name="" id="" cols="30" rows="10"></textarea>`},
		{"tarea alias", "tarea", `<textarea name="" id="" cols="30" rows="10"></textarea>`},
		{"select", "select", `<select name="" id=""></select>`},
		{"select:d", "select:d", `<select name="" id="" disabled="disabled"></select>`},
		{"option", "opt", `<option value=""></option>`},
		{"btn:d", "btn:d", `<button disabled="disabled"></button>`},
		{"input:color", "input:color", `<input type="color" name="" id="">`},
		{"input:image", "input:image", `<input type="image" src="" alt="">`},
		{"input:datetime-local", "input:datetime-local", `<input type="datetime-local" name="" id="">`},
		{"input:month", "input:month", `<input type="month" name="" id="">`},
		{"input:week", "input:week", `<input type="week" name="" id="">`},
		{"input:time", "input:time", `<input type="time" name="" id="">`},

		// Compound '+' abbreviations
		{"ol+", "ol+", "<ol>\n\t<li></li>\n</ol>"},
		{"dl+", "dl+", "<dl>\n\t<dt></dt>\n\t<dd></dd>\n</dl>"},
		{"table+", "table+", "<table>\n\t<tr>\n\t\t<td></td>\n\t</tr>\n</table>"},
		{"tr+", "tr+", "<tr>\n\t<td></td>\n</tr>"},
		{"select+", "select+", "<select name=\"\" id=\"\">\n\t<option value=\"\"></option>\n</select>"},
		{"optg+", "optg+", "<optgroup>\n\t<option value=\"\"></option>\n</optgroup>"},
		{"fset+", "fset+", "<fieldset>\n\t<legend></legend>\n</fieldset>"},
		{"fig+", "fig+", "<figure>\n\t<figcaption></figcaption>\n</figure>"},
		{"pic+", "pic+", "<picture>\n\t<source srcset=\"\">\n\t<img src=\"\" alt=\"\">\n</picture>"},
		{"det+", "det+", "<details>\n\t<summary></summary>\n</details>"},
		{"map+", "map+", "<map name=\"\">\n\t<area shape=\"\" coords=\"\" href=\"\" alt=\"\">\n</map>"},
		{"audio+", "audio+", "<audio src=\"\">\n\t<source src=\"\" type=\"\">\n</audio>"},
		{"video+", "video+", "<video src=\"\">\n\t<source src=\"\" type=\"\">\n</video>"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := stripTabstops(e.expandHTML(tt.abbr, false))
			if got != tt.want {
				t.Errorf("expandHTML(%q)\ngot:\n%s\nwant:\n%s", tt.abbr, got, tt.want)
			}
		})
	}
}

func TestEmmetHTMLFilters(t *testing.T) {
	e := NewExpander()

	tests := []struct {
		name string
		abbr string
		want string
	}{
		{
			name: "comment filter on id",
			abbr: "div#page|c",
			want: "<div id=\"page\"></div>\n<!-- /#page -->",
		},
		{
			name: "comment filter on class",
			abbr: "div.content|c",
			want: "<div class=\"content\"></div>\n<!-- /.content -->",
		},
		{
			name: "comment filter on id and class",
			abbr: "div#header.main|c",
			want: "<div id=\"header\" class=\"main\"></div>\n<!-- /#header.main -->",
		},
		{
			name: "comment filter nested skips plain tags",
			abbr: "div#page>div.logo+ul#nav>li*2|c",
			want: "<div id=\"page\">\n\t<div class=\"logo\"></div>\n\t<!-- /.logo -->\n\t<ul id=\"nav\">\n\t\t<li></li>\n\t\t<li></li>\n\t</ul>\n\t<!-- /#nav -->\n</div>\n<!-- /#page -->",
		},
		{
			name: "bem basic element and modifier",
			abbr: "form.search-form._wide>input.-query-string+input:s.-btn_large|bem",
			want: "<form action=\"\" class=\"search-form search-form_wide\">\n\t<input type=\"text\" class=\"search-form__query-string\">\n\t<input type=\"submit\" value=\"\" class=\"search-form__btn search-form__btn_large\">\n</form>",
		},
		{
			name: "bem nested blocks and climb-up prefix",
			abbr: ".b1>.b2_m1>.-e1+.--e2_m2|bem",
			want: "<div class=\"b1\">\n\t<div class=\"b2 b2_m1\">\n\t\t<div class=\"b2__e1\"></div>\n\t\t<div class=\"b1__e2 b1__e2_m2\"></div>\n\t</div>\n</div>",
		},
		{
			name: "bem with multiplier",
			abbr: "ul.nav>li.-item*2|bem",
			want: "<ul class=\"nav\">\n\t<li class=\"nav__item\"></li>\n\t<li class=\"nav__item\"></li>\n</ul>",
		},
		{
			name: "escape filter",
			abbr: "div>p|e",
			want: "&lt;div&gt;\n\t&lt;p&gt;&lt;/p&gt;\n&lt;/div&gt;",
		},
		{
			name: "chained bem and comment filters",
			abbr: "div.card>div.-body|bem|c",
			want: "<div class=\"card\">\n\t<div class=\"card__body\"></div>\n\t<!-- /.card__body -->\n</div>\n<!-- /.card -->",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := stripTabstops(e.expandHTML(tt.abbr, false))
			if got != tt.want {
				t.Errorf("expandHTML(%q)\ngot:\n%s\nwant:\n%s", tt.abbr, got, tt.want)
			}
		})
	}
}
