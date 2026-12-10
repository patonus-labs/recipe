package dom

import (
	"strings"
	"testing"
)

func benchmarkPage() []byte {
	return []byte(`<!doctype html><html><head><style>` + strings.Repeat(".x{color:red}", 2000) + `</style></head><body>` + strings.Repeat("<!-- comment --><p class='x'>Hello</p>", 1000) + `</body></html>`)
}

func BenchmarkParseFiltered(b *testing.B) {
	html := benchmarkPage()
	b.SetBytes(int64(len(html)))
	b.ReportAllocs()
	for b.Loop() {
		if _, err := ParseFiltered(html); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkParse(b *testing.B) {
	html := benchmarkPage()
	b.SetBytes(int64(len(html)))
	b.ReportAllocs()
	for b.Loop() {
		if _, err := Parse(html); err != nil {
			b.Fatal(err)
		}
	}
}
