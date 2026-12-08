package sites

import (
	"reflect"
	"testing"

	"github.com/patonus-labs/recipe/internal/grouping"
)

func TestAmeesSavoryDishIngredients(t *testing.T) {
	ctx := testContext(t, `<html><body>
		<div class="wprm-recipe-ingredient-group"><ul>
			<li class="wprm-recipe-ingredient"><span class="wprm-recipe-ingredient-name"><strong>For the bowls:</strong></span></li>
			<li class="wprm-recipe-ingredient">
				<span class="wprm-recipe-ingredient-amount">1</span>
				<span class="wprm-recipe-ingredient-unit">cup</span>
				<span class="wprm-recipe-ingredient-name">sugar </span>
				<span class="wprm-recipe-ingredient-notes">packed</span>
			</li>
			<li class="wprm-recipe-ingredient"><span class="wprm-recipe-ingredient-name">salt</span></li>
		</ul></div>
	</body></html>`)
	got := ameesSavoryDishIngredients(ctx)
	want := []string{"1 cup sugar packed", "salt"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ingredients = %#v, want %#v", got, want)
	}

	ctx.Ingredients = got
	value, handled, err := ameesSavoryDishScraper.Fields["ingredient_groups"](ctx)
	if err != nil || !handled {
		t.Fatalf("ingredient_groups: handled=%v err=%v", handled, err)
	}
	groups, ok := value.([]grouping.Group)
	if !ok {
		t.Fatalf("value type = %T", value)
	}
	if len(groups) != 1 || groups[0].Purpose != "For the bowls:" {
		t.Fatalf("groups = %+v", groups)
	}
	if !reflect.DeepEqual(groups[0].Ingredients, want) {
		t.Fatalf("group ingredients = %#v, want %#v", groups[0].Ingredients, want)
	}
}
