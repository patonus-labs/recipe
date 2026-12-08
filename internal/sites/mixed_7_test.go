package sites

import (
	"reflect"
	"testing"

	"github.com/patonus-labs/recipe/internal/opengraph"
)

func shard7HTML(body, schemaJSON string) string {
	if schemaJSON == "" {
		return "<html><body>" + body + "</body></html>"
	}
	return `<html><head><script type="application/ld+json">` + schemaJSON + `</script></head><body>` + body + `</body></html>`
}

func shard7Field(t *testing.T, scraper *Scraper, field string, ctx *Context) any {
	t.Helper()
	fn := scraper.Fields[field]
	if fn == nil {
		t.Fatalf("missing field %q", field)
	}
	value, handled, err := fn(ctx)
	if err != nil {
		t.Fatalf("field %q: %v", field, err)
	}
	if !handled {
		t.Fatalf("field %q was not handled", field)
	}
	return value
}

func TestShard7AldiNord(t *testing.T) {
	schema := `{"@context":"https://schema.org","@type":"Recipe","name":"x","recipeInstructions":"a\r\n b\u00a0c\r\n "}`
	ctx := testContext(t, shard7HTML("", schema))
	if got := shard7Field(t, aldiNordScraper, "author", ctx); got != "ALDI" {
		t.Fatalf("author = %#v", got)
	}
	if got := shard7Field(t, aldiNordScraper, "site_name", ctx); got != "ALDI" {
		t.Fatalf("site_name = %#v", got)
	}
	if got := shard7Field(t, aldiNordScraper, "instructions", ctx); got != "a\nb c\n" {
		t.Fatalf("instructions = %q", got)
	}

	schema = `{"@context":"https://schema.org","@type":"Recipe","name":"x","author":{"@type":"Person","name":"ALDI Kitchen"},"recipeInstructions":""}`
	ctx = testContext(t, shard7HTML("", schema))
	if got := shard7Field(t, aldiNordScraper, "author", ctx); got != "ALDI Kitchen" {
		t.Fatalf("schema author = %#v", got)
	}
}

func TestShard7CookingCircle(t *testing.T) {
	body := `<div class="recipe-author"><span class="text-uppercase"> Charlotte   Roberts </span></div>
<div class="single-ingredients__group" data-unit="metric">
<div class="single-ingredients__item"><ul class="single-ingredients__list">
<li>125ml

non dairy milk</li>
<li>1 tsp

apple cider vinegar</li>
</ul></div>
<div class="single-ingredients__item"><ul class="single-ingredients__list"><li>ignored</li></ul></div>
</div>
<ul class="single-method__method">
<li>
Step 1
Preheat.</li>
<li>Step 2 Bake.</li>
</ul>`
	ctx := testContext(t, shard7HTML(body, ""))
	if got := shard7Field(t, cookingCircleScraper, "author", ctx); got != "Charlotte Roberts" {
		t.Fatalf("author = %#v", got)
	}
	ingredients := []string{"125ml non dairy milk", "1 tsp apple cider vinegar"}
	if got := shard7Field(t, cookingCircleScraper, "ingredients", ctx); !reflect.DeepEqual(got, ingredients) {
		t.Fatalf("ingredients = %#v", got)
	}
	if got := shard7Field(t, cookingCircleScraper, "instructions", ctx); got != "Step 1 Preheat.\nStep 2 Bake." {
		t.Fatalf("instructions = %q", got)
	}
}

func TestShard7DagelijkseKost(t *testing.T) {
	if got, ok := dagelijkseKostUnescape(`\"caf\u00e9\"`); !ok || got != `"café"` {
		t.Fatalf("unescape = %q, %v", got, ok)
	}
	parsed, ok := dagelijkseKostParseInstructions(map[string]any{
		"10": "ten",
		"2":  "two",
		"1":  "one",
	})
	if !ok || parsed != "one\ntwo\nten" {
		t.Fatalf("parse instructions = %q, %v", parsed, ok)
	}
	if _, ok := dagelijkseKostParseInstructions(map[string]any{"1": "one", "step": "bad"}); ok {
		t.Fatal("non-numeric instruction key was accepted")
	}

	schema := `{"@context":"https://schema.org","@type":"Recipe","@id":"https://example.com/recipe","name":"x","recipeInstructions":[{"@type":"HowToStep","text":"First line"}]}`
	body := `<script>self.__next_f.push([1,"x:[{\"instructions\":{\"0\":\"First line\",\"1\":\"Second line\"}}]"]);</script>`
	ctx := testContext(t, shard7HTML(body, schema))
	ctx.URL = "https://fallback.example/recipe"
	if got := shard7Field(t, dagelijkseKostScraper, "canonical_url", ctx); got != "https://example.com/recipe" {
		t.Fatalf("canonical_url = %#v", got)
	}
	if got := shard7Field(t, dagelijkseKostScraper, "instructions", ctx); got != "First line\nSecond line" {
		t.Fatalf("instructions = %q", got)
	}

	schema = `{"@context":"https://schema.org","@type":"Recipe","name":"x","recipeInstructions":[{"@type":"HowToStep","text":"Different"}]}`
	ctx = testContext(t, shard7HTML(body, schema))
	if got := shard7Field(t, dagelijkseKostScraper, "canonical_url", ctx); got != "" {
		t.Fatalf("canonical fallback = %#v", got)
	}
	if got := shard7Field(t, dagelijkseKostScraper, "instructions", ctx); got != "Different" {
		t.Fatalf("instructions fallback = %q", got)
	}
}

func TestShard7HelloFresh(t *testing.T) {
	body := `<script id="__NEXT_DATA__">{"totalTime":"PT15M","prepTime":"PT35M"}</script>`
	ctx := testContext(t, shard7HTML(body, ""))
	if got := shard7Field(t, helloFreshScraper, "cook_time", ctx); got != 15 {
		t.Fatalf("cook_time = %#v", got)
	}
	if got := shard7Field(t, helloFreshScraper, "prep_time", ctx); got != 35 {
		t.Fatalf("prep_time = %#v", got)
	}
	if got := shard7Field(t, helloFreshScraper, "total_time", ctx); got != 50 {
		t.Fatalf("total_time = %#v", got)
	}

	ctx = testContext(t, shard7HTML("", ""))
	if got := shard7Field(t, helloFreshScraper, "total_time", ctx); got != nil {
		t.Fatalf("missing total_time = %#v", got)
	}
}

func TestShard7KFoods(t *testing.T) {
	schema := `{"@context":"https://schema.org","@type":"Recipe","name":"x","recipeIngredient":["A\nB"],"recipeInstructions":"  First step  \n Second step "}`
	ctx := testContext(t, shard7HTML("", schema))
	if got := shard7Field(t, kFoodsScraper, "ingredients", ctx); !reflect.DeepEqual(got, []string{"A", "B"}) {
		t.Fatalf("ingredients = %#v", got)
	}
	if got := shard7Field(t, kFoodsScraper, "instructions", ctx); got != "First step\nSecond step" {
		t.Fatalf("instructions = %q", got)
	}
	if _, _, err := kFoodsScraper.Fields["language"](ctx); err == nil {
		t.Fatal("language error = nil, want unavailable")
	}
}

func TestShard7Moulinex(t *testing.T) {
	schema := `{"@context":"https://schema.org","@type":"Recipe","name":"x","recipeIngredient":["400g beef","1/2 cup"]}`
	ctx := testContext(t, shard7HTML("", schema))
	want := []string{"400 g beef", "1 /2 cup"}
	if got := shard7Field(t, moulinexScraper, "ingredients", ctx); !reflect.DeepEqual(got, want) {
		t.Fatalf("ingredients = %#v", got)
	}
	if got := shard7Field(t, moulinexScraper, "site_name", ctx); got != "Moulinex" {
		t.Fatalf("site_name = %#v", got)
	}
}

func TestShard7Panelinha(t *testing.T) {
	body := `<main data-item-p-yield="Até 4 porções"><dl><div><dt>Tempo de preparo</dt><dd>Até 1h</dd></div></dl></main>`
	ctx := testContext(t, shard7HTML(body, ""))
	if got := shard7Field(t, panelinhaScraper, "yields", ctx); got != "4 servings" {
		t.Fatalf("yields = %#v", got)
	}
	if got := shard7Field(t, panelinhaScraper, "total_time", ctx); got != 60 {
		t.Fatalf("total_time = %#v", got)
	}

	body = `<main data-item-p-yield="Até 2 porções"><dl><div><dt>Tempo de preparo</dt><dd>Pá-Pum</dd></div></dl></main>`
	ctx = testContext(t, shard7HTML(body, ""))
	if got := shard7Field(t, panelinhaScraper, "yields", ctx); got != "2 servings" {
		t.Fatalf("yields = %#v", got)
	}
	if got := shard7Field(t, panelinhaScraper, "total_time", ctx); got != nil {
		t.Fatalf("invalid total_time = %#v", got)
	}
}

func TestShard7Przepisy(t *testing.T) {
	body := `<div class="person-count">8 os.</div>
<span class="text-bg-white">ziemniaki</span><span class="text-bg-white">1 kilogram</span>
<span class="text-bg-white"> <b>sól</b> </span><span class="text-bg-white">1 szczypta</span>
<span class="text-bg-white">ignored</span>`
	ctx := testContext(t, shard7HTML(body, ""))
	want := []string{"ziemniaki 1 kilogram", "sól 1 szczypta"}
	if got := shard7Field(t, przepisyScraper, "ingredients", ctx); !reflect.DeepEqual(got, want) {
		t.Fatalf("ingredients = %#v", got)
	}
	if got := shard7Field(t, przepisyScraper, "yields", ctx); got != "8 servings" {
		t.Fatalf("yields = %#v", got)
	}
	if got := shard7Field(t, przepisyScraper, "site_name", ctx); got != "Przepisy.pl" {
		t.Fatalf("site_name = %#v", got)
	}
}

func TestShard7SamsungFood(t *testing.T) {
	schema := `{"@context":"https://schema.org","@type":"Recipe","name":"x","recipeIngredient":["- 1 cup flour","2 eggs"],"recipeInstructions":[{"@type":"HowToStep","text":"1. Mix well."},{"@type":"HowToStep","text":"2. Bake."}],"nutrition":{"@type":"NutritionInformation","calories":"2810.37 kcal","proteinContent":"\"35.13 g\"","servingSize":"10","empty":""}}`
	ctx := testContext(t, shard7HTML("", schema))
	if got := shard7Field(t, samsungFoodScraper, "ingredients", ctx); !reflect.DeepEqual(got, []string{"1 cup flour", "2 eggs"}) {
		t.Fatalf("ingredients = %#v", got)
	}
	if got := shard7Field(t, samsungFoodScraper, "instructions", ctx); got != "Mix well.\nBake." {
		t.Fatalf("instructions = %q", got)
	}
	want := map[string]string{"calories": "2810.37", "proteinContent": "35.13 g", "servingSize": "10"}
	if got := shard7Field(t, samsungFoodScraper, "nutrients", ctx); !reflect.DeepEqual(got, want) {
		t.Fatalf("nutrients = %#v", got)
	}
}

func TestShard7ZeitWochenmarkt(t *testing.T) {
	body := `<a rel="author"> Angelika Schwaff </a>
<p class="paragraph article__item">Before the heading.</p>
<div class="recipe-list-collection">
<p class="recipe-list-collection__special-ingredient">Special one</p>
<ol class="recipe-list-collection__list">
<li>1 <a href="/apple">apple</a></li>
<li>2 pears</li>
</ol>
</div>
<h2 class="article__subheading article__subheading--recipe article__item">Title</h2>
<p class="paragraph article__item">First
step</p>
<p class="paragraph article__item">Second step</p>`
	ctx := testContext(t, shard7HTML(body, ""))
	if got := shard7Field(t, zeitWochenmarktScraper, "author", ctx); got != "Angelika Schwaff" {
		t.Fatalf("author = %#v", got)
	}
	want := []string{"Special one", "1 apple", "2 pears"}
	if got := shard7Field(t, zeitWochenmarktScraper, "ingredients", ctx); !reflect.DeepEqual(got, want) {
		t.Fatalf("ingredients = %#v", got)
	}
	if got := shard7Field(t, zeitWochenmarktScraper, "instructions", ctx); got != "First step\nSecond step" {
		t.Fatalf("instructions = %q", got)
	}
}

func TestShard7GesundAktivAndFoodNetwork(t *testing.T) {
	body := `<meta property="og:site_name" content="gesund + aktiv">
<div class="news-recipes-indgredients"><ul><li> 80 g <b>Spinat</b> </li></ul></div>`
	schema := `{"@context":"https://schema.org","@type":"Recipe","name":"x"}`
	ctx := testContext(t, shard7HTML(body, schema))
	og, err := opengraph.Parse([]byte(shard7HTML(body, schema)), "https://gesund-aktiv.com/x")
	if err != nil {
		t.Fatal(err)
	}
	ctx.OpenGraph = og
	if got := shard7Field(t, gesundAktivScraper, "author", ctx); got != "gesund + aktiv" {
		t.Fatalf("GesundAktiv author = %#v", got)
	}
	if got := shard7Field(t, gesundAktivScraper, "ingredients", ctx); !reflect.DeepEqual(got, []string{"80 g Spinat"}) {
		t.Fatalf("GesundAktiv ingredients = %#v", got)
	}

	schema = `{"@context":"https://schema.org","@type":"Recipe","name":"x","author":{"@type":"Person","name":"Food Network UK"},"copyrightNotice":"Recipe courtesy Giada De Laurentiis"}`
	ctx = testContext(t, shard7HTML("", schema))
	if got := shard7Field(t, foodNetworkScraper, "author", ctx); got != "Recipe courtesy Giada De Laurentiis" {
		t.Fatalf("FoodNetwork author = %#v", got)
	}
	if got := shard7Field(t, foodNetworkScraper, "site_name", ctx); got != "Food Network UK" {
		t.Fatalf("FoodNetwork site_name = %#v", got)
	}

	schema = `{"@context":"https://schema.org","@type":"Recipe","name":"x","author":{"@type":"Person","name":"Food Network UK"}}`
	ctx = testContext(t, shard7HTML("", schema))
	if got := shard7Field(t, foodNetworkScraper, "author", ctx); got != "Food Network UK" {
		t.Fatalf("FoodNetwork author fallback = %#v", got)
	}
}
