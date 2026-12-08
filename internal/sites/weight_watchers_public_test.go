package sites

import (
	"reflect"
	"testing"
)

const weightWatchersNutrientSchema = `{"@context":"https://schema.org","@type":"Recipe","name":"Test","nutrition":{"@type":"NutritionInformation","calories":"100 kcal"}}`

func weightWatchersTestHTML(body string) string {
	return `<html xml:lang="de"><head><title>Recipe | WW Deutschland</title>
<script type="application/ld+json">` + weightWatchersNutrientSchema + `</script>
</head><body>` + body + `</body></html>`
}

func TestWeightWatchersPublicIngredientsPortionBranches(t *testing.T) {
	ctx := testContext(t, weightWatchersTestHTML(`
<div class="IngredientsCard_card__VSY4x"><div>
	<div data-e2e-name="vertical_list_items">
		<div><p data-e2e-name="ingredient_name"> Kartoffeln</p>
			<p data-e2e-name="ingredient_description"><span>800</span><span> g</span><span>, vorwiegend festkochend</span></p></div>
		<div><p data-e2e-name="ingredient_name"> Zwiebel/n</p>
			<p data-e2e-name="ingredient_description"><span>2</span><span> Stück, mittelgroß</span></p></div>
		<div><p data-e2e-name="ingredient_name"> Egg</p>
			<p data-e2e-name="ingredient_description"><span>1</span><span> item(s), large</span></p></div>
	</div>
</div></div>`))
	value, handled, err := weightWatchersPublicScraper.Fields["ingredients"](ctx)
	if err != nil || !handled {
		t.Fatalf("ingredients: handled=%v err=%v", handled, err)
	}
	want := []string{
		"800 g Kartoffeln; vorwiegend festkochend",
		"2 Stück Zwiebel/n; mittelgroß",
		"1 item(s) Egg; large",
	}
	if !reflect.DeepEqual(value, want) {
		t.Fatalf("ingredients = %#v, want %#v", value, want)
	}
}

func TestWeightWatchersPublicIngredientsMissingCard(t *testing.T) {
	value, handled, err := weightWatchersPublicScraper.Fields["ingredients"](testContext(t, `<html><body></body></html>`))
	if err != nil || !handled {
		t.Fatalf("ingredients: handled=%v err=%v", handled, err)
	}
	if items, ok := value.([]string); !ok || items != nil {
		t.Fatalf("ingredients = %#v, want nil", value)
	}
}

func TestWeightWatchersPublicSiteNameUsesLastPipe(t *testing.T) {
	ctx := testContext(t, `<html><head><title>Recipe | Subtitle |  WW USA </title></head><body></body></html>`)
	if got := weightWatchersPublicSiteName(ctx); got != "WW USA " {
		t.Fatalf("site_name = %q, want %q", got, "WW USA ")
	}

	ctx = testContext(t, `<html><head><title>No pipe here</title></head><body></body></html>`)
	if got := weightWatchersPublicSiteName(ctx); got != "No pipe here" {
		t.Fatalf("site_name without pipe = %q", got)
	}

	ctx = testContext(t, `<html><body></body></html>`)
	if got := weightWatchersPublicSiteName(ctx); got != "WeightWatchers" {
		t.Fatalf("site_name fallback = %q", got)
	}
}

func TestWeightWatchersPublicLanguage(t *testing.T) {
	ctx := testContext(t, `<html xml:lang="de"><body></body></html>`)
	value, handled, err := weightWatchersPublicScraper.Fields["language"](ctx)
	if err != nil || !handled {
		t.Fatalf("language: handled=%v err=%v", handled, err)
	}
	if value != "de" {
		t.Fatalf("language = %#v, want de", value)
	}
}

func TestWeightWatchersPublicNutrientsAddsPoints(t *testing.T) {
	ctx := testContext(t, weightWatchersTestHTML(`
<div class="Text_typog-bodycopy__AZp3N Coin_text__3UOb0 Coin_textSmall__tuS-+" aria-label="6 Points&amp;reg; value">6</div>`))
	value, handled, err := weightWatchersPublicNutrients(ctx)
	if err != nil || !handled {
		t.Fatalf("nutrients: handled=%v err=%v", handled, err)
	}
	want := map[string]string{"calories": "100 kcal", "points": "6 Points value"}
	if !reflect.DeepEqual(value, want) {
		t.Fatalf("nutrients = %#v, want %#v", value, want)
	}

	ctx = testContext(t, weightWatchersTestHTML(``))
	value, _, _ = weightWatchersPublicNutrients(ctx)
	nutrients := value.(map[string]string)
	if _, hasPoints := nutrients["points"]; hasPoints || len(nutrients) != 1 {
		t.Fatalf("nutrients without coin = %#v", nutrients)
	}
}
