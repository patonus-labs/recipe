package grouping

import "testing"

func BenchmarkScoreSentenceSimilarity(b *testing.B) {
	first := "1 1/2 cups all-purpose flour"
	second := "1 1/2 cup all purpose flour"
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_ = ScoreSentenceSimilarity(first, second)
	}
}

func BenchmarkGroupIngredients(b *testing.B) {
	html := []byte(`<html><body><div class="wprm-recipe-ingredients"><h4>Dough</h4><ul><li class="wprm-recipe-ingredient">1 cup flour</li><li class="wprm-recipe-ingredient">2 eggs</li></ul></div></body></html>`)
	ingredients := []string{"1 cup flour", "2 eggs"}
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if _, err := WithSelectors(ingredients, html, "", ""); err != nil {
			b.Fatal(err)
		}
	}
}
