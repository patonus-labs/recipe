package sites

import "testing"

func TestGrandFraisIngredientNormalization(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<div itemprop="ingredients">- ½ L de bouillon<br />
- 1,5 kg d'oignons<br />
- ⅓ tasse de farine<br />
- Sel et poivre</div>
	</body></html>`)
	ctx.URL = "grandfrais.com"

	expectP7Shard7Field(t, grandFraisScraper, ctx, "ingredients", []string{
		"0.5 L de bouillon",
		"1.5 kg d'oignons",
		"0.3333333333333333 tasse de farine",
		"Sel et poivre",
	})
}

func TestGrandFraisTotalTimeCombinations(t *testing.T) {
	both := testContext(t, `<html><body>
	<div class="pre-requie-item"><p>Préparation 15 min</p></div>
	<div class="pre-requie-item"><p>Cuisson 1h10</p></div>
	</body></html>`)
	expectP7Shard7Field(t, grandFraisScraper, both, "prep_time", 15)
	expectP7Shard7Field(t, grandFraisScraper, both, "cook_time", 70)
	expectP7Shard7Field(t, grandFraisScraper, both, "total_time", 85)

	prepOnly := testContext(t, `<html><body>
	<div class="pre-requie-item"><p>Préparation 10 min</p></div>
	</body></html>`)
	expectP7Shard7Field(t, grandFraisScraper, prepOnly, "total_time", 10)

	cookOnly := testContext(t, `<html><body>
	<div class="pre-requie-item"><p>Cuisson 10 min</p></div>
	</body></html>`)
	expectP7Shard7Field(t, grandFraisScraper, cookOnly, "total_time", nil)
}

func TestGrandFraisImagePrefixesCanonicalHost(t *testing.T) {
	ctx := testContext(t, `<html><head>
	<link rel="canonical" href="https://www.example.test/recipes/soup"/>
	<script type="application/ld+json">{"@context":"https://schema.org","@type":"Recipe","name":"Soup","recipeIngredient":["1 carrot"],"recipeInstructions":[]}</script>
	</head><body>
	<img alt="Other" src="/other.jpg"/>
	<img alt="Soup" src="/images/soup.webp"/>
	</body></html>`)
	ctx.URL = "grandfrais.com"

	expectP7Shard7Field(t, grandFraisScraper, ctx, "image", "https://www.example.test/images/soup.webp")
}

func TestGrandFraisInstructionsJoinLists(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<div itemprop="recipeInstructions">
	<ul><li>Épluchez les oignons.</li></ul>
	<p>&nbsp;</p>
	<ul><li>Faites cuire 1h.</li></ul>
	</div>
	</body></html>`)
	expectP7Shard7Field(t, grandFraisScraper, ctx, "instructions", "Épluchez les oignons.\nFaites cuire 1h.")
}
