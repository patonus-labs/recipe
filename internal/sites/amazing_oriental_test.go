package sites

import (
	"reflect"
	"testing"
)

func TestAmazingOrientalFields(t *testing.T) {
	ctx := testContext(t, `<html><body>
		<h1>Crunchy <b>Wings</b></h1>
		<div class="recipe-info">
			<ul><li class="meal-type">Hoofdgerecht</li><li class="meal-type">Bijgerecht</li></ul>
		</div>
		<div class="sidebar"><span class="category">Chinese keuken</span></div>
		<dl class="prepare-time"><dd>20 minuten</dd><dd>30 minuten</dd></dl>
		<ul class="person-amount"><li class="person-amount">4</li></ul>
	</body></html>`)
	if got := p6s4Field(t, amazingOrientalScraper, "title", ctx); got != "Crunchy Wings" {
		t.Fatalf("title = %q", got)
	}
	if got := p6s4Field(t, amazingOrientalScraper, "category", ctx); got != "Hoofdgerecht" {
		t.Fatalf("category = %q", got)
	}
	if got := p6s4Field(t, amazingOrientalScraper, "cuisine", ctx); got != "Chinese keuken" {
		t.Fatalf("cuisine = %q", got)
	}
	if got := p6s4Field(t, amazingOrientalScraper, "total_time", ctx); got != 20 {
		t.Fatalf("total_time = %#v", got)
	}
	if got := p6s4Field(t, amazingOrientalScraper, "yields", ctx); got != "4 servings" {
		t.Fatalf("yields = %q", got)
	}
}

func TestAmazingOrientalIngredientsAndInstructions(t *testing.T) {
	ctx := testContext(t, `<html><body>
		<div class="sidebar"><div class="ingredients-wrap"><ul>
			<li>20 <a href="/vlees"><b>kippenvleugels </b></a></li>
			<li>
				½ tl <span>zout</span>
			</li>
			<li>Airfryer</li>
		</ul></div></div>
		<div class="main-wrap"><ul>
			<li> 1 Mix. </li>
			<li>2 Bake.</li>
		</ul></div>
	</body></html>`)
	ingredients := p6s4Field(t, amazingOrientalScraper, "ingredients", ctx)
	want := []string{"20 kippenvleugels", "½ tl zout", "Airfryer"}
	if !reflect.DeepEqual(ingredients, want) {
		t.Fatalf("ingredients = %#v, want %#v", ingredients, want)
	}
	if got := p6s4Field(t, amazingOrientalScraper, "instructions", ctx); got != " 1 Mix. \n2 Bake." {
		t.Fatalf("instructions = %q", got)
	}
}
