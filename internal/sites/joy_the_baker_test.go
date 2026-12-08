package sites

import (
	"reflect"
	"testing"

	"github.com/patonus-labs/recipe/internal/grouping"
)

func TestJoyTheBakerIngredientGroupsPairParagraphsAndLists(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<div class="tasty-recipes-ingredients-body">
		<p>For the filling:</p>
		<ul><li>1 cup cherry tomatoes</li><li>2 eggs</li></ul>
		<p>For the dough:</p>
		<ul><li>3 cups flour</li></ul>
	</div>
	</body></html>`)

	value, handled, err := joyTheBakerScraper.Fields["ingredient_groups"](ctx)
	if err != nil || !handled {
		t.Fatalf("ingredient_groups: handled=%v err=%v", handled, err)
	}
	want := []grouping.Group{
		{Ingredients: []string{"1 cup cherry tomatoes", "2 eggs"}, Purpose: "For the filling:"},
		{Ingredients: []string{"3 cups flour"}, Purpose: "For the dough:"},
	}
	if !reflect.DeepEqual(value, want) {
		t.Fatalf("ingredient_groups = %#v, want %#v", value, want)
	}
}

func TestJoyTheBakerTimes(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<span class="tasty-recipes-prep-time">40 minutes</span>
	<span class="tasty-recipes-cook-time">20 minutes</span>
	<span class="tasty-recipes-total-time">about 1 hour</span>
	</body></html>`)

	tests := []struct {
		field string
		want  int
	}{
		{"prep_time", 40},
		{"cook_time", 20},
		{"total_time", 60},
	}
	for _, test := range tests {
		value, handled, err := joyTheBakerScraper.Fields[test.field](ctx)
		if err != nil || !handled {
			t.Fatalf("%s: handled=%v err=%v", test.field, handled, err)
		}
		if value != test.want {
			t.Fatalf("%s = %#v, want %d", test.field, value, test.want)
		}
	}
}

func TestJoyTheBakerMissingTimeIsHandled(t *testing.T) {
	ctx := testContext(t, `<html><body></body></html>`)

	value, handled, err := joyTheBakerScraper.Fields["total_time"](ctx)
	if err != nil || !handled {
		t.Fatalf("total_time: handled=%v err=%v", handled, err)
	}
	if value != nil {
		t.Fatalf("total_time = %#v, want nil", value)
	}
}
