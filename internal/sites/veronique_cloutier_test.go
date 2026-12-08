package sites

import (
	"testing"

	"github.com/patonus-labs/recipe/internal/grouping"
)

func TestVeroniqueCloutierFields(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<strong>Marilou</strong>
	<h1 class="title -main -page-title">Boeuf braisé</h1>
	<div class="post-excerpt"><p>Description.</p></div>
	<strong>INGRÉDIENTS</strong>
	<p><strong>Boeuf braisé</strong></p>
	<ul><li>30 ml de beurre</li><li>225 g de champignons</li></ul>
	<p>Purée</p>
	<ul><li>6 pommes de terre</li></ul>
	<p><strong>PRÉPARATION</strong></p>
	<p><strong>Boeuf braisé</strong></p>
	<ol><li>Préchauffer le four.</li><li>Ajouter l'eau.</li></ol>
	<p>1. Étape texte</p>
	<p>Purée</p>
	<ol><li>Faire bouillir.</li></ol>
	<div>Fin</div>
	<div><strong>Portions : 4 à 6</strong></div>
	</body></html>`)

	expectP6Shard1Field(t, veroniqueCloutierScraper, ctx, "author", "Marilou")
	expectP6Shard1Field(t, veroniqueCloutierScraper, ctx, "title", "Boeuf braisé")
	expectP6Shard1Field(t, veroniqueCloutierScraper, ctx, "description", "Description.")
	expectP6Shard1Field(t, veroniqueCloutierScraper, ctx, "total_time", nil)
	expectP6Shard1Field(t, veroniqueCloutierScraper, ctx, "yields", "4 servings")
	expectP6Shard1Field(t, veroniqueCloutierScraper, ctx, "ingredients", []string{
		"30 ml de beurre", "225 g de champignons", "6 pommes de terre",
	})
	expectP6Shard1Field(t, veroniqueCloutierScraper, ctx, "ingredient_groups", []grouping.Group{
		{Purpose: "Boeuf braisé", Ingredients: []string{"30 ml de beurre", "225 g de champignons"}},
		{Purpose: "Purée", Ingredients: []string{"6 pommes de terre"}},
	})
	expectP6Shard1Field(t, veroniqueCloutierScraper, ctx, "instructions", "Préchauffer le four.\nAjouter l'eau.\nÉtape texte\nFaire bouillir.")
}

func TestVeroniqueCloutierSingleGroupWithoutHeading(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<strong>INGRÉDIENTS</strong>
	<ul><li>1 taza de harina</li><li>2 huevos</li></ul>
	<p><strong>PRÉPARATION</strong></p>
	<ol><li>Mezclar.</li></ol>
	</body></html>`)

	expectP6Shard1Field(t, veroniqueCloutierScraper, ctx, "ingredient_groups", []grouping.Group{
		{Ingredients: []string{"1 taza de harina", "2 huevos"}},
	})
	expectP6Shard1Field(t, veroniqueCloutierScraper, ctx, "ingredients", []string{"1 taza de harina", "2 huevos"})
}

func TestVeroniqueCloutierYieldNumbers(t *testing.T) {
	cases := map[string]string{
		`<p>Portions : 1</p>`:        "1 serving",
		`<p>Donne deux portions</p>`: "2 servings",
		`<p>Portions : douzaine</p>`: "12 servings",
	}
	for body, want := range cases {
		ctx := testContext(t, `<html><body>`+body+`</body></html>`)
		expectP6Shard1Field(t, veroniqueCloutierScraper, ctx, "yields", want)
	}
}
