package sites

import (
	"reflect"
	"testing"

	"github.com/patonus-labs/recipe/internal/grouping"
)

func argiroTestField(t *testing.T, ctx *Context, field string) any {
	t.Helper()
	fn := argiroScraper.Fields[field]
	if fn == nil {
		t.Fatalf("argiro field %q is not implemented", field)
	}
	value, handled, err := fn(ctx)
	if err != nil {
		t.Fatalf("argiro field %q: %v", field, err)
	}
	if !handled {
		t.Fatalf("argiro field %q was not handled", field)
	}
	return value
}

func TestArgiroParseTime(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<div class="item preparation_time"><h2 class="item__title">1 ώρα και 15 λεπτά</h2></div>
	<div class="item cooking_time"><h2 class="item__title">30 λεπτά</h2></div>
	</body></html>`)
	if got := argiroParseTime(ctx, ".item.preparation_time h2.item__title"); got != 75 {
		t.Fatalf("prep minutes = %d, want 75", got)
	}
	if got := argiroParseTime(ctx, ".item.cooking_time h2.item__title"); got != 30 {
		t.Fatalf("cook minutes = %d, want 30", got)
	}
	if got := argiroParseTime(ctx, ".item.missing h2.item__title"); got != 0 {
		t.Fatalf("missing minutes = %d, want 0", got)
	}
}

func TestArgiroTotalTimeRequiresBothTimes(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<div class="item preparation_time"><h2 class="item__title">1 ώρα</h2></div>
	<div class="item cooking_time"><h2 class="item__title">10 λεπτά</h2></div>
	</body></html>`)
	if got := argiroTestField(t, ctx, "total_time"); got != 70 {
		t.Fatalf("total_time = %v, want 70", got)
	}

	missingCook := testContext(t, `<html><body>
	<div class="item preparation_time"><h2 class="item__title">10 λεπτά</h2></div>
	</body></html>`)
	if got := argiroTestField(t, missingCook, "total_time"); got != nil {
		t.Fatalf("total_time without cook = %v, want nil", got)
	}
}

func TestArgiroIngredientsAndGroups(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<div class="single_recipe__left_column">
		<div class="ingredients">
			<h3 class="ingredients__title">For the filling</h3>
			<div class="ingredients__container">
				<div class="ingredients__item"><label class="ingredient-label">
					<span class="ingredients__quantity">2 </span>
					<p>cups rice</p>
				</label></div>
				<div class="ingredients__item"><label class="ingredient-label">
					<p>Salt</p>
				</label></div>
			</div>
		</div>
	</div>
	</body></html>`)
	wantIngredients := []string{"2 cups rice", "Salt"}
	if got := argiroTestField(t, ctx, "ingredients"); !reflect.DeepEqual(got, wantIngredients) {
		t.Fatalf("ingredients = %#v, want %#v", got, wantIngredients)
	}
	wantGroups := []grouping.Group{{Purpose: "For the filling", Ingredients: wantIngredients}}
	if got := argiroTestField(t, ctx, "ingredient_groups"); !reflect.DeepEqual(got, wantGroups) {
		t.Fatalf("groups = %#v, want %#v", got, wantGroups)
	}
}

func TestArgiroIngredientGroupsFallbackWithoutTitles(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<div class="single_recipe__left_column">
		<div class="ingredients">
			<div class="ingredients__container">
				<div class="ingredients__item"><label class="ingredient-label">
					<span class="ingredients__quantity">1 </span>
					<p>onion</p>
				</label></div>
			</div>
			<div class="ingredients__container"></div>
		</div>
	</div>
	</body></html>`)
	want := []grouping.Group{{Ingredients: []string{"1 onion"}}}
	if got := argiroTestField(t, ctx, "ingredient_groups"); !reflect.DeepEqual(got, want) {
		t.Fatalf("groups = %#v, want %#v", got, want)
	}
}

func TestArgiroInstructionsCleanPunctuation(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<div class="single_recipe__method_steps"><ol>
		<li>Step one .</li>
		<li>Add  two  , stir .</li>
	</ol></div>
	</body></html>`)
	want := "Step one.\nAdd two, stir."
	if got := argiroTestField(t, ctx, "instructions"); got != want {
		t.Fatalf("instructions = %q, want %q", got, want)
	}
}

func TestArgiroYieldsAndCategory(t *testing.T) {
	ctx := testContext(t, `<html><head>
	<meta name="description" content="A description">
	</head><body>
	<div class="item portions"><h2 class="item__title">6</h2></div>
	<div class="article__tags"><ul>
		<li class="tag_item"><a>Eggs</a></li>
		<li class="tag_item"><a>Brunch</a></li>
	</ul></div>
	</body></html>`)
	if got := argiroTestField(t, ctx, "yields"); got != "6 servings" {
		t.Fatalf("yields = %v, want 6 servings", got)
	}
	wantCategory := []string{"Eggs", "Brunch"}
	if got := argiroTestField(t, ctx, "category"); !reflect.DeepEqual(got, wantCategory) {
		t.Fatalf("category = %#v, want %#v", got, wantCategory)
	}

	duplicateCtx := testContext(t, `<html><body>
	<div class="article__tags"><ul>
	<li class="tag_item"><a>Eggs</a></li>
	<li class="tag_item"><a>Brunch</a></li>
	<li class="tag_item"><a>Eggs</a></li>
	</ul></div>
	</body></html>`)
	if got := argiroTestField(t, duplicateCtx, "category"); !reflect.DeepEqual(got, wantCategory) {
		t.Fatalf("deduplicated category = %#v, want %#v", got, wantCategory)
	}
	if got := argiroTestField(t, ctx, "description"); got != "A description" {
		t.Fatalf("description = %v", got)
	}
}
