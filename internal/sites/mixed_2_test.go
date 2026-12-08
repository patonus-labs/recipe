package sites

import (
	"reflect"
	"strings"
	"testing"

	"github.com/patonus-labs/recipe/internal/dom"
	"github.com/patonus-labs/recipe/internal/schema"
)

const mixed2RecipeSchema = `{"@context":"https://schema.org","@type":"Recipe","name":"Test"`

func mixed2Context(t *testing.T, body, schemaJSON string) *Context {
	t.Helper()
	html := "<html><body>" + body + "</body></html>"
	if schemaJSON != "" {
		html = `<!doctype html><html><head><script type="application/ld+json">` + schemaJSON + `</script></head><body>` + body + `</body></html>`
	}
	doc, err := dom.Parse([]byte(html))
	if err != nil {
		t.Fatalf("parse DOM: %v", err)
	}
	schemaData, err := schema.Parse([]byte(html))
	if err != nil {
		t.Fatalf("parse schema: %v", err)
	}
	return &Context{HTML: []byte(html), DOM: doc, Schema: schemaData}
}

func mixed2Field(t *testing.T, scraper *Scraper, field string, ctx *Context) any {
	t.Helper()
	fn := scraper.Fields[field]
	if fn == nil {
		t.Fatalf("missing field %q", field)
	}
	value, handled, err := fn(ctx)
	if err != nil {
		t.Fatalf("field %q: %v", field, err)
	}
	if !handled {
		t.Fatalf("field %q was not handled", field)
	}
	return value
}

func TestMixed2AHealthySliceOfLifeIngredients(t *testing.T) {
	body := `<div class="tasty-recipes-ingredients-body"><p> 1 cup <b>flour</b> </p><p>2 eggs</p></div>`
	got := mixed2Field(t, aHealthySliceOfLifeScraper, "ingredients", mixed2Context(t, body, ""))
	want := []string{"1 cup flour", "2 eggs"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ingredients = %#v, want %#v", got, want)
	}

	body = `<div class="tasty-recipes-ingredients-body"></div>`
	schemaJSON := mixed2RecipeSchema + `,"recipeIngredient":["1 cup flour"]}`
	got = mixed2Field(t, aHealthySliceOfLifeScraper, "ingredients", mixed2Context(t, body, schemaJSON))
	want = []string{"1 cup flour"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("fallback ingredients = %#v, want %#v", got, want)
	}
}

func TestMixed2AmericasTestKitchenIngredients(t *testing.T) {
	schemaJSON := mixed2RecipeSchema + `,"recipeIngredient":["1 cup flour , sifted","2 eggs"]}`
	got := mixed2Field(t, americasTestKitchenScraper, "ingredients", mixed2Context(t, "", schemaJSON))
	want := []string{"1 cup flour, sifted", "2 eggs"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ingredients = %#v, want %#v", got, want)
	}
}

func TestMixed2BakeItWithLoveInstructions(t *testing.T) {
	body := `<div class="wprm-recipe-instruction-text">Mix <b>well</b> now.</div><div class="wprm-recipe-instruction-text">Bake.</div>`
	got := mixed2Field(t, bakeItWithLoveScraper, "instructions", mixed2Context(t, body, ""))
	want := "Mix well now.\nBake."
	if got != want {
		t.Fatalf("instructions = %q, want %q", got, want)
	}
}

func TestMixed2BofrostNutrients(t *testing.T) {
	body := `<div class="recipe-nutrations">
<div class="row"><div class="col-6 recipe-nutrations-item">Kalorien:</div><div class="col-6 recipe-nutrations-item">272 kcal</div></div>
<div class="row"><div class="col-6 recipe-nutrations-item">Fett</div><div class="col-6 recipe-nutrations-item">22.5 g</div></div>
<div class="row"><div class="col-6 recipe-nutrations-item">Fett</div></div>
</div>`
	got := mixed2Field(t, bofrostScraper, "nutrients", mixed2Context(t, body, ""))
	want := map[string]string{"calories": "272 kcal", "fatContent": "22.5 g"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("nutrients = %#v, want %#v", got, want)
	}
}

func TestMixed2CookWellNutrients(t *testing.T) {
	body := `<script>self.__next_f.push([1,"{\"calories\":970,\"carbohydrates\":100,\"fat\":60,\"protein\":12}"])</script>`
	got := mixed2Field(t, cookWellScraper, "nutrients", mixed2Context(t, body, ""))
	want := map[string]string{
		"calories":            "970",
		"carbohydrateContent": "100 g",
		"fatContent":          "60 g",
		"proteinContent":      "12 g",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("nutrients = %#v, want %#v", got, want)
	}

	schemaJSON := mixed2RecipeSchema + `,"nutrition":{"@type":"NutritionInformation","calories":"100 calories"}}`
	got = mixed2Field(t, cookWellScraper, "nutrients", mixed2Context(t, "", schemaJSON))
	want = map[string]string{"calories": "100 calories"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("fallback nutrients = %#v, want %#v", got, want)
	}
}

func TestMixed2HalfBakedHarvestInstructions(t *testing.T) {
	schemaJSON := mixed2RecipeSchema + `,"recipeInstructions":[{"@type":"HowToStep","text":"1. Preheat oven.2. Mix batter.3. Bake."}]}`
	got := mixed2Field(t, halfBakedHarvestScraper, "instructions", mixed2Context(t, "", schemaJSON))
	want := "Preheat oven.\nMix batter.\nBake."
	if got != want {
		t.Fatalf("instructions = %q, want %q", got, want)
	}

	schemaJSON = mixed2RecipeSchema + `,"recipeInstructions":[{"@type":"HowToStep","text":"Stir."},{"@type":"HowToStep","text":"Bake."}]}`
	got = mixed2Field(t, halfBakedHarvestScraper, "instructions", mixed2Context(t, "", schemaJSON))
	want = "Stir.\nBake."
	if got != want {
		t.Fatalf("fallback instructions = %q, want %q", got, want)
	}
}

func TestMixed2HomeChefInstructions(t *testing.T) {
	schemaJSON := mixed2RecipeSchema + `,"recipeInstructions":{"itemListElement":[{"name":"Cook","description":"Boil."},{"name":"Serve","description":"Eat."}]}}`
	got := mixed2Field(t, homeChefScraper, "instructions", mixed2Context(t, "", schemaJSON))
	want := "Cook\n\nBoil.\nServe\n\nEat."
	if got != want {
		t.Fatalf("instructions = %q, want %q", got, want)
	}
}

func TestMixed2KingArthurInstructions(t *testing.T) {
	schemaJSON := mixed2RecipeSchema + `,"recipeInstructions":"<p>Step one.</p><p>Step <b>two</b>.</p>"}`
	got := mixed2Field(t, kingArthurScraper, "instructions", mixed2Context(t, "", schemaJSON))
	want := "Step one.\nStep two."
	if got != want {
		t.Fatalf("instructions = %q, want %q", got, want)
	}

	schemaJSON = mixed2RecipeSchema + `,"recipeInstructions":"No paragraphs here."}`
	got = mixed2Field(t, kingArthurScraper, "instructions", mixed2Context(t, "", schemaJSON))
	if got != "No paragraphs here." {
		t.Fatalf("fallback instructions = %q", got)
	}
}

func TestMixed2SmulwebInstructions(t *testing.T) {
	schemaJSON := mixed2RecipeSchema + `,"recipeInstructions":"Do this. Then that.)More."}`
	got := mixed2Field(t, smulwebScraper, "instructions", mixed2Context(t, "", schemaJSON))
	want := "Do this.\nThen that.)\nMore."
	if got != want {
		t.Fatalf("instructions = %q, want %q", got, want)
	}
}

func TestMixed2WellPlatedCuisine(t *testing.T) {
	schemaJSON := mixed2RecipeSchema + `,"recipeCuisine":["Asian","Chinese"]}`
	got := mixed2Field(t, wellPlatedScraper, "cuisine", mixed2Context(t, "", schemaJSON))
	if got != "Asian, Chinese" {
		t.Fatalf("cuisine = %q", got)
	}

	schemaJSON = mixed2RecipeSchema + `,"recipeCuisine":"American"}`
	got = mixed2Field(t, wellPlatedScraper, "cuisine", mixed2Context(t, "", schemaJSON))
	if got != "American" {
		t.Fatalf("single cuisine = %q", got)
	}
}

func TestMixed2DomesticateMeAuthor(t *testing.T) {
	body := `<meta name="author" content="meta author">`
	schemaJSON := mixed2RecipeSchema + `,"author":{"@type":"Person","name":"Serena Wolf"}}`
	got := mixed2Field(t, domesticateMeScraper, "author", mixed2Context(t, body, schemaJSON))
	if got != "Serena Wolf" {
		t.Fatalf("author = %#v", got)
	}

	schemaJSON = mixed2RecipeSchema + `}`
	got = mixed2Field(t, domesticateMeScraper, "author", mixed2Context(t, body, schemaJSON))
	if got != "meta author" {
		t.Fatalf("fallback author = %#v", got)
	}
}

func TestMixed2StaticAndEmptyFields(t *testing.T) {
	tests := []struct {
		name    string
		scraper *Scraper
		field   string
		want    any
	}{
		{"bestrecipes language", bestRecipesScraper, "language", "en-AU"},
		{"chocolatewithgrace site name", chocolateWithGraceScraper, "site_name", "Chocolate with Grace"},
		{"food site name", foodScraper, "site_name", "Food.com"},
		{"innit site name", innitScraper, "site_name", "Innit"},
		{"thevintagemixer site name", theVintageMixerScraper, "site_name", "Vintage Mixer"},
		{"davidlebovitz total time", davidLebovitzScraper, "total_time", nil},
		{"postpunkkitchen total time", postPunkKitchenScraper, "total_time", nil},
		{"steamykitchen ratings", steamyKitchenScraper, "ratings", nil},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := mixed2Field(t, test.scraper, test.field, mixed2Context(t, "", ""))
			if !reflect.DeepEqual(got, test.want) {
				t.Fatalf("%s = %#v, want %#v", test.field, got, test.want)
			}
		})
	}
}

func TestMixed2AttributeFields(t *testing.T) {
	tests := []struct {
		name    string
		scraper *Scraper
		field   string
		body    string
		want    string
	}{
		{
			name:    "epicurious author",
			scraper: epicuriousScraper,
			field:   "author",
			body:    `<a itemprop="author">Claire Saffitz</a>`,
			want:    "Claire Saffitz",
		},
		{
			name:    "mob author",
			scraper: mobScraper,
			field:   "author",
			body:    `<div class="RecipeHero__detailsContainer"><h3>Seema Pankhania</h3></div>`,
			want:    "Seema Pankhania",
		},
		{
			name:    "foodfidelity description",
			scraper: foodFidelityScraper,
			field:   "description",
			body:    `<img data-pin-description="A pin description">`,
			want:    "A pin description",
		},
		{
			name:    "migusto image",
			scraper: migustoScraper,
			field:   "image",
			body:    `<meta property="og:image" content="https://example.com/image.jpg">`,
			want:    "https://example.com/image.jpg",
		},
		{
			name:    "motherthyme site name",
			scraper: motherThymeScraper,
			field:   "site_name",
			body:    `<a rel="home" aria-label="Mother Thyme" href="/">Home</a>`,
			want:    "Mother Thyme",
		},
		{
			name:    "purplecarrot site name",
			scraper: purpleCarrotScraper,
			field:   "site_name",
			body:    `<a href="/" title="Purple Carrot">Home</a>`,
			want:    "Purple Carrot",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := mixed2Field(t, test.scraper, test.field, mixed2Context(t, test.body, ""))
			if got != test.want {
				t.Fatalf("%s = %#v, want %q", test.field, got, test.want)
			}
		})
	}
}

func TestMixed2WPRMInstructionExtraction(t *testing.T) {
	body := `<div class="wprm-recipe-instructions-container"><ul>
<li class="wprm-recipe-instruction"><div class="wprm-recipe-instruction-text">Preheat <b>oven</b>.</div></li>
<li class="wprm-recipe-instruction"><span class="wprm-recipe-instruction-text"></span></li>
<li class="wprm-recipe-instruction">No text div.</li>
<li class="wprm-recipe-instruction"><div class="wprm-recipe-instruction-text">Bake.</div></li>
</ul></div>`
	got := mixed2Field(t, itsNotAboutNutritionScraper, "instructions", mixed2Context(t, body, ""))
	want := "Preheatoven.\nBake."
	if got != want {
		t.Fatalf("itsnotaboutnutrition instructions = %q, want %q", got, want)
	}

	got = mixed2Field(t, sundaySupperMovementScraper, "instructions", mixed2Context(t, body, ""))
	if got != want {
		t.Fatalf("sundaysuppermovement instructions = %q, want %q", got, want)
	}
}

func TestMixed2LeckerInstructions(t *testing.T) {
	body := `<div class="bx-instruction-group">
<div class="bx-instruction-group__instruction-step">1</div><div><p>Step <b>one</b>.</p></div>
<div class="bx-instruction-group__instruction-step">2</div><div><p>Step two.</p></div>
</div>`
	got := mixed2Field(t, leckerScraper, "instructions", mixed2Context(t, body, ""))
	want := "Step one.\nStep two."
	if got != want {
		t.Fatalf("instructions = %q, want %q", got, want)
	}
}

func TestMixed2KaleJunkieInstructions(t *testing.T) {
	body := `<div class="wprm-recipe-instruction-text">One.</div><div class="wprm-recipe-instruction-text">Two.</div>`
	got := mixed2Field(t, kaleJunkieScraper, "instructions", mixed2Context(t, body, ""))
	if got != "One.\nTwo." {
		t.Fatalf("instructions = %#v", got)
	}
}

func TestMixed2SimpleHomeEditInstructionsError(t *testing.T) {
	ctx := mixed2Context(t, "", "")
	value, handled, err := simpleHomeEditScraper.Fields["instructions"](ctx)
	if !handled {
		t.Fatal("instructions was not handled")
	}
	if err == nil {
		t.Fatalf("expected an error, got %#v", value)
	}
	if !strings.Contains(err.Error(), "could not find instructions") {
		t.Fatalf("unexpected error: %v", err)
	}
}
