//nolint:misspell // fixture vocabulary
package sites

import (
	"reflect"
	"testing"
)

func TestKookJijFields(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<div class="row">
		<strong>Keuken:</strong>
		<meta itemprop="recipeCuisine" content="Nederland"/>
		<a href="/keuken/europese" itemprop="recipeCuisine">Europese</a>
	</div>
	<ol class="categories">
		<li itemprop="recipeCategory"><span>&gt;</span> <a href="/hoofdgerechten">Hoofdgerechten</a> - <a href="/ovenschotels">Ovenschotels</a></li>
	</ol>
	<div class="checkbox">
		<span itemprop="ingredients">
		2 <span title="Koolrabi"><u><a href="#koolrabi">koolrabi</a></u> </span>
		</span>
	</div>
	<div class="checkbox">
		<span itemprop="ingredients">200 ml (kook)room</span>
	</div>
	<div class="recipe-accessoires">
		<div class="checkbox"><label><input type="checkbox"/>ovenschaal</label></div>
		<div class="checkbox"><label><input type="checkbox"/>mes</label></div>
	</div>
	</body></html>`)

	if got := p5Shard4Field(t, kookJijScraper, "category", ctx); got != "Hoofdgerechten, Ovenschotels" {
		t.Fatalf("category = %v", got)
	}
	if got := p5Shard4Field(t, kookJijScraper, "cuisine", ctx); got != "Europese" {
		t.Fatalf("cuisine = %v", got)
	}
	wantIngredients := []string{"2 koolrabi", "200 ml (kook)room"}
	if got := p5Shard4Field(t, kookJijScraper, "ingredients", ctx); !reflect.DeepEqual(got, wantIngredients) {
		t.Fatalf("ingredients = %#v", got)
	}
	wantEquipment := []string{"ovenschaal", "mes"}
	if got := p5Shard4Field(t, kookJijScraper, "equipment", ctx); !reflect.DeepEqual(got, wantEquipment) {
		t.Fatalf("equipment = %#v", got)
	}
}

func TestKookJijMissingCuisine(t *testing.T) {
	ctx := testContext(t, `<html><body><div class="row"><span>Geen</span></div></body></html>`)
	if got := p5Shard4Field(t, kookJijScraper, "cuisine", ctx); got != nil {
		t.Fatalf("cuisine = %#v, want nil", got)
	}
	if got := p5Shard4Field(t, kookJijScraper, "equipment", ctx); !reflect.DeepEqual(got, []string{}) {
		t.Fatalf("equipment = %#v, want empty list", got)
	}
}
