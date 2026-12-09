package normalize

import "testing"

func BenchmarkStringClean(b *testing.B) {
	value := "1 1/2 cups all-purpose flour, sifted"
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_ = String(value)
	}
}

func BenchmarkStringHTML(b *testing.B) {
	value := "  <p>1 &frac12; cups <strong>flour</strong></p>\n"
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_ = String(value)
	}
}
