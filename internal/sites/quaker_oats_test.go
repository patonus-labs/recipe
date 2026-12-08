package sites

import (
	"reflect"
	"testing"
)

func TestQuakerOatsIngredientsExtractQuantity(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<div id="x_lblIngredients">
		<ul>
			<li><span class="quantity">1/2 cup</span> flour</li>
			<li><span class="quantity">2 </span><em>large</em> eggs</li>
			<li>  pinch   salt </li>
		</ul>
	</div>
	</body></html>`)
	value, handled, err := quakerOatsScraper.Fields["ingredients"](ctx)
	if err != nil || !handled {
		t.Fatalf("ingredients: handled=%v err=%v", handled, err)
	}
	want := []string{"1/2 cup flour", "2 large eggs", "pinch salt"}
	if !reflect.DeepEqual(value, want) {
		t.Fatalf("ingredients = %#v, want %#v", value, want)
	}
}

func TestQuakerOatsTimesAndYields(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<span id="x_lblCooktime">1 hr 10 min</span>
	<span id="y_lblCooktime">5 min</span>
	<span id="x_lblServings"> 4 </span>
	</body></html>`)
	cases := []struct {
		field string
		want  any
	}{
		{"prep_time", 70},
		{"cook_time", 5},
		{"total_time", 75},
		{"yields", "4 servings"},
	}
	for _, tc := range cases {
		value, handled, err := quakerOatsScraper.Fields[tc.field](ctx)
		if err != nil || !handled {
			t.Fatalf("%s: handled=%v err=%v", tc.field, handled, err)
		}
		if !reflect.DeepEqual(value, tc.want) {
			t.Fatalf("%s = %#v, want %#v", tc.field, value, tc.want)
		}
	}
}

func TestQuakerOatsTimesRequireTwoSpans(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<span id="x_lblCooktime">10 min</span>
	</body></html>`)
	for _, field := range []string{"prep_time", "cook_time", "total_time"} {
		value, handled, err := quakerOatsScraper.Fields[field](ctx)
		if err != nil || !handled {
			t.Fatalf("%s: handled=%v err=%v", field, handled, err)
		}
		if value != 0 {
			t.Fatalf("%s = %#v, want 0", field, value)
		}
	}
}

func TestQuakerOatsTitleDescriptionAndInstructions(t *testing.T) {
	ctx := testContext(t, `<html><head>
	<title>PB&amp;J Smoothie Recipe | Quaker Oats</title>
	<meta name="description" content="PB&amp;amp;J &amp;nbsp; smoothie">
	</head><body>
	<div class="CookingContent">
		<ul class="cook-desc">
			<li> Blend   the oats. </li>
			<li>Serve.</li>
		</ul>
	</div>
	</body></html>`)

	cases := []struct {
		field string
		want  any
	}{
		{"title", "PB&J Smoothie"},
		{"description", "PB&J smoothie"},
		{"instructions", "Blend the oats.\nServe."},
		{"author", "The Quaker Oats Company"},
		{"language", "en-US"},
	}
	for _, tc := range cases {
		value, handled, err := quakerOatsScraper.Fields[tc.field](ctx)
		if err != nil || !handled {
			t.Fatalf("%s: handled=%v err=%v", tc.field, handled, err)
		}
		if !reflect.DeepEqual(value, tc.want) {
			t.Fatalf("%s = %#v, want %#v", tc.field, value, tc.want)
		}
	}
}

func TestQuakerOatsInstructionsWithoutContainer(t *testing.T) {
	ctx := testContext(t, `<html><body><p>No steps</p></body></html>`)
	value, handled, err := quakerOatsScraper.Fields["instructions"](ctx)
	if err != nil || !handled {
		t.Fatalf("instructions: handled=%v err=%v", handled, err)
	}
	if value != nil {
		t.Fatalf("instructions = %#v, want nil", value)
	}
}
