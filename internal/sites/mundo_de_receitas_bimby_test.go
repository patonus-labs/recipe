package sites

import (
	"testing"

	"github.com/patonus-labs/recipe/internal/grouping"
)

func TestMundoDeReceitasBimbyFields(t *testing.T) {
	ctx := testContext(t, `<html><head>
	<meta property="og:locale" content="pt_PT">
	<script type="application/ld+json">
		{"@context":"https://schema.org","@type":"Recipe","name":"Empadão",
		 "recipeIngredient":["150 g cebola","400 g carne picada","1000 g batata","350 g leite"]}
	</script></head><body>
	<span class="recipe-author"><img src="avatar.png"><a href="/user/18"> Equipa   Bimby </a></span>
	<p class="h5 padding-bottom-5 padding-top-5">Recheio</p>
	<ul><li itemprop="recipeIngredient">150 g cebola</li><li itemprop="recipeIngredient">400 g carne picada</li></ul>
	<p class="h5 padding-bottom-5 padding-top-5">Puré</p>
	<ul><li itemprop="recipeIngredient">1000 g batata</li><li itemprop="recipeIngredient">350 g leite</li></ul>
	</body></html>`)

	value, handled, err := mundoDeReceitasBimbyScraper.Fields["author"](ctx)
	if err != nil || !handled {
		t.Fatalf("author: handled=%v err=%v", handled, err)
	}
	if value != "Equipa Bimby" {
		t.Fatalf("author = %#v", value)
	}

	value, _, err = mundoDeReceitasBimbyScraper.Fields["language"](ctx)
	if err != nil {
		t.Fatal(err)
	}
	if value != "pt_PT" {
		t.Fatalf("language = %#v", value)
	}

	value, _, err = mundoDeReceitasBimbyScraper.Fields["site_name"](ctx)
	if err != nil {
		t.Fatal(err)
	}
	if value != "Mundo de Receitas Bimby" {
		t.Fatalf("site_name = %#v", value)
	}

	value, _, err = mundoDeReceitasBimbyScraper.Fields["ingredient_groups"](ctx)
	if err != nil {
		t.Fatal(err)
	}
	groups := value.([]grouping.Group)
	if len(groups) != 2 || groups[0].Purpose != "Recheio" || groups[1].Purpose != "Puré" {
		t.Fatalf("ingredient_groups = %#v", groups)
	}
	if len(groups[1].Ingredients) != 2 || groups[1].Ingredients[0] != "1000 g batata" {
		t.Fatalf("second group ingredients = %#v", groups[1].Ingredients)
	}
}
