package sites

import (
	"reflect"
	"testing"
)

func TestAfghanKitchenRecipesTotalTime(t *testing.T) {
	ctx := testContext(t, `<html><body>
		<li class="ready-in">
			<strong class="name">Ready In :</strong>
			<span class="value">1:15 h</span>
		</li>
	</body></html>`)
	if got := p6s4Field(t, afghanKitchenRecipesScraper, "total_time", ctx); got != 75 {
		t.Fatalf("total_time = %#v, want 75", got)
	}

	minutesOnly := testContext(t, `<html><body>
		<li class="ready-in"><span class="value">45 min</span></li>
	</body></html>`)
	if got := p6s4Field(t, afghanKitchenRecipesScraper, "total_time", minutesOnly); got != nil {
		t.Fatalf("total_time = %#v, want nil", got)
	}
}

func TestAfghanKitchenRecipesRatings(t *testing.T) {
	ctx := testContext(t, `<html><head>
		<meta itemprop="ratingValue" content="3.456">
	</head><body></body></html>`)
	if got := p6s4Field(t, afghanKitchenRecipesScraper, "ratings", ctx); got != 3.46 {
		t.Fatalf("ratings = %#v, want 3.46", got)
	}
}

func TestAfghanKitchenRecipesAuthorAndIngredients(t *testing.T) {
	ctx := testContext(t, `<html><body>
		<h5 class="fn given-name"><a href="/author/nash/" rel="author">nash</a></h5>
		<ul>
			<li class="ingredient">2 cups of Onions</li>
			<li class="ingredient"></li>
			<li class="ingredient">½ tsp. Salt</li>
		</ul>
		<p class="instructions"> Heat pan. </p>
		<p class="instructions"> Add pepper. </p>
	</body></html>`)
	if got := p6s4Field(t, afghanKitchenRecipesScraper, "author", ctx); got != "nash" {
		t.Fatalf("author = %q", got)
	}
	ingredients := p6s4Field(t, afghanKitchenRecipesScraper, "ingredients", ctx)
	want := []string{"2 cups of Onions", "½ tsp. Salt"}
	if !reflect.DeepEqual(ingredients, want) {
		t.Fatalf("ingredients = %#v, want %#v", ingredients, want)
	}
	if got := p6s4Field(t, afghanKitchenRecipesScraper, "instructions", ctx); got != "Heat pan.\nAdd pepper." {
		t.Fatalf("instructions = %q", got)
	}
}
