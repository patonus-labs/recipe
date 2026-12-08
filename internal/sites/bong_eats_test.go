package sites

import (
	"reflect"
	"testing"

	"github.com/patonus-labs/recipe/internal/grouping"
)

func TestBongEatsFieldsAndGroups(t *testing.T) {
	ctx := testContext(t, `<html><head><script type="application/ld+json">
		{"@context":"https://schema.org","@type":"Recipe","name":"Cake",
		 "recipeIngredient":["225 g flour","3 eggs","300 g chocolate","350 g cream"]}
	</script></head><body>
	<section class="recipe-ingredients">
		<h3>FOR THE SPONGE</h3>
		<ul><li>225 g flour</li><li>3 eggs</li></ul>
		<h3>FOR THE GANACHE</h3>
		<ul><li>300 g chocolate</li><li>350 g cream</li></ul>
	</section>
	<section class="recipe-process">
		<ol><li> Mix   the batter. </li><li>Bake.</li></ol>
	</section>
	</body></html>`)

	value, handled, err := bongEatsScraper.Fields["site_name"](ctx)
	if err != nil || !handled {
		t.Fatalf("site_name: handled=%v err=%v", handled, err)
	}
	if value != "Bong Eats" {
		t.Fatalf("site_name = %#v", value)
	}

	value, _, err = bongEatsScraper.Fields["ingredients"](ctx)
	if err != nil {
		t.Fatal(err)
	}
	wantIngredients := []string{"225 g flour", "3 eggs", "300 g chocolate", "350 g cream"}
	if !reflect.DeepEqual(value, wantIngredients) {
		t.Fatalf("ingredients = %#v, want %#v", value, wantIngredients)
	}

	value, _, err = bongEatsScraper.Fields["instructions"](ctx)
	if err != nil {
		t.Fatal(err)
	}
	if value != "Mix the batter.\nBake." {
		t.Fatalf("instructions = %#v", value)
	}

	value, _, err = bongEatsScraper.Fields["ingredient_groups"](ctx)
	if err != nil {
		t.Fatal(err)
	}
	groups := value.([]grouping.Group)
	if len(groups) != 2 || groups[0].Purpose != "FOR THE SPONGE" || groups[1].Purpose != "FOR THE GANACHE" {
		t.Fatalf("ingredient_groups = %#v", groups)
	}
}
