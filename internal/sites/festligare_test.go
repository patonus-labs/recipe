package sites

import (
	"reflect"
	"testing"
)

func festligareField(t *testing.T, field string, ctx *Context) (any, bool) {
	t.Helper()
	fn := festligareScraper.Fields[field]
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
	return value, handled
}

func TestFestligarePrefersSchema(t *testing.T) {
	ctx := testContext(t, `<html><head><script type="application/ld+json">
{"@context":"https://schema.org","@type":"Recipe","name":"Pasta",
 "recipeCategory":"Pasta","keywords":"Pasta, Vegetariskt","recipeYield":"4 servings",
 "recipeIngredient":["1 aubergine"],
 "recipeInstructions":[{"@type":"HowToStep","text":"Cook the pasta."}],
 "aggregateRating":{"@type":"AggregateRating","ratingValue":"4.5","ratingCount":"10"}}
</script></head><body>
<div itemtype="https://schema.org/BreadcrumbList"><span itemtype="https://schema.org/ListItem">Wrong</span><span itemtype="https://schema.org/ListItem">Breadcrumb</span></div>
</body></html>`)
	if got, _ := festligareField(t, "category", ctx); got != "Pasta" {
		t.Fatalf("category = %#v", got)
	}
	if got, _ := festligareField(t, "keywords", ctx); !reflect.DeepEqual(got, []string{"Pasta", "Vegetariskt"}) {
		t.Fatalf("keywords = %#v", got)
	}
	if got, _ := festligareField(t, "yields", ctx); got != "4 servings" {
		t.Fatalf("yields = %#v", got)
	}
	if got, _ := festligareField(t, "ingredients", ctx); !reflect.DeepEqual(got, []string{"1 aubergine"}) {
		t.Fatalf("ingredients = %#v", got)
	}
	if got, _ := festligareField(t, "instructions", ctx); got != "Cook the pasta." {
		t.Fatalf("instructions = %#v", got)
	}
	if got, _ := festligareField(t, "ratings", ctx); got != 4.5 {
		t.Fatalf("ratings = %#v", got)
	}
	if got, _ := festligareField(t, "ratings_count", ctx); got != 10 {
		t.Fatalf("ratings_count = %#v", got)
	}
}

func TestFestligareDOMFallbacks(t *testing.T) {
	ctx := testContext(t, `<html><body>
<div itemtype="https://schema.org/BreadcrumbList">
	<span itemtype="https://schema.org/ListItem">Hem</span>
	<span itemtype="https://schema.org/ListItem">Bakverk</span>
	<span itemtype="https://schema.org/ListItem">Receptet</span>
</div>
<div class="ArticleContent-categories">
	<a class="ArticleContent-categoryItem"> Bakverk </a>
	<a class="ArticleContent-categoryItem">Sallad</a>
</div>
<div class="Hero-detailsItem"><span class="Hero-detailsItemTitle">Antal</span><span class="Hero-detailsItemValue">4</span></div>
<div class="Recipe-ingredientsContent">
	<span itemprop="recipeIngredient"> 1 romansallad </span>
	<span itemprop="recipeIngredient">150 g vindruvor</span>
</div>
<div itemprop="recipeInstructions">
	<div itemtype="http://schema.org/HowToStep"> Skär upp salladen. </div>
	<div itemtype="http://schema.org/HowToStep">Blanda.</div>
</div>
<span itemprop="ratingValue" content="4.25"></span>
<span itemprop="reviewCount" content="8.9"></span>
</body></html>`)
	if got, _ := festligareField(t, "category", ctx); got != "Bakverk" {
		t.Fatalf("category = %#v", got)
	}
	if got, _ := festligareField(t, "keywords", ctx); !reflect.DeepEqual(got, []string{"Bakverk", "Sallad"}) {
		t.Fatalf("keywords = %#v", got)
	}
	if got, _ := festligareField(t, "yields", ctx); got != "4 servings" {
		t.Fatalf("yields = %#v", got)
	}
	if got, _ := festligareField(t, "ingredients", ctx); !reflect.DeepEqual(got, []string{"1 romansallad", "150 g vindruvor"}) {
		t.Fatalf("ingredients = %#v", got)
	}
	if got, _ := festligareField(t, "instructions", ctx); got != "Skär upp salladen.\nBlanda." {
		t.Fatalf("instructions = %#v", got)
	}
	if got, _ := festligareField(t, "ratings", ctx); got != 4.25 {
		t.Fatalf("ratings = %#v", got)
	}
	if got, _ := festligareField(t, "ratings_count", ctx); got != 8 {
		t.Fatalf("ratings_count = %#v", got)
	}
}
