package sites

import (
	"reflect"
	"testing"
)

func TestQuiToqueTimeUsesLastMatchingDiv(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<div class="container">50 min En cuisine 1h50 Total
		<div class="recipe-infos-short mt-4 mb-4">
			<div class="col item-info"><p>50 min</p><p>En cuisine</p></div>
			<div class="col item-info"><p>1h50</p><p>Total</p></div>
		</div>
	</div>
	</body></html>`)

	cases := []struct {
		label string
		want  int
	}{
		{"Total", 110},
		{"En cuisine", 50},
	}
	for _, tc := range cases {
		value, handled, err := quiToqueTime(ctx, tc.label)
		if err != nil || !handled {
			t.Fatalf("%s: handled=%v err=%v", tc.label, handled, err)
		}
		if value != tc.want {
			t.Fatalf("%s = %#v, want %d", tc.label, value, tc.want)
		}
	}
}

func TestQuiToqueTimeMissingLabel(t *testing.T) {
	ctx := testContext(t, `<html><body><div>50 min</div></body></html>`)
	if _, handled, err := quiToqueTime(ctx, "Total"); err != nil || handled {
		t.Fatalf("handled=%v err=%v, want false nil", handled, err)
	}
}

func TestQuiToqueNutrients(t *testing.T) {
	ctx := testContext(t, `<html><body><div id="portion"><ul>
	<li><p class="body-2 bold m-0">Énergie (kJ)</p><p class="body-2 regular m-0">2 467kJ</p></li>
	<li><p class="body-2 bold m-0">Énergie (kCal)</p><p class="body-2 regular m-0">589kCal</p></li>
	<li><p class="body-2 bold m-0">Matières grasses</p><p class="body-2 regular m-0">23,89g</p></li>
	<li><p class="body-2 bold m-0">dont acides gras saturés</p><p class="body-2 regular m-0">7,02g</p></li>
	<li><p class="body-2 bold m-0">Glucides</p><p class="body-2 regular m-0">50,58g</p></li>
	<li><p class="body-2 bold m-0">dont sucre</p><p class="body-2 regular m-0">0,40g</p></li>
	<li><p class="body-2 bold m-0">Fibres</p><p class="body-2 regular m-0">6,99g</p></li>
	<li><p class="body-2 bold m-0">Protéines</p><p class="body-2 regular m-0">38,65g</p></li>
	<li><p class="body-2 bold m-0">Sel</p><p class="body-2 regular m-0">0,38g</p></li>
	</ul></div></body></html>`)

	want := map[string]string{
		"calories":            "589kCal",
		"fatContent":          "23,89g",
		"saturatedFatContent": "7,02g",
		"carbohydrateContent": "50,58g",
		"sugarContent":        "0,40g",
		"fiberContent":        "6,99g",
		"proteinContent":      "38,65g",
	}
	if got := quiToqueNutrients(ctx); !reflect.DeepEqual(got, want) {
		t.Fatalf("nutrients = %#v, want %#v", got, want)
	}
}

func TestQuiToqueKeywords(t *testing.T) {
	ctx := testContext(t, `<html><body><div id="product-tags">
	<span class="badge chip small mb-1 neutral"> Kids friendly </span>
	<span class="badge chip small mb-1 neutral"> Valeur sûre </span>
	<span class="badge chip small mb-1 neutral">Tradition</span>
	<span class="not-a-badge">ignored</span>
	</div></body></html>`)
	want := []string{"Kids friendly", "Valeur sûre", "Tradition"}
	if got := quiToqueKeywords(ctx); !reflect.DeepEqual(got, want) {
		t.Fatalf("keywords = %#v, want %#v", got, want)
	}
}

func TestQuiToqueIngredientsAndYields(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<div id="ingredients">
		<div><p class="regular body-2 d-inline-block m-0 mb-1">2 personnes</p></div>
		<ul class="ingredient-list"><li><span class="bold">4x</span> gousse d'ail</li></ul>
	</div>
	<ul class="kitchen-list"><li>sel</li><li>poivre</li></ul>
	</body></html>`)

	wantIngredients := []string{"4x gousse d'ail", "sel", "poivre"}
	if got := quiToqueIngredients(ctx); !reflect.DeepEqual(got, wantIngredients) {
		t.Fatalf("ingredients = %#v, want %#v", got, wantIngredients)
	}
	value, handled, err := quiToqueYields(ctx)
	if err != nil || !handled {
		t.Fatalf("yields: handled=%v err=%v", handled, err)
	}
	if value != "2 servings" {
		t.Fatalf("yields = %#v, want %q", value, "2 servings")
	}
}

func TestQuiToqueImage(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<div class="image h-100"><img src="https://example.com/cover.webp" data-gtm-image="https://example.com/2x.webp"></div>
	</body></html>`)
	if got := quiToqueImage(ctx); got != "https://example.com/cover.webp" {
		t.Fatalf("image = %#v", got)
	}
}
