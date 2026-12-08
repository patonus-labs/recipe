package sites

import (
	"reflect"
	"testing"

	"github.com/patonus-labs/recipe/internal/dom"
	"github.com/patonus-labs/recipe/internal/grouping"
	"github.com/patonus-labs/recipe/internal/schema"
)

func p5s1Context(t *testing.T, body, schemaJSON string) *Context {
	t.Helper()
	html := "<html><head></head><body>" + body + "</body></html>"
	if schemaJSON != "" {
		html = `<!doctype html><html><head><script type="application/ld+json">` + schemaJSON + `</script></head><body>` + body + `</body></html>`
	}
	return p5s1ContextHTML(t, html)
}

func p5s1ContextHTML(t *testing.T, html string) *Context {
	t.Helper()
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

func p5s1Field(t *testing.T, scraper *Scraper, field string, ctx *Context) any {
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

func p5s1Check(t *testing.T, got, want any) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v, want %#v", got, want)
	}
}

func TestP5S1FitMenCookFields(t *testing.T) {
	body := `<div class="fmc_total"><span class="fmc_amount">1 hr 15 min</span></div>
<div class="fmc_nos"># of servings<span>6</span></div>
<div class="fmc_grid_cat"><a>Dinner</a><a>Dinner</a><a>Quick</a></div>
<div class="fmc_ingredients"><ul>
<li>1 cup flour</li>
<li><strong>Topping</strong><ul><li>1/2 cup sugar</li></ul></li>
</ul></div>
<div class="rc_steps"><li class="rc_step">Mix <b>well</b>.</li><li class="rc_step"> Bake. </li></div>
<div class="fmc_macros">
<div class="fmc_macro fmc_macro_cals">Calories<span>306cal</span></div>
<div class="fmc_macro">Protein<span>32g</span></div>
<div class="fmc_macro">Sodium<span>540mg</span></div>
<div class="fmc_macro">Sugar<span>abc</span></div>
</div>`
	ctx := p5s1Context(t, body, "")
	p5s1Check(t, p5s1Field(t, fitMenCookScraper, "total_time", ctx), 75)
	p5s1Check(t, p5s1Field(t, fitMenCookScraper, "yields", ctx), "6 servings")
	p5s1Check(t, p5s1Field(t, fitMenCookScraper, "category", ctx), "Dinner, Quick")
	p5s1Check(t, p5s1Field(t, fitMenCookScraper, "ingredients", ctx), []string{"1 cup flour", "1/2 cup sugar"})
	p5s1Check(t, p5s1Field(t, fitMenCookScraper, "instructions", ctx), "Mix well .\nBake.")
	p5s1Check(t, p5s1Field(t, fitMenCookScraper, "nutrients", ctx), map[string]string{
		"calories":       "306",
		"proteinContent": "32 g",
		"sodiumContent":  "540 mg",
		"sugarContent":   "abc",
	})

	fallback := `<h4>Ingredients for 4 servings</h4>
<ul class="fmc_instacart_list">
<li>1 apple<button>Add</button><span class="product_price">$2</span></li>
<li>a</li>
<li>1 apple</li>
</ul>`
	ctx = p5s1Context(t, fallback, "")
	p5s1Check(t, p5s1Field(t, fitMenCookScraper, "yields", ctx), "4 servings")
	p5s1Check(t, p5s1Field(t, fitMenCookScraper, "ingredients", ctx), []string{"1 apple"})

	steps := `<div class="fmc_recipe_the_content"><div class="fmc_step_wrap"><div class="fmc_step_content">First <b>step</b>.</div></div><div class="fmc_step_wrap"><div class="fmc_step_content">Second.</div></div></div>`
	ctx = p5s1Context(t, steps, "")
	p5s1Check(t, p5s1Field(t, fitMenCookScraper, "instructions", ctx), "First step .\nSecond.")
}

func TestP5S1KuchynaLidlaGroups(t *testing.T) {
	schemaJSON := `{"@context":"https://schema.org","@type":"Recipe","recipeIngredient":"Suroviny\n\n\n\nŠpízy\n\n\n\n\t1 cup flour\n\n\t2 eggs\n\n\n\nSalsa\n\n\n\n\t1 tomato"}`
	ctx := p5s1Context(t, "", schemaJSON)
	p5s1Check(t, p5s1Field(t, kuchynaLidlaScraper, "ingredient_groups", ctx), []grouping.Group{
		{Ingredients: []string{"1 cup flour", "2 eggs"}, Purpose: "Špízy"},
		{Ingredients: []string{"1 tomato"}, Purpose: "Salsa"},
	})
	p5s1Check(t, p5s1Field(t, kuchynaLidlaScraper, "ingredients", ctx), []string{"1 cup flour", "2 eggs", "1 tomato"})

	single := `{"@context":"https://schema.org","@type":"Recipe","recipeIngredient":"Serves 2\n\n\t1 cup flour\n\n\t2 eggs"}`
	ctx = p5s1Context(t, "", single)
	p5s1Check(t, p5s1Field(t, kuchynaLidlaScraper, "ingredient_groups", ctx), []grouping.Group{
		{Ingredients: []string{"Serves 2", "", "\t1 cup flour", "", "\t2 eggs"}},
	})
}

func TestP5S1KuchynaLidlaDerivedFields(t *testing.T) {
	schemaJSON := `{"@context":"https://schema.org","@type":"Recipe","recipeYield":"6","recipeCategory":" Hlavné jedlá ","recipeInstructions":"A\n\n\n\nB\n\nC"}`
	html := `<!doctype html><html lang="sk"><head><script type="application/ld+json">` + schemaJSON + `</script></head><body></body></html>`
	ctx := p5s1ContextHTML(t, html)
	p5s1Check(t, p5s1Field(t, kuchynaLidlaScraper, "category", ctx), "Hlavné jedlá")
	p5s1Check(t, p5s1Field(t, kuchynaLidlaScraper, "yields", ctx), "6 porcií")
	p5s1Check(t, p5s1Field(t, kuchynaLidlaScraper, "instructions_list", ctx), []string{"A", "B C"})
	p5s1Check(t, p5s1Field(t, kuchynaLidlaScraper, "language", ctx), "sk")
}

func TestP5S1LekkerEnSimpelFields(t *testing.T) {
	body := `<meta name="author" content="Test Author">
<h1 class="hero__title"> Tasty  Dish </h1>
<div class="recipe__necessities"><ul>
<li><span class="value">2</span><span class="measure">cups</span><span class="ingredient">flour</span><span class="description">sifted</span></li>
<li>3 eggs</li>
</ul></div>
<p><strong>Bereidingswijze:</strong></p>
<p>Step <b>one</b> ignored.</p>`
	ctx := p5s1Context(t, body, "")
	p5s1Check(t, p5s1Field(t, lekkerEnSimpelScraper, "author", ctx), "Test Author")
	p5s1Check(t, p5s1Field(t, lekkerEnSimpelScraper, "title", ctx), "Tasty Dish")
	p5s1Check(t, p5s1Field(t, lekkerEnSimpelScraper, "ingredients", ctx), []string{"2 cups flour (sifted)", "3 eggs"})
	p5s1Check(t, p5s1Field(t, lekkerEnSimpelScraper, "instructions", ctx), "Step")
	p5s1Check(t, p5s1Field(t, lekkerEnSimpelScraper, "description", ctx), "")

	heading := `<h2 class="wp-block-heading">Steps</h2><p>One.</p><p>Two.</p><p><strong>End</strong></p><p>Ignored.</p>`
	ctx = p5s1Context(t, heading, "")
	p5s1Check(t, p5s1Field(t, lekkerEnSimpelScraper, "instructions", ctx), "One.\nTwo.")

	regexBranch := `<p><strong>Bereidingswijze:<br/></strong>Step one.<br/>Step two.</p>`
	ctx = p5s1Context(t, regexBranch, "")
	p5s1Check(t, p5s1Field(t, lekkerEnSimpelScraper, "instructions", ctx), "Bereidingswijze:\nStep one.\nStep two.")

	headerList := `<p>Benodigdheden:</p><ul><li>1 egg</li><li> 2 cups flour </li></ul>`
	ctx = p5s1Context(t, headerList, "")
	p5s1Check(t, p5s1Field(t, lekkerEnSimpelScraper, "ingredients", ctx), []string{"1 egg", "2 cups flour"})

	schemaJSON := `{"@context":"https://schema.org","@type":"Recipe","recipeIngredient":["1 cup flour"],"recipeInstructions":"Schema step."}`
	ctx = p5s1Context(t, body, schemaJSON)
	p5s1Check(t, p5s1Field(t, lekkerEnSimpelScraper, "ingredients", ctx), []string{"1 cup flour"})
	p5s1Check(t, p5s1Field(t, lekkerEnSimpelScraper, "instructions", ctx), "Schema step.")
}

func TestP5S1BudapestCookingClassFields(t *testing.T) {
	body := `<div class="fusion-text"><p><img class="wp-image-5808" data-orig-src="big.jpg" src="small.jpg"></p></div>
<div class="wprm-recipe-ingredients-container">
<div class="wprm-recipe-ingredient-group">
<div class="wprm-recipe-ingredient-group-name">For the dough</div>
<li class="wprm-recipe-ingredient"><span class="wprm-recipe-ingredient-amount">1</span><span class="wprm-recipe-ingredient-unit">cup</span><span class="wprm-recipe-ingredient-name">flour</span><span class="wprm-recipe-ingredient-notes">sifted</span></li>
</div>
<div class="wprm-recipe-ingredient-group"></div>
<li class="wprm-recipe-ingredient"><span class="wprm-recipe-ingredient-name">2 eggs</span></li>
</div>`
	ctx := p5s1Context(t, body, "")
	p5s1Check(t, p5s1Field(t, budapestCookingClassScraper, "image", ctx), "big.jpg")
	p5s1Check(t, p5s1Field(t, budapestCookingClassScraper, "ingredients", ctx), []string{"1 cup flour (sifted)", "2 eggs"})
	p5s1Check(t, p5s1Field(t, budapestCookingClassScraper, "ingredient_groups", ctx), []grouping.Group{
		{Ingredients: []string{"1 cup flour (sifted)", "2 eggs"}, Purpose: "For the dough"},
	})

	ctx = p5s1Context(t, `<div class="fusion-text"><p><img src="fallback.jpg"></p></div>`, "")
	p5s1Check(t, p5s1Field(t, budapestCookingClassScraper, "image", ctx), "fallback.jpg")
}

func TestP5S1PaulaDeenFields(t *testing.T) {
	html := `<!doctype html><html><head><script type="application/ld+json">{"@context":"https://schema.org","@type":"Recipe","recipeCuisine":"Southern","description":"Schema description","aggregateRating":{"@type":"AggregateRating","ratingValue":4.5}};</script></head><body>
<div class="full-description"> Full <b>description</b>. </div>
<section class="directions"><div class="directions__content"><p>Step one.</p><p> </p><p>Step two.</p></div></section>
</body></html>`
	ctx := p5s1ContextHTML(t, html)
	p5s1Check(t, p5s1Field(t, paulaDeenScraper, "cuisine", ctx), "Southern")
	p5s1Check(t, p5s1Field(t, paulaDeenScraper, "ratings", ctx), 4.5)
	p5s1Check(t, p5s1Field(t, paulaDeenScraper, "description", ctx), "Full description.")
	p5s1Check(t, p5s1Field(t, paulaDeenScraper, "instructions", ctx), "Step one.\nStep two.")

	html = `<!doctype html><html><head><script type="application/ld+json">{"@context":"https://schema.org","@type":"Recipe","description":"Schema description"};</script></head><body></body></html>`
	ctx = p5s1ContextHTML(t, html)
	p5s1Check(t, p5s1Field(t, paulaDeenScraper, "description", ctx), "Schema description")
	if _, _, err := paulaDeenScraper.Fields["cuisine"](ctx); err == nil {
		t.Fatal("cuisine error = nil, want unavailable")
	}
	p5s1Check(t, p5s1Field(t, paulaDeenScraper, "ratings", ctx), nil)
}

func TestP5S1WaitroseFields(t *testing.T) {
	body := `<div class="logo"><a href="/">Waitrose &amp; Partners</a></div>
<ul data-testid="ingredients"><li><span>250</span><span>g</span> flour</li></ul>
<ol data-test="method"><li>Step 1</li><li>Mix well.</li><li> </li><li>Bake.</li></ol>`
	ctx := p5s1Context(t, body, "")
	p5s1Check(t, p5s1Field(t, waitroseScraper, "site_name", ctx), "Waitrose & Partners")
	p5s1Check(t, p5s1Field(t, waitroseScraper, "ingredients", ctx), []string{"250g flour"})
	p5s1Check(t, p5s1Field(t, waitroseScraper, "instructions", ctx), "Mix well.\nBake.")
	p5s1Check(t, p5s1Field(t, waitroseScraper, "author", ctx), "Waitrose")

	ctx = p5s1Context(t, `<div class="logo"><span>Logo</span></div>`, "")
	p5s1Check(t, p5s1Field(t, waitroseScraper, "site_name", ctx), "")
	ctx = p5s1Context(t, `<div class="nothing"></div>`, "")
	p5s1Check(t, p5s1Field(t, waitroseScraper, "site_name", ctx), "Waitrose")
}
