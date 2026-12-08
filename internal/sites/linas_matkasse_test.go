package sites

import (
	"reflect"
	"testing"

	"github.com/patonus-labs/recipe/internal/grouping"
	"github.com/patonus-labs/recipe/internal/opengraph"
)

func TestLinasMatkasseGroupsFromNextData(t *testing.T) {
	next := `{"props":{"pageProps":{"initialState":{"api":{"queries":{"recipeAndSteps(1)":{"data":{"recipeAndSteps":{"instructions":{"portions":[{"size":"2","ingredientSections":[{"sectionTitle":"A","ingredients":[{},{}]}]},{"size":"4","ingredientSections":[{"sectionTitle":"A","ingredients":[{},{}]},{"sectionTitle":null,"ingredients":[{},{},{}]}]}]}}}}}}}}}}`
	ctx := shard4Context(t, linasMatkasseHTML(next))

	groups := shard4Field(t, linasMatkasseScraper, "ingredient_groups", ctx)
	want := []grouping.Group{
		{Ingredients: []string{"1", "2"}, Purpose: "A"},
		{Ingredients: []string{"3", "4", "5"}},
	}
	if !reflect.DeepEqual(groups, want) {
		t.Fatalf("groups = %#v, want %#v", groups, want)
	}
}

func TestLinasMatkasseGroupsFallBackOnSectionMismatch(t *testing.T) {
	next := `{"props":{"pageProps":{"initialState":{"api":{"queries":{"recipeAndSteps(1)":{"data":{"recipeAndSteps":{"instructions":{"portions":[{"size":"4","ingredientSections":[{"sectionTitle":"A","ingredients":[{},{}]}]}]}}}}}}}}}}`
	ctx := shard4Context(t, linasMatkasseHTML(next))

	groups := shard4Field(t, linasMatkasseScraper, "ingredient_groups", ctx)
	want := []grouping.Group{{Ingredients: []string{"1", "2", "3", "4", "5"}}}
	if !reflect.DeepEqual(groups, want) {
		t.Fatalf("groups = %#v, want %#v", groups, want)
	}
}

func linasMatkasseHTML(next string) string {
	return `<!doctype html><html><head><script type="application/ld+json">
{"@context":"https://schema.org","@type":"Recipe","name":"Test","recipeYield":"4 portioner","recipeIngredient":["1","2","3","4","5"]}
</script></head><body><script id="__NEXT_DATA__" type="application/json">` + next + `</script></body></html>`
}

func TestLinasMatkasseAuthorFallsBackToOpenGraph(t *testing.T) {
	html := `<!doctype html><html><head>
<meta property="og:site_name" content="Linas Matkasse">
<script type="application/ld+json">
{"@context":"https://schema.org","@type":"Recipe","name":"Test","recipeIngredient":["1"],"recipeInstructions":["do it"]}
</script></head></html>`
	ctx := shard4Context(t, html)
	og, err := opengraph.Parse([]byte(html), "https://linasmatkasse.se/recipe")
	if err != nil {
		t.Fatal(err)
	}
	ctx.OpenGraph = og
	author := shard4Field(t, linasMatkasseScraper, "author", ctx)
	if author != "Linas Matkasse" {
		t.Fatalf("author = %v", author)
	}
}
