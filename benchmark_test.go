package recipe

import (
	"strings"
	"testing"
)

func benchmarkHTML() []byte {
	filler := strings.Repeat("<p>Filler paragraph for a realistic page size.</p>", 800)
	return []byte(`<!doctype html><html lang="en"><head>
<meta property="og:title" content="Benchmark Recipe">
<meta property="og:description" content="A benchmark recipe.">
<meta property="og:image" content="https://benchmark.example/image.jpg">
<meta property="og:image:width" content="1200">
<meta property="og:image:height" content="800">
<script type="application/ld+json">{"@context":"https://schema.org","@type":"Recipe","name":"Benchmark Recipe","author":{"@type":"Person","name":"Bench"},"recipeIngredient":["1 cup flour","2 eggs","1 tsp salt","1 cup milk","2 tbsp butter","1 onion","2 cloves garlic","1 can tomatoes","1 tsp oregano","1 lb pasta"],"recipeInstructions":"Mix everything.\nCook until done.","recipeYield":"4 servings","prepTime":"PT10M","cookTime":"PT20M","totalTime":"PT30M","image":["https://benchmark.example/image.jpg"]}</script>
</head><body><h1>Benchmark Recipe</h1><div class="wprm-recipe-ingredients"><ul><li class="wprm-recipe-ingredient">1 cup flour</li><li class="wprm-recipe-ingredient">2 eggs</li></ul></div><div class="wprm-recipe-notes"><p>Serve warm.</p></div>` + filler + `</body></html>`)
}

func BenchmarkScrape(b *testing.B) {
	html := benchmarkHTML()
	b.SetBytes(int64(len(html)))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := Scrape(html, "https://benchmark.example/recipe", WithSupportedOnly(false), WithBestImage(true)); err != nil {
			b.Fatal(err)
		}
	}
}
