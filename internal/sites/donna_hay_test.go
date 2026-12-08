package sites

import (
	"reflect"
	"testing"

	"github.com/patonus-labs/recipe/internal/grouping"
)

func TestDonnaHayIngredientGroupsAndKeywords(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<title>Green Soup | Donna Hay</title>
	<div class="image-frame recipes"><img src="https://cdn.example.test/soup.jpg"></div>
	<div class="ingredients">
		<ul><li>1 tablespoon oil</li></ul>
		<p><i>hand-cut potato chips</i></p>
		<ul><li>2 potatoes</li><li>sea salt</li></ul>
	</div>
	<div class="section text-left"><a>soup</a><a>greens</a></div>
	</body></html>`)

	groups := p7s8Field(t, donnaHayScraper, "ingredient_groups", ctx)
	wantGroups := []grouping.Group{
		{Ingredients: []string{"1 tablespoon oil"}},
		{Ingredients: []string{"2 potatoes", "sea salt"}, Purpose: "hand-cut potato chips"},
	}
	if !reflect.DeepEqual(groups, wantGroups) {
		t.Fatalf("ingredient_groups = %#v, want %#v", groups, wantGroups)
	}

	wantIngredients := []string{"1 tablespoon oil", "2 potatoes", "sea salt"}
	ingredients := p7s8Field(t, donnaHayScraper, "ingredients", ctx)
	if !reflect.DeepEqual(ingredients, wantIngredients) {
		t.Fatalf("ingredients = %#v, want %#v", ingredients, wantIngredients)
	}

	wantKeywords := []string{"soup", "greens"}
	keywords := p7s8Field(t, donnaHayScraper, "keywords", ctx)
	if !reflect.DeepEqual(keywords, wantKeywords) {
		t.Fatalf("keywords = %#v, want %#v", keywords, wantKeywords)
	}

	checks := map[string]any{
		"title":     "Green Soup",
		"author":    "Donna Hay",
		"site_name": "Donna Hay",
		"image":     "https://cdn.example.test/soup.jpg",
	}
	for field, want := range checks {
		if got := p7s8Field(t, donnaHayScraper, field, ctx); got != want {
			t.Fatalf("%s = %#v, want %#v", field, got, want)
		}
	}
	if got := p7s8Field(t, donnaHayScraper, "total_time", ctx); got != nil {
		t.Fatalf("total_time = %#v, want nil", got)
	}
}

func TestDonnaHayYieldsAndInstructions(t *testing.T) {
	t.Run("bold serves", func(t *testing.T) {
		ctx := testContext(t, `<html><body>
		<div class="col-sm-6 method"><ul>
			<li>Mix well.</li>
			<li>Bake. <b>Serves 6</b></li>
		</ul></div>
		</body></html>`)

		if got := p7s8Field(t, donnaHayScraper, "yields", ctx); got != "6 servings" {
			t.Fatalf("yields = %#v", got)
		}
		if got := p7s8Field(t, donnaHayScraper, "instructions", ctx); got != "Mix well.\nBake." {
			t.Fatalf("instructions = %#v", got)
		}
	})

	t.Run("serves sentence", func(t *testing.T) {
		ctx := testContext(t, `<html><body>
		<div class="col-sm-6 method"><ul>
			<li>Cook gently. Serves 4</li>
		</ul></div>
		</body></html>`)

		if got := p7s8Field(t, donnaHayScraper, "yields", ctx); got != "4 servings" {
			t.Fatalf("yields = %#v", got)
		}
		if got := p7s8Field(t, donnaHayScraper, "instructions", ctx); got != "Cook gently." {
			t.Fatalf("instructions = %#v", got)
		}
	})

	t.Run("no serves", func(t *testing.T) {
		ctx := testContext(t, `<html><body>
		<div class="col-sm-6 method"><ul><li>Cook gently.</li></ul></div>
		</body></html>`)

		if got := p7s8Field(t, donnaHayScraper, "yields", ctx); got != nil {
			t.Fatalf("yields = %#v, want nil", got)
		}
	})
}
