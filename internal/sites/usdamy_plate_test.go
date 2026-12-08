package sites

import (
	"reflect"
	"testing"

	"github.com/patonus-labs/recipe/internal/grouping"
)

func TestUSDAMyPlateTimes(t *testing.T) {
	ctx := testContext(t, `<html><body>
		<div class="mp-recipe-full__detail mp-recipe-full__detail--cook-time">
			<span class="mp-recipe-full__detail--data">30 minutes</span>
		</div>
		<div class="mp-recipe-full__detail mp-recipe-full__detail--prep-time">
			<span class="mp-recipe-full__detail--data">45 minutes</span>
		</div>
	</body></html>`)
	if got := p6s4Field(t, uSDAMyPlateScraper, "cook_time", ctx); got != 30 {
		t.Fatalf("cook_time = %#v", got)
	}
	if got := p6s4Field(t, uSDAMyPlateScraper, "prep_time", ctx); got != 45 {
		t.Fatalf("prep_time = %#v", got)
	}
	if got := p6s4Field(t, uSDAMyPlateScraper, "total_time", ctx); got != 75 {
		t.Fatalf("total_time = %#v", got)
	}
}

func TestUSDAMyPlateMissingCookTimeContainerErrors(t *testing.T) {
	ctx := testContext(t, `<html><body>
		<div class="mp-recipe-full__detail--prep-time">
			<span class="mp-recipe-full__detail--data">30 minutes</span>
		</div>
	</body></html>`)
	if _, handled, err := uSDAMyPlateScraper.Fields["cook_time"](ctx); err == nil || !handled {
		t.Fatalf("cook_time: handled=%v err=%v", handled, err)
	}
	if _, handled, err := uSDAMyPlateScraper.Fields["total_time"](ctx); err == nil || !handled {
		t.Fatalf("total_time: handled=%v err=%v", handled, err)
	}
}

func TestUSDAMyPlateNutrients(t *testing.T) {
	ctx := testContext(t, `<html><body>
		<form class="mp-recipe-full__nutrition-form"><table>
			<tr><th>Nutrients</th><th>Amount</th></tr>
			<tr><td>Total Calories</td><td>185</td></tr>
			<tr><td> Added Sugars included </td><td> 11 g </td></tr>
			<tr><td>Empty</td><td>   </td></tr>
			<tr><td>Alpha</td><td>Beta</td><td>Gamma</td></tr>
		</table></form>
	</body></html>`)
	got := p6s4Field(t, uSDAMyPlateScraper, "nutrients", ctx)
	want := map[string]string{
		"Total Calories":        "185",
		"Added Sugars included": "11 g",
		"Alpha":                 "Beta",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("nutrients = %#v, want %#v", got, want)
	}
}

func TestUSDAMyPlateIngredientGroups(t *testing.T) {
	ctx := testContext(t, `<html><body>
		<div class="field--name-field-ingredients">
			<b>For the Vinaigrette:</b>
			<ul>
				<li class="field__item">1 tablespoon olive oil</li>
				<li class="field__item">1 tablespoon vinegar</li>
			</ul>
			<b>For the Salad:</b>
			<ul><li class="field__item">2 cups greens</li></ul>
		</div>
	</body></html>`)
	ctx.Ingredients = []string{"1 tablespoon olive oil", "1 tablespoon vinegar", "2 cups greens"}
	got := p6s4Field(t, uSDAMyPlateScraper, "ingredient_groups", ctx)
	want := []grouping.Group{
		{Ingredients: []string{"1 tablespoon olive oil", "1 tablespoon vinegar"}, Purpose: "For the Vinaigrette:"},
		{Ingredients: []string{"2 cups greens"}, Purpose: "For the Salad:"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ingredient_groups = %#v, want %#v", got, want)
	}
}

func TestUSDAMyPlateInstructionsAndIngredients(t *testing.T) {
	ctx := testContext(t, `<html><body>
		<div class="field--name-field-ingredients">
			<ul><li>
				2 cups
				dried figs
				<span class="notes">(chopped)</span>
			</li></ul>
		</div>
		<div class="clearfix text-formatted field field--name-field-instructions field--type-text-long field--label-above">
			<div class="field__item"><ol>
				<li>Mix.</li>
				<li><strong>Bake</strong> now.</li>
			</ol></div>
		</div>
	</body></html>`)
	ingredients := p6s4Field(t, uSDAMyPlateScraper, "ingredients", ctx)
	wantIngredients := []string{"2 cups dried figs (chopped)"}
	if !reflect.DeepEqual(ingredients, wantIngredients) {
		t.Fatalf("ingredients = %#v, want %#v", ingredients, wantIngredients)
	}
	if got := p6s4Field(t, uSDAMyPlateScraper, "instructions", ctx); got != "Mix.\nBake\nnow." {
		t.Fatalf("instructions = %q", got)
	}
}
