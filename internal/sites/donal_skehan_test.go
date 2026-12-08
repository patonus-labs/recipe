package sites

import (
	"reflect"
	"testing"

	"github.com/patonus-labs/recipe/internal/grouping"
)

func TestDonalSkehanIngredientsSkipHeadings(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<div class="tab-pane fade show active" id="metric">
		<p><span>1 cup flour</span></p>
		<p><strong>For the dough:</strong></p>
		<p><span>2</span> <em>large</em> eggs</p>
		<p><strong>Note</strong></p>
		<p><span> </span></p>
	</div>
	</body></html>`)
	value, handled, err := donalSkehanScraper.Fields["ingredients"](ctx)
	if err != nil || !handled {
		t.Fatalf("ingredients: handled=%v err=%v", handled, err)
	}
	want := []string{"1 cup flour", "2 large eggs", "Note"}
	if !reflect.DeepEqual(value, want) {
		t.Fatalf("ingredients = %#v, want %#v", value, want)
	}
}

func TestDonalSkehanIngredientGroups(t *testing.T) {
	ctx := testContext(t, `<html><head><script type="application/ld+json">
	{"@context":"https://schema.org","@type":"Recipe","name":"Cake",
	 "recipeIngredient":["1 cup flour","2 eggs","1 cup sugar"],"recipeInstructions":[]}
	</script></head><body>
	<div class="tab-pane fade show active" id="metric">
		<p><span>1 cup flour</span></p>
		<p><span>2 eggs</span></p>
		<p><strong>For the sauce:</strong></p>
		<p><span>1 cup sugar</span></p>
	</div>
	</body></html>`)
	value, _, err := donalSkehanScraper.Fields["ingredients"](ctx)
	if err != nil {
		t.Fatal(err)
	}
	ctx.Ingredients = value.([]string)

	value, handled, err := donalSkehanScraper.Fields["ingredient_groups"](ctx)
	if err != nil || !handled {
		t.Fatalf("ingredient_groups: handled=%v err=%v", handled, err)
	}
	want := []grouping.Group{
		{Ingredients: []string{"1 cup flour", "2 eggs"}},
		{Ingredients: []string{"1 cup sugar"}, Purpose: "For the sauce:"},
	}
	if !reflect.DeepEqual(value, want) {
		t.Fatalf("ingredient_groups = %+v, want %+v", value, want)
	}
}

func TestDonalSkehanMetadataAndLists(t *testing.T) {
	ctx := testContext(t, `<html><head>
	<title> Dish - Site </title>
	<meta name="description" content="A &amp; B">
	</head><body>
	<img class="img-fluid" alt="Author Name">
	<img class="img-fluid shadow" src="/image.jpg">
	<h6 class="catColour dk-label">dinner</h6>
	<ul>
		<li class="list-inline-item mb-2"><img alt="serves">Serves 4</li>
		<li class="list-inline-item mb-2"><img alt="time">1 hour 30 minutes + marinating time</li>
		<li class="list-inline-item mb-2"><img alt="time">45 mins</li>
	</ul>
	<div class="need"><p>Oven</p><p>&nbsp;</p></div>
	<ul id="tag"><li class="list-inline-item mb-2">Dinner</li></ul>
	<div class="recipe steps container-fluid">
		<ul>
			<li class="list-group-item"> Step one </li>
			<li class="list-group-item">Step two</li>
		</ul>
	</div>
	</body></html>`)

	cases := []struct {
		field string
		want  any
	}{
		{"author", "Author Name"},
		{"category", "dinner"},
		{"description", "A & B"},
		{"equipment", []string{"Oven"}},
		{"image", "/image.jpg"},
		{"instructions", "Step one\nStep two"},
		{"keywords", []string{"Dinner"}},
		{"site_name", "Donal Skehan"},
		{"title", " Dish - Site "},
		{"total_time", 90},
		{"yields", "4 servings"},
	}
	for _, tc := range cases {
		value, handled, err := donalSkehanScraper.Fields[tc.field](ctx)
		if err != nil || !handled {
			t.Fatalf("%s: handled=%v err=%v", tc.field, handled, err)
		}
		if !reflect.DeepEqual(value, tc.want) {
			t.Fatalf("%s = %#v, want %#v", tc.field, value, tc.want)
		}
	}
}
