package sites

import (
	"reflect"
	"testing"

	"github.com/patonus-labs/recipe/internal/grouping"
)

func TestSaboresAjinomotoFields(t *testing.T) {
	ctx := testContext(t, `<html><head><script type="application/ld+json">
	{"@context":"https://schema.org","@type":"Recipe","name":"CREPIOCA COM BRÓCOLIS E FRANGO",
	 "recipeIngredient":[],"recipeInstructions":[]}
	</script></head><body>
	<ul class="bread_crumb">
		<li><a href="/receitas">Receitas</a></li>
		<li><a href="/receitas?tipo=1">Ovos</a></li>
	</ul>
	<div class="ingredients">
		<p>Recheio</p>
		<ul><li>3 filés de peito de frango</li><li>1 tomate picado</li></ul>
	</div>
	<div class="steps"><ol>
		<li>Refogue o frango &amp; reserve.</li>
		<li>Monte a crepioca.</li>
	</ol></div>
	</body></html>`)

	if got := p5Shard4Field(t, saboresAjinomotoScraper, "site_name", ctx); got != "Sabores Ajinomoto" {
		t.Fatalf("site_name = %v", got)
	}
	if got := p5Shard4Field(t, saboresAjinomotoScraper, "title", ctx); got != "Crepioca com brócolis e frango" {
		t.Fatalf("title = %v", got)
	}
	if got := p5Shard4Field(t, saboresAjinomotoScraper, "category", ctx); got != "Ovos" {
		t.Fatalf("category = %v", got)
	}
	wantIngredients := []string{"3 filés de peito de frango", "1 tomate picado"}
	ingredients := p5Shard4Field(t, saboresAjinomotoScraper, "ingredients", ctx)
	if !reflect.DeepEqual(ingredients, wantIngredients) {
		t.Fatalf("ingredients = %#v", ingredients)
	}
	ctx.Ingredients = wantIngredients

	if got := p5Shard4Field(t, saboresAjinomotoScraper, "instructions", ctx); got != "Refogue o frango & reserve.\nMonte a crepioca." {
		t.Fatalf("instructions = %v", got)
	}
	groups := p5Shard4Field(t, saboresAjinomotoScraper, "ingredient_groups", ctx)
	wantGroups := []grouping.Group{{Ingredients: wantIngredients, Purpose: "Recheio"}}
	if !reflect.DeepEqual(groups, wantGroups) {
		t.Fatalf("groups = %#v, want %#v", groups, wantGroups)
	}
}

func TestSaboresAjinomotoMissingBreadcrumbItem(t *testing.T) {
	ctx := testContext(t, `<html><body><ul class="bread_crumb"><li>Receitas</li></ul></body></html>`)
	if got := p5Shard4Field(t, saboresAjinomotoScraper, "category", ctx); got != "" {
		t.Fatalf("category = %v", got)
	}
}

func TestSaboresAjinomotoCapitalize(t *testing.T) {
	if got := saboresAjinomotoCapitalize("PURÊ DE BATATA COM FRANGO"); got != "Purê de batata com frango" {
		t.Fatalf("capitalize = %q", got)
	}
}
