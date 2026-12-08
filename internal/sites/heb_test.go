package sites

import (
	"reflect"
	"testing"
)

func TestHEBFields(t *testing.T) {
	ctx := testContext(t, `<html><body>
<h1 data-qe-id="recipeTitle">Truffled Squash</h1>
<span data-qe-id="recipeTotalTime">1 hr </span>
<p data-qe-id="recipeServingSize">Serves 8</p>
<div data-qe-id="recipeIngredientsContainer"><ul>
<li><span>1</span> Large squash</li>
<li>1 tsp <b>Truffle salt</b></li>
</ul></div>
<div data-qe-id="recipeInstructionsContainer"><ol>
<li>Preheat oven.</li>
<li>Roast until tender.</li>
</ol></div>
</body></html>`)

	if got := shard4Field(t, hEBScraper, "title", ctx); got != "Truffled Squash" {
		t.Fatalf("title = %#v", got)
	}
	if got := shard4Field(t, hEBScraper, "total_time", ctx); got != 60 {
		t.Fatalf("total_time = %#v", got)
	}
	if got := shard4Field(t, hEBScraper, "yields", ctx); got != "8 servings" {
		t.Fatalf("yields = %#v", got)
	}
	ingredients := shard4Field(t, hEBScraper, "ingredients", ctx)
	if !reflect.DeepEqual(ingredients, []string{"1 Large squash", "1 tsp Truffle salt"}) {
		t.Fatalf("ingredients = %#v", ingredients)
	}
	if got := shard4Field(t, hEBScraper, "instructions", ctx); got != "Preheat oven.\nRoast until tender." {
		t.Fatalf("instructions = %#v", got)
	}
	if got := shard4Field(t, hEBScraper, "image", ctx); got != nil {
		t.Fatalf("image = %#v, want nil", got)
	}
}

func TestHEBImageUsesContainerImage(t *testing.T) {
	ctx := testContext(t, `<html><body>
<div class="recipeimage"><img alt="x" src="https://example.com/recipe.jpg"/></div>
</body></html>`)

	if got := shard4Field(t, hEBScraper, "image", ctx); got != "https://example.com/recipe.jpg" {
		t.Fatalf("image = %#v", got)
	}
}
