package sites

import "testing"

func TestKellysCleanKitchenFields(t *testing.T) {
	ctx := testContext(t, `<html><body><article>
	<h1 class="entry-title fusion-post-title">Protein Pie</h1>
	<div class="post-content"><p>Description here.</p></div>
	<span class="white-text">PREP TIME: 20 Mins</span>
	<span class="white-text">COOK TIME: 40 Mins</span>
	<span class="white-text">TOTAL TIME: 1 Hr</span>
	<div class="fusion-li-item-content">SERVINGS:&nbsp; 8</div>
	<h3 id="ingredients-1">Ingredients:</h3>
	<ul><li>3 eggs</li><li>1/2 cup sugar</li></ul>
	<h6 class="recipe-steps">STEP 1.</h6>
	<p class="recipe-text"><br/>Mix.</p>
	<h6 class="recipe-steps">STEP 2.</h6>
	<p class="recipe-text">Bake.</p>
	</article></body></html>`)

	expectP6Shard1Field(t, kellysCleanKitchenScraper, ctx, "title", "Protein Pie")
	expectP6Shard1Field(t, kellysCleanKitchenScraper, ctx, "description", "Description here.")
	expectP6Shard1Field(t, kellysCleanKitchenScraper, ctx, "prep_time", 20)
	expectP6Shard1Field(t, kellysCleanKitchenScraper, ctx, "cook_time", 40)
	expectP6Shard1Field(t, kellysCleanKitchenScraper, ctx, "total_time", 60)
	expectP6Shard1Field(t, kellysCleanKitchenScraper, ctx, "yields", "8 servings")
	expectP6Shard1Field(t, kellysCleanKitchenScraper, ctx, "ingredients", []string{"3 eggs", "1/2 cup sugar"})
	expectP6Shard1Field(t, kellysCleanKitchenScraper, ctx, "instructions", "Mix.\nBake.")
}

func TestKellysCleanKitchenMissingTiming(t *testing.T) {
	ctx := testContext(t, `<html><body><h1 class="fusion-post-title">Empty</h1></body></html>`)
	expectP6Shard1Field(t, kellysCleanKitchenScraper, ctx, "total_time", nil)
	expectP6Shard1Field(t, kellysCleanKitchenScraper, ctx, "yields", nil)
	expectP6Shard1Field(t, kellysCleanKitchenScraper, ctx, "ingredients", []string{})
}
