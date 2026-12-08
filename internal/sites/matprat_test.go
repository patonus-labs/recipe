package sites

import (
	"reflect"
	"testing"

	"github.com/patonus-labs/recipe/internal/grouping"
)

func TestMatpratIngredientsJoinSpanTextWithoutEmptyParts(t *testing.T) {
	ctx := testContext(t, `<html><body><ul>
<li class="IngredientsGroup_ingredients-group__item"><span>1</span><span></span><span>stk.</span><span>kylling <strong>(ca. 1300 g)</strong></span></li>
<li class="IngredientsGroup_ingredients-group__item"><span>0,5</span><span>ss</span><span>revet</span><span>frisk ingefær</span></li>
</ul></body></html>`)
	value, handled, err := matpratScraper.Fields["ingredients"](ctx)
	if err != nil || !handled {
		t.Fatalf("ingredients: handled=%v err=%v", handled, err)
	}
	want := []string{"1 stk. kylling (ca. 1300 g)", "0,5 ss revet frisk ingefær"}
	if !reflect.DeepEqual(value, want) {
		t.Fatalf("ingredients = %#v, want %#v", value, want)
	}
}

func TestMatpratIngredientGroupsUseSiteIngredients(t *testing.T) {
	ctx := testContext(t, `<html><body>
<h3 class="IngredientsGroup_ingredients-group__title">Dressing:</h3>
<ul>
	<li class="IngredientsGroup_ingredients-group__item"><span>1</span><span>ss</span><span>majones</span></li>
	<li class="IngredientsGroup_ingredients-group__item"><span>2</span><span>ss</span><span>rømme</span></li>
</ul>
</body></html>`)
	value, handled, err := matpratIngredientGroups(ctx)
	if err != nil || !handled {
		t.Fatalf("ingredient_groups: handled=%v err=%v", handled, err)
	}
	want := []grouping.Group{{Ingredients: []string{"1 ss majones", "2 ss rømme"}, Purpose: "Dressing:"}}
	if !reflect.DeepEqual(value, want) {
		t.Fatalf("ingredient_groups = %#v, want %#v", value, want)
	}
}

func TestMatpratNutrientsMatchesUpstreamBrokenLookup(t *testing.T) {
	ctx := testContext(t, `<html><body><table>
<tr><td class="recipe-nutritions__table-cell-name">Protein</td><td class="recipe-nutritions__table-cell-value">10&nbsp;g</td></tr>
<tr><td class="recipe-nutritions__table-cell-name">Fett</td><td class="recipe-nutritions__table-cell-value">3 g</td></tr>
</table></body></html>`)
	value, handled, err := matpratNutrients(ctx)
	if err != nil || !handled {
		t.Fatalf("nutrients: handled=%v err=%v", handled, err)
	}
	if value != nil {
		t.Fatalf("nutrients = %#v, want nil", value)
	}
}

func TestMatpratNutrientsWithoutTableIsNone(t *testing.T) {
	value, handled, err := matpratNutrients(testContext(t, `<html><body></body></html>`))
	if err != nil || !handled {
		t.Fatalf("nutrients: handled=%v err=%v", handled, err)
	}
	if value != nil {
		t.Fatalf("nutrients = %#v, want nil", value)
	}
}
