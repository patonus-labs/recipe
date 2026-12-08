package sites

import (
	"reflect"
	"testing"

	"github.com/patonus-labs/recipe/internal/grouping"
)

func ottolenghiBooksTestField(t *testing.T, ctx *Context, field string) any {
	t.Helper()
	fn := ottolenghiBooksScraper.Fields[field]
	if fn == nil {
		t.Fatalf("ottolenghi books field %q is not implemented", field)
	}
	value, handled, err := fn(ctx)
	if err != nil {
		t.Fatalf("ottolenghi books field %q: %v", field, err)
	}
	if !handled {
		t.Fatalf("ottolenghi books field %q was not handled", field)
	}
	return value
}

func TestOttolenghiBooksYieldsReplacesNumberWords(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<span itemprop="recipeYield">Serves eight to ten </span>
	</body></html>`)
	if got := ottolenghiBooksTestField(t, ctx, "yields"); got != "10 servings" {
		t.Fatalf("yields = %v, want 10 servings", got)
	}

	singular := testContext(t, `<html><body>
	<span itemprop="recipeYield">Serves one</span>
	</body></html>`)
	if got := ottolenghiBooksTestField(t, singular, "yields"); got != "1 serving" {
		t.Fatalf("singular yields = %v, want 1 serving", got)
	}
}

func TestOttolenghiBooksIngredientGroupsStayInsideAside(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<div class="recipe__aside">
		<ul><li>200g rhubarb</li><li>90g caster sugar</li></ul>
		<h3>Custard</h3>
		<ul><li>2 eggs</li></ul>
	</div>
	<div class="outside">
		<h3>Notes</h3>
		<ul><li>not an ingredient</li></ul>
	</div>
	</body></html>`)
	ctx.Ingredients = []string{"200g rhubarb", "90g caster sugar", "2 eggs"}
	want := []grouping.Group{
		{Ingredients: []string{"200g rhubarb", "90g caster sugar"}},
		{Purpose: "Custard", Ingredients: []string{"2 eggs"}},
	}
	if got := ottolenghiBooksTestField(t, ctx, "ingredient_groups"); !reflect.DeepEqual(got, want) {
		t.Fatalf("groups = %#v, want %#v", got, want)
	}
}

func TestOttolenghiBooksIngredientsRemoveDashSeparator(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<div class="recipe__aside">
		<ul><li>300g - dried chickpeas</li><li> salt and black pepper </li></ul>
	</div>
	</body></html>`)
	want := []string{"300g dried chickpeas", "salt and black pepper"}
	if got := ottolenghiBooksTestField(t, ctx, "ingredients"); !reflect.DeepEqual(got, want) {
		t.Fatalf("ingredients = %#v, want %#v", got, want)
	}
}

func TestOttolenghiBooksMetadataFields(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<h1>  Vanilla custard  </h1>
	<span class="recipe-meta">Pudding</span>
	<div class="recipe__types">
		<a href="/simple/gluten-free">Gluten-free</a>
		<a href="/sweet/nut-free">Nut-free</a>
		<a href="/recipes/spices">Spices</a>
	</div>
	<div class="simple-icon">Simple 10 ingredients or less</div>
	<div class="recipe"><p> First paragraph </p><p>Second paragraph</p></div>
	<div class="recipe-list"><ol><li>Step one</li><li>Step two</li></ol></div>
	</body></html>`)

	if got := ottolenghiBooksTestField(t, ctx, "title"); got != "Vanilla custard" {
		t.Fatalf("title = %v", got)
	}
	if got := ottolenghiBooksTestField(t, ctx, "category"); got != "Pudding" {
		t.Fatalf("category = %v", got)
	}
	wantDiets := []string{"gluten-free", "nut-free"}
	if got := ottolenghiBooksTestField(t, ctx, "dietary_restrictions"); !reflect.DeepEqual(got, wantDiets) {
		t.Fatalf("diets = %#v, want %#v", got, wantDiets)
	}
	wantKeywords := []string{"10 ingredients or less", "Spices"}
	if got := ottolenghiBooksTestField(t, ctx, "keywords"); !reflect.DeepEqual(got, wantKeywords) {
		t.Fatalf("keywords = %#v, want %#v", got, wantKeywords)
	}
	if got := ottolenghiBooksTestField(t, ctx, "description"); got != "First paragraph\nSecond paragraph" {
		t.Fatalf("description = %q", got)
	}
	if got := ottolenghiBooksTestField(t, ctx, "instructions"); got != "Step one\nStep two" {
		t.Fatalf("instructions = %q", got)
	}
	if got := ottolenghiBooksTestField(t, ctx, "author"); got != "Ottolenghi" {
		t.Fatalf("author = %v", got)
	}
}
