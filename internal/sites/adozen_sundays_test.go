package sites

import (
	"testing"

	"github.com/patonus-labs/recipe/internal/grouping"
)

func TestADozenSundaysClearsSingleGroupPurpose(t *testing.T) {
	ctx := testContext(t, `<html><head><script type="application/ld+json">
		{"@context":"https://schema.org","@type":"Recipe","name":"Cookies",
		 "recipeIngredient":["1 cup flour","2 eggs"]}
	</script></head><body>
	<div class="wprm-recipe-ingredient-group">
		<h4>For the dough</h4>
		<ul>
			<li class="wprm-recipe-ingredient">1 cup flour</li>
			<li class="wprm-recipe-ingredient">2 eggs</li>
		</ul>
	</div>
	</body></html>`)
	value, handled, err := aDozenSundaysScraper.Fields["ingredient_groups"](ctx)
	if err != nil || !handled {
		t.Fatalf("handled=%v err=%v", handled, err)
	}
	groups := value.([]grouping.Group)
	if len(groups) != 1 || groups[0].Purpose != "" {
		t.Fatalf("groups = %#v, want one group with no purpose", groups)
	}
}

func TestADozenSundaysKeepsMultipleGroupPurposes(t *testing.T) {
	ctx := testContext(t, `<html><head><script type="application/ld+json">
		{"@context":"https://schema.org","@type":"Recipe","name":"Cake",
		 "recipeIngredient":["1 cup flour","2 eggs","1 cup sugar"]}
	</script></head><body>
	<div class="wprm-recipe-ingredient-group">
		<h4>For the cake</h4>
		<ul>
			<li class="wprm-recipe-ingredient">1 cup flour</li>
			<li class="wprm-recipe-ingredient">2 eggs</li>
		</ul>
	</div>
	<div class="wprm-recipe-ingredient-group">
		<h4>For the topping</h4>
		<ul>
			<li class="wprm-recipe-ingredient">1 cup sugar</li>
		</ul>
	</div>
	</body></html>`)
	value, handled, err := aDozenSundaysScraper.Fields["ingredient_groups"](ctx)
	if err != nil || !handled {
		t.Fatalf("handled=%v err=%v", handled, err)
	}
	groups := value.([]grouping.Group)
	if len(groups) != 2 || groups[0].Purpose != "For the cake" || groups[1].Purpose != "For the topping" {
		t.Fatalf("groups = %#v, want both purposes preserved", groups)
	}
}
