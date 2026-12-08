package sites

import (
	"math"
	"reflect"
	"testing"

	"github.com/patonus-labs/recipe/internal/grouping"
)

func TestUSAPearsNutrientsStripsLabelsAndCorrectsKeys(t *testing.T) {
	ctx := testContext(t, `<html><body>
<ul itemprop="nutrition">
	<li itemprop="servingSize"><strong>Serving Size: </strong>1 Pear</li>
	<li itemprop="calories"><strong>Calories: </strong>230</li>
	<li itemprop="carbohydrates"><strong>Carbohydrates: </strong>34g</li>
	<li itemprop="protein"><strong>Protein: </strong>5g</li>
	<li itemprop="fat">9g</li>
</ul>
</body></html>`)
	value, handled, err := usaPearsNutrients(ctx)
	if err != nil || !handled {
		t.Fatalf("nutrients: handled=%v err=%v", handled, err)
	}
	want := map[string]string{
		"servingSize":         "1 Pear",
		"calories":            "230",
		"carbohydrateContent": "34g",
		"proteinContent":      "5g",
		"fatContent":          "9g",
	}
	if !reflect.DeepEqual(value, want) {
		t.Fatalf("nutrients = %#v, want %#v", value, want)
	}
}

func TestUSAPearsNutrientsMissingContainerIsUnavailable(t *testing.T) {
	if _, _, err := usaPearsNutrients(testContext(t, `<html><body></body></html>`)); err == nil {
		t.Fatal("nutrients error = nil, want unavailable")
	}
}

func TestUSAPearsRatingsUsesAllRatingElementsAsDivisor(t *testing.T) {
	ctx := testContext(t, `<html><body>
<p class="comment-rating"><img src="/5-star.svg"></p>
<p class="comment-rating">No image</p>
<p class="comment-rating">No image</p>
</body></html>`)
	value, handled, err := usaPearsRatings(ctx)
	if err != nil || !handled {
		t.Fatalf("ratings: handled=%v err=%v", handled, err)
	}
	got, ok := value.(float64)
	if !ok {
		t.Fatalf("ratings = %#v, want float64", value)
	}
	if math.Abs(got-1.67) > 1e-9 {
		t.Fatalf("ratings = %v, want 1.67", got)
	}
}

func TestUSAPearsRatingsAbsent(t *testing.T) {
	value, handled, err := usaPearsRatings(testContext(t, `<html><body></body></html>`))
	if err != nil || !handled {
		t.Fatalf("ratings: handled=%v err=%v", handled, err)
	}
	if value != nil {
		t.Fatalf("ratings = %#v, want nil", value)
	}
}

func TestUSAPearsTotalTimeReadsLegendParentValue(t *testing.T) {
	ctx := testContext(t, `<html><body>
<div class="recipe-value-container">
	<div class="recipe-value-data">10</div>
	<div class="recipe-legend">Prep Time</div>
</div>
<div class="recipe-value-container">
	<div class="recipe-value-data">1hr 30min</div>
	<div class="recipe-legend">Cook Time</div>
</div>
<div class="recipe-value-container">
	<div class="recipe-value-data">8</div>
	<div class="recipe-legend servings">Servings</div>
</div>
</body></html>`)
	value, handled, err := usaPearsTotalTime(ctx)
	if err != nil || !handled {
		t.Fatalf("total_time: handled=%v err=%v", handled, err)
	}
	if value != 100 {
		t.Fatalf("total_time = %#v, want 100", value)
	}
}

func TestUSAPearsAuthorFallsBackToTwitterMeta(t *testing.T) {
	ctx := testContext(t, `<html><head>
<meta name="twitter:label1" content="Written by">
<meta name="twitter:data1" content="Ada Cook">
</head><body></body></html>`)
	value, handled, err := usaPearsAuthor(ctx)
	if err != nil || !handled {
		t.Fatalf("author: handled=%v err=%v", handled, err)
	}
	if value != "Ada Cook" {
		t.Fatalf("author = %#v, want Ada Cook", value)
	}

	ctx = testContext(t, `<html><head>
<meta name="twitter:label1" content="Something else">
<meta name="twitter:data1" content="Ada Cook">
</head><body></body></html>`)
	value, _, _ = usaPearsAuthor(ctx)
	if value != "" {
		t.Fatalf("author with wrong label = %#v, want empty", value)
	}
}

func TestUSAPearsIngredientGroupsUseBoldHeadings(t *testing.T) {
	ctx := testContext(t, `<html><body>
<ul>
	<li itemprop="ingredients"><strong>For the topping</strong></li>
	<li itemprop="ingredients">1 cup cream</li>
	<li itemprop="ingredients">2 pears</li>
</ul>
</body></html>`)
	value, handled, err := usaPearsIngredientGroups(ctx)
	if err != nil || !handled {
		t.Fatalf("ingredient_groups: handled=%v err=%v", handled, err)
	}
	want := []grouping.Group{{Ingredients: []string{"1 cup cream", "2 pears"}, Purpose: "For the topping"}}
	if !reflect.DeepEqual(value, want) {
		t.Fatalf("ingredient_groups = %#v, want %#v", value, want)
	}
}
