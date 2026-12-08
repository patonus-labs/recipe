package sites

import (
	"reflect"
	"testing"

	"github.com/patonus-labs/recipe/internal/opengraph"
)

func flavorsByLinbieField(t *testing.T, ctx *Context, field string) (any, bool) {
	t.Helper()
	fn := flavorsByLinbieScraper.Fields[field]
	if fn == nil {
		t.Fatalf("missing field %q", field)
	}
	value, handled, err := fn(ctx)
	if err != nil {
		t.Fatalf("%s: %v", field, err)
	}
	return value, handled
}

func TestFlavorsByLinbieServingsTimeParagraph(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<h2>🍽 Servings &amp; Time</h2>
	<p><strong>Serves:</strong> 6-8<br><strong>Prep time:</strong> 20 minutes<br><strong>Cook time:</strong> 8 hours on low or 4 hours on high</p>
	</body></html>`)

	total, handled := flavorsByLinbieField(t, ctx, "total_time")
	if !handled || total != 500 {
		t.Fatalf("total_time = %#v handled=%v, want 500", total, handled)
	}
	prep, _ := flavorsByLinbieField(t, ctx, "prep_time")
	if prep != 20 {
		t.Fatalf("prep_time = %#v, want 20", prep)
	}
	cook, _ := flavorsByLinbieField(t, ctx, "cook_time")
	if cook != 480 {
		t.Fatalf("cook_time = %#v, want 480", cook)
	}
	yields, _ := flavorsByLinbieField(t, ctx, "yields")
	if yields != "8 servings" {
		t.Fatalf("yields = %#v, want 8 servings", yields)
	}
}

func TestFlavorsByLinbieInlineServingsParagraph(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<p>Serves: 4 | Total Time: 35 minutes</p>
	</body></html>`)

	total, _ := flavorsByLinbieField(t, ctx, "total_time")
	if total != 35 {
		t.Fatalf("total_time = %#v, want 35", total)
	}
	for _, field := range []string{"prep_time", "cook_time"} {
		value, handled := flavorsByLinbieField(t, ctx, field)
		if !handled || value != nil {
			t.Fatalf("%s = %#v handled=%v, want nil true", field, value, handled)
		}
	}
	yields, _ := flavorsByLinbieField(t, ctx, "yields")
	if yields != "4 servings" {
		t.Fatalf("yields = %#v, want 4 servings", yields)
	}
}

func TestFlavorsByLinbieHeadingTimes(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<h2>Makes</h2><p>4 servings</p>
	<h2>Total Time</h2><p>35 minutes</p>
	<h2>Macros (Per Serving)</h2><p>Calories: 365</p>
	</body></html>`)

	total, _ := flavorsByLinbieField(t, ctx, "total_time")
	if total != 35 {
		t.Fatalf("total_time = %#v, want 35", total)
	}
	yields, _ := flavorsByLinbieField(t, ctx, "yields")
	if yields != "4 servings" {
		t.Fatalf("yields = %#v, want 4 servings", yields)
	}
}

func TestFlavorsByLinbieNormalizeTimePhrase(t *testing.T) {
	cases := map[string]string{
		"8 hours on low or 4 hours on high": "8 hours",
		"20-25 minutes":                     "25 minutes",
		"12–15 minutes":                     "15 minutes",
		"2-3 minutes on medium heat":        "3 minutes",
		"35 minutes":                        "35 minutes",
	}
	for input, want := range cases {
		if got := flavorsByLinbieNormalizeTimePhrase(input); got != want {
			t.Fatalf("normalizeTimePhrase(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestFlavorsByLinbieIngredientsSkipOtherSections(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<h2>🛒 What You&rsquo;ll Need</h2>
	<h3>For the Chicken:</h3>
	<ul><li>1.5 lbs chicken thighs</li><li>2 tablespoons olive oil</li></ul>
	<h3>For Serving:</h3>
	<ul><li>4 pita breads</li></ul>
	<h2>🔧 Tools You&rsquo;ll Need</h2>
	<ul><li>Sheet pan</li></ul>
	</body></html>`)

	value, handled := flavorsByLinbieField(t, ctx, "ingredients")
	if !handled {
		t.Fatal("ingredients not handled")
	}
	want := []string{"1.5 lbs chicken thighs", "2 tablespoons olive oil", "4 pita breads"}
	if !reflect.DeepEqual(value, want) {
		t.Fatalf("ingredients = %#v, want %#v", value, want)
	}
}

func TestFlavorsByLinbieInstructionsAndDescription(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<div class="entry-content">
		<p>Serves: 4 | Total Time: 35 minutes</p>
		<p>This is one of those recipes I come back to <em>again and again</em>. It&rsquo;s quick.</p>
		<h2>How to Make Sheet Pan Chicken</h2>
		<h3>Step 1</h3>
		<p>Heat the oven.</p>
		<figure><img src="x"></figure>
		<p>Roast the chicken.</p>
		<h2>Leftovers</h2>
		<p>Store it.</p>
	</div>
	</body></html>`)

	description, _ := flavorsByLinbieField(t, ctx, "description")
	wantDescription := "This is one of those recipes I come back to again and again. It’s quick."
	if description != wantDescription {
		t.Fatalf("description = %q, want %q", description, wantDescription)
	}

	instructions, _ := flavorsByLinbieField(t, ctx, "instructions")
	wantInstructions := "Heat the oven.\nRoast the chicken."
	if instructions != wantInstructions {
		t.Fatalf("instructions = %q, want %q", instructions, wantInstructions)
	}
}

func TestFlavorsByLinbieAuthorFallbacks(t *testing.T) {
	ctx := testContext(t, `<html><body><a href="/author/linbiepham/"> Linbie Pham </a></body></html>`)
	author, _ := flavorsByLinbieField(t, ctx, "author")
	if author != "Linbie Pham" {
		t.Fatalf("author = %#v", author)
	}

	ctx = testContext(t, `<html><body><p>No author link.</p></body></html>`)
	author, _ = flavorsByLinbieField(t, ctx, "author")
	if author != "Flavors By Linbie" {
		t.Fatalf("fallback author = %#v", author)
	}
}

func TestFlavorsByLinbieImageFallsBackToOpenGraph(t *testing.T) {
	ctx := testContext(t, `<html><head>
	<meta property="og:image" content="https://example.com/og.jpg">
	</head><body></body></html>`)
	og, err := opengraph.Parse([]byte(`<html><head><meta property="og:image" content="https://example.com/og.jpg"></head><body></body></html>`), "https://example.com/recipe")
	if err != nil {
		t.Fatal(err)
	}
	ctx.OpenGraph = og

	image, handled := flavorsByLinbieField(t, ctx, "image")
	if !handled || image != "https://example.com/og.jpg" {
		t.Fatalf("image = %#v handled=%v", image, handled)
	}
}

func TestFlavorsByLinbieImagePrefersSchema(t *testing.T) {
	ctx := testContext(t, `<html><head>
	<script type="application/ld+json">{"@context":"https://schema.org","@type":"Recipe","name":"x","image":"https://example.com/schema.jpg"}</script>
	<meta property="og:image" content="https://example.com/og.jpg">
	</head><body></body></html>`)

	image, _ := flavorsByLinbieField(t, ctx, "image")
	if image != "https://example.com/schema.jpg" {
		t.Fatalf("image = %#v", image)
	}
}
