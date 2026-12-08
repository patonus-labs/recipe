package sites

import (
	"reflect"
	"testing"

	"github.com/patonus-labs/recipe/internal/grouping"
)

func TestStreetKitchenIngredientsAndGroups(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<div class="w-full rounded-b-md border p-6"><div class="grid grid-cols-1">
		<div><h5 class="mb-2 text-lg font-bold">A csoporthoz</h5><div>
			<div class="my-2 flex items-center gap-2 text-lg"><input type="checkbox"/><div class="flex items-center gap-2"><div>1<!-- --> db</div><div class="font-bold">patisszon</div><div>(<!-- -->1 kg/db<!-- -->)</div></div></div>
		</div></div>
		<div><h5 class="mb-2 text-lg font-bold"></h5><div>
			<div class="my-2 flex items-center gap-2 text-lg"><input type="checkbox"/><div class="flex items-center gap-2"><div>2<!-- --> ek</div><div class="font-bold">só</div></div></div>
		</div></div>
	</div></div>
	</body></html>`)

	value, handled, err := streetKitchenScraper.Fields["ingredients"](ctx)
	if err != nil || !handled {
		t.Fatalf("ingredients: handled=%v err=%v", handled, err)
	}
	wantIngredients := []string{"1 db patisszon (1 kg/db)", "2 ek só"}
	if !reflect.DeepEqual(value, wantIngredients) {
		t.Fatalf("ingredients = %#v, want %#v", value, wantIngredients)
	}

	ctx.Ingredients = wantIngredients
	value, handled, err = streetKitchenScraper.Fields["ingredient_groups"](ctx)
	if err != nil || !handled {
		t.Fatalf("ingredient_groups: handled=%v err=%v", handled, err)
	}
	wantGroups := []grouping.Group{
		{Ingredients: []string{"1 db patisszon (1 kg/db)"}, Purpose: "A csoporthoz"},
		{Ingredients: []string{"2 ek só"}},
	}
	if !reflect.DeepEqual(value, wantGroups) {
		t.Fatalf("ingredient_groups = %#v, want %#v", value, wantGroups)
	}
}

func TestStreetKitchenGroupsFallback(t *testing.T) {
	ctx := testContext(t, `<html><body><p>No ingredient blocks.</p></body></html>`)
	ctx.Ingredients = []string{"1 egg", "2 cups flour"}

	value, handled, err := streetKitchenScraper.Fields["ingredient_groups"](ctx)
	if err != nil || !handled {
		t.Fatalf("ingredient_groups: handled=%v err=%v", handled, err)
	}
	want := []grouping.Group{{Ingredients: []string{"1 egg", "2 cups flour"}}}
	if !reflect.DeepEqual(value, want) {
		t.Fatalf("ingredient_groups = %#v, want %#v", value, want)
	}
}

func TestStreetKitchenInstructions(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<article class="recipe-article recipe-preparation">
		<h2>Title</h2><figure><img src="/x.jpg"></figure>
		<ul><li>Elkészítési idő: 10 perc</li><li>Sütési idő: 20 perc</li></ul>
		<p>Mix well.</p>
		<ol><li>Bake.</li><li><p>Cool.</p></li></ol>
		<span>Serve.</span>
		<ul><li>Other</li></ul>
		<p>Ignored.</p>
	</article>
	</body></html>`)

	value, handled, err := streetKitchenScraper.Fields["instructions"](ctx)
	if err != nil || !handled {
		t.Fatalf("instructions: handled=%v err=%v", handled, err)
	}
	want := "Mix well.\nBake.\nCool.\nServe."
	if value != want {
		t.Fatalf("instructions = %#v, want %#v", value, want)
	}

	broken := testContext(t, `<html><body><article class="recipe-article"><p>One.</p><div>Stop.</div><p>Ignored.</p></article></body></html>`)
	value, _, _ = streetKitchenScraper.Fields["instructions"](broken)
	if value != "One." {
		t.Fatalf("instructions with unexpected child = %#v", value)
	}
}

func TestStreetKitchenTotalTime(t *testing.T) {
	schemaHTML := `<html><head><script type="application/ld+json">
	{"@context":"https://schema.org","@type":"Recipe","name":"x","totalTime":"PT45M"}
	</script></head><body><p>Elkészítési idő: 99 perc</p></body></html>`
	ctx := testContext(t, schemaHTML)
	value, handled, err := streetKitchenScraper.Fields["total_time"](ctx)
	if err != nil || !handled || value != 45 {
		t.Fatalf("schema total_time = %#v handled=%v err=%v", value, handled, err)
	}

	fallbackHTML := `<html><head><script type="application/ld+json">
	{"@context":"https://schema.org","@type":"Recipe","name":"x","totalTime":null,"prepTime":null,"cookTime":null}
	</script></head><body><p>Elkészítési idő: 25-30 perc</p></body></html>`
	ctx = testContext(t, fallbackHTML)
	value, handled, err = streetKitchenScraper.Fields["total_time"](ctx)
	if err != nil || !handled || value != 30 {
		t.Fatalf("fallback total_time = %#v handled=%v err=%v", value, handled, err)
	}

	ctx = testContext(t, `<html><body><p>No time here.</p></body></html>`)
	value, handled, err = streetKitchenScraper.Fields["total_time"](ctx)
	if err != nil || !handled || value != nil {
		t.Fatalf("missing total_time = %#v handled=%v err=%v", value, handled, err)
	}
}
