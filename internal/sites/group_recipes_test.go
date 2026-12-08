package sites

import (
	"reflect"
	"testing"
)

func groupRecipesFieldValue(t *testing.T, field string, ctx *Context) any {
	t.Helper()
	fn := groupRecipesScraper.Fields[field]
	if fn == nil {
		t.Fatalf("missing field %q", field)
	}
	value, handled, err := fn(ctx)
	if err != nil || !handled {
		t.Fatalf("%s: handled=%v err=%v", field, handled, err)
	}
	return value
}

func TestGroupRecipesSelectors(t *testing.T) {
	ctx := testContext(t, `<html><head>
	<title> Slow Cooker Chicken &amp; Biscuits Recipe </title>
	</head><body>
	<div class="thecook"><a class="usr pro"> MountainMamas </a></div>
	<div class="photos"><img class="photo" src="http://example.com/recipe.jpg"></div>
	<strong class="cooktime">3 hrs on High <span class="value-title" title="PT3H"></span></strong>
	<div class="details">
		<ul><li class="servings">Serves <strong>5</strong></li></ul>
		<p>  A comforting meal.  <a href="#">Read more</a><span class="extra">More text.</span></p>
		<ul class="tags_text"><li><strong>chicken</strong></li><li><strong>slow-cook</strong></li></ul>
	</div>
	<div class="ingredients"><ul>
		<li>3 <a class="ingredient" href="#">chicken breasts</a><a class="to_list" rel="3 chicken breasts, diced">shopping list</a></li>
		<li><a class="to_list" rel="  salt,   to taste  ">shopping list</a></li>
	</ul></div>
	<ul class="instructions"><li>Place the chicken.</li><li>Cook slowly.</li></ul>
	</body></html>`)

	if got := groupRecipesFieldValue(t, "title", ctx); got != "Slow Cooker Chicken & Biscuits Recipe" {
		t.Fatalf("title = %v", got)
	}
	if got := groupRecipesFieldValue(t, "author", ctx); got != "MountainMamas" {
		t.Fatalf("author = %v", got)
	}
	if got := groupRecipesFieldValue(t, "image", ctx); got != "http://example.com/recipe.jpg" {
		t.Fatalf("image = %v", got)
	}
	if got := groupRecipesFieldValue(t, "site_name", ctx); got != "Group Recipes" {
		t.Fatalf("site_name = %v", got)
	}
	if got := groupRecipesFieldValue(t, "total_time", ctx); got != 180 {
		t.Fatalf("total_time = %v", got)
	}
	if got := groupRecipesFieldValue(t, "yields", ctx); got != "5 servings" {
		t.Fatalf("yields = %v", got)
	}
	if got := groupRecipesFieldValue(t, "description", ctx); got != "A comforting meal." {
		t.Fatalf("description = %v", got)
	}
	if got := groupRecipesFieldValue(t, "category", ctx); got != "chicken, slow-cook" {
		t.Fatalf("category = %v", got)
	}
	wantIngredients := []string{"3 chicken breasts, diced", "salt, to taste"}
	if got := groupRecipesFieldValue(t, "ingredients", ctx); !reflect.DeepEqual(got, wantIngredients) {
		t.Fatalf("ingredients = %q", got)
	}
	if got := groupRecipesFieldValue(t, "instructions", ctx); got != "Place the chicken.\nCook slowly." {
		t.Fatalf("instructions = %v", got)
	}
}

func TestGroupRecipesMissingSelectors(t *testing.T) {
	ctx := testContext(t, `<html><body></body></html>`)
	for _, field := range []string{"total_time", "description", "yields"} {
		value, handled, err := groupRecipesScraper.Fields[field](ctx)
		if err != nil {
			t.Fatalf("%s: %v", field, err)
		}
		if handled && value != "" && value != nil {
			t.Fatalf("%s = %v, want empty", field, value)
		}
	}
}
