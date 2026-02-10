package gommet

import (
	"testing"
)

var testCases = []string{
	"div.container>ul>li*3",
	"div#header+div.content+div#footer",
	"ul>li.item$*5",
	"table>tr*3>td*4",
	"div.wrapper>header+main>section*3+footer",
	"!",
	"a:link",
	"form:post>input:text+input:submit",
}

func BenchmarkGommetExpansion(b *testing.B) {
	exp := NewExpander()
	for _, tc := range testCases {
		b.Run(tc, func(b *testing.B) {
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				ExpandForTest(exp, tc, "html")
			}
		})
	}
}
