package sites

import (
	"reflect"
	"testing"

	"github.com/patonus-labs/recipe/internal/dom"
	"github.com/patonus-labs/recipe/internal/opengraph"
	"github.com/patonus-labs/recipe/internal/schema"
)

func p4s8Context(t *testing.T, body, schemaJSON string) *Context {
	t.Helper()
	html := "<html><body>" + body + "</body></html>"
	if schemaJSON != "" {
		html = `<!doctype html><html><head><script type="application/ld+json">` + schemaJSON + `</script></head><body>` + body + `</body></html>`
	}
	return p4s8RawContext(t, html)
}

func p4s8RawContext(t *testing.T, html string) *Context {
	t.Helper()
	doc, err := dom.Parse([]byte(html))
	if err != nil {
		t.Fatalf("parse DOM: %v", err)
	}
	schemaData, err := schema.Parse([]byte(html))
	if err != nil {
		t.Fatalf("parse schema: %v", err)
	}
	og, err := opengraph.Parse([]byte(html), "example.test")
	if err != nil {
		t.Fatalf("parse opengraph: %v", err)
	}
	return &Context{HTML: []byte(html), DOM: doc, Schema: schemaData, OpenGraph: og}
}

func p4s8Field(t *testing.T, scraper *Scraper, field string, ctx *Context) any {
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

func p4s8RecipeSchema(extra string) string {
	return `{"@context":"https://schema.org","@type":"Recipe","name":"Test"` + extra + `}`
}

func p4s8Check(t *testing.T, got, want any) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v, want %#v", got, want)
	}
}

func TestP4S8AldiSuedVueIngredients(t *testing.T) {
	body := `<div class="base-rich-text">Zutaten für 4
<ul><li>4
LANDFREUDE Eier</li><li>200
g
grüne Bohnen</li></ul></div>`
	got := p4s8Field(t, aldiSuedScraper, "ingredients", p4s8Context(t, body, ""))
	p4s8Check(t, got, []string{"4 LANDFREUDE Eier", "200 g grüne Bohnen"})
}

func TestP4S8AldiSuedLegacyAndSchemaFallback(t *testing.T) {
	body := `<ul id="recipeIngredients">
<li><span class="receipe-list-item-text"> LE GUSTO Salz</span></li>
<li><span class="receipe-list-item-text">1 Zwiebel</span></li>
</ul>`
	got := p4s8Field(t, aldiSuedScraper, "ingredients", p4s8Context(t, body, ""))
	p4s8Check(t, got, []string{"LE GUSTO Salz", "1 Zwiebel"})

	schemaJSON := p4s8RecipeSchema(`,"recipeIngredient":["2 eggs"]`)
	got = p4s8Field(t, aldiSuedScraper, "ingredients", p4s8Context(t, "", schemaJSON))
	p4s8Check(t, got, []string{"2 eggs"})
}

func TestP4S8AldiSuedInstructions(t *testing.T) {
	schemaJSON := p4s8RecipeSchema(`,"recipeInstructions":[{"@type":"HowToStep","text":"One\u00ad two"},{"@type":"HowToStep","text":""},{"@type":"HowToStep","text":"Three"}]`)
	got := p4s8Field(t, aldiSuedScraper, "instructions", p4s8Context(t, "", schemaJSON))
	p4s8Check(t, got, "One two\nThree")

	got = p4s8Field(t, aldiSuedScraper, "instructions", p4s8Context(t, "", ""))
	p4s8Check(t, got, "")
}

func TestP4S8HoferUsesAldiSuedFields(t *testing.T) {
	body := `<ul id="recipeIngredients"><li><span class="receipe-list-item-text">100 g Käse</span></li></ul>`
	got := p4s8Field(t, hoferScraper, "ingredients", p4s8Context(t, body, ""))
	p4s8Check(t, got, []string{"100 g Käse"})
}

func TestP4S8CookingLightFields(t *testing.T) {
	body := `<div class="ingredients"><ul>
<li><a href="/x">1/2  cup <b>beans</b></a></li>
<li> 2 eggs </li>
</ul></div>
<div class="recipe-instructions">
<div class="step"><div class="title-text">Step 1</div>
<p>Mix  well.</p></div>
<div class="step">Bake.</div>
</div>`
	ctx := p4s8Context(t, body, "")
	p4s8Check(t, p4s8Field(t, cookingLightScraper, "ingredients", ctx), []string{"1/2 cup beans", "2 eggs"})
	p4s8Check(t, p4s8Field(t, cookingLightScraper, "instructions", ctx), "Step 1 Mix well.\nBake.")
	p4s8Check(t, p4s8Field(t, cookingLightScraper, "ratings", ctx), nil)
}

func TestP4S8DrizzleAndDipFields(t *testing.T) {
	body := `<li class="wprm-recipe-ingredient">
<span class="wprm-recipe-ingredient-amount">1</span>
<span class="wprm-recipe-ingredient-unit">cup</span>
<span class="wprm-recipe-ingredient-name">flour</span>
<span class="wprm-recipe-ingredient-notes">sifted</span>
</li>
<li class="wprm-recipe-ingredient">
<span class="wprm-recipe-ingredient-amount">2</span>
<span class="wprm-recipe-ingredient-name">eggs</span>
</li>
<div class="wprm-recipe-instruction-text">Mix <b>well</b>.</div>
<div class="wprm-recipe-instruction-text">Bake.</div>`
	ctx := p4s8Context(t, body, "")
	p4s8Check(t, p4s8Field(t, drizzleAndDipScraper, "ingredients", ctx), []string{"1 cup flour sifted", "2 eggs"})
	p4s8Check(t, p4s8Field(t, drizzleAndDipScraper, "instructions", ctx), "Mix well.\nBake.")
}

func TestP4S8EthanChlebowskiFields(t *testing.T) {
	ctx := p4s8RawContext(t, `<html><head><meta property="og:description" content="A simple breakfast."></head><body></body></html>`)
	p4s8Check(t, p4s8Field(t, ethanChlebowskiScraper, "description", ctx), "A simple breakfast.")
	p4s8Check(t, p4s8Field(t, ethanChlebowskiScraper, "cuisine", ctx), nil)
	p4s8Check(t, p4s8Field(t, ethanChlebowskiScraper, "ratings", ctx), nil)
}

func TestP4S8ForksOverKnivesFields(t *testing.T) {
	body := `<a href="/contributors/darshana">Darshana <span>Thacker</span></a>
<ul class="add-info"><li>Info</li><li><span>Makes 6 cups</span></li></ul>`
	ctx := p4s8Context(t, body, "")
	p4s8Check(t, p4s8Field(t, forksOverKnivesScraper, "author", ctx), "DarshanaThacker")
	p4s8Check(t, p4s8Field(t, forksOverKnivesScraper, "yields", ctx), "6 cups")
}

func TestP4S8GialloZafferanoIngredients(t *testing.T) {
	body := `<dd class="gz-ingredient"><a>Latte intero</a><span>200 ml</span></dd>
<dd class="gz-ingredient"><a>Baccello di vaniglia</a><span>½</span></dd>
<dd class="gz-ingredient"><a>Sale</a></dd>`
	got := p4s8Field(t, gialloZafferanoScraper, "ingredients", p4s8Context(t, body, ""))
	p4s8Check(t, got, []string{"200 ml Latte intero", "½ Baccello di vaniglia", "Sale"})
}

func TestP4S8GialloZafferanoNutrients(t *testing.T) {
	schemaJSON := p4s8RecipeSchema(`,"nutrition":{"@type":"NutritionInformation","calories":" 312,8 kcal ","fatContent":"22,4 g"}`)
	got := p4s8Field(t, gialloZafferanoScraper, "nutrients", p4s8Context(t, "", schemaJSON))
	p4s8Check(t, got, map[string]string{"calories": "312.8 kcal", "fatContent": "22.4 g"})
}

func TestP4S8KuchniaDomowaFields(t *testing.T) {
	body := `<h2>
  Mizeria
</h2>
<div id="recipe-instructions"><ol><li>Slice cucumbers.</li><li>Mix.</li></ol></div>`
	ctx := p4s8Context(t, body, "")
	p4s8Check(t, p4s8Field(t, kuchniaDomowaScraper, "title", ctx), "Mizeria")
	p4s8Check(t, p4s8Field(t, kuchniaDomowaScraper, "instructions", ctx), "Slice cucumbers.\nMix.")
}

func TestP4S8KuchniaDomowaImage(t *testing.T) {
	body := `<img id="article-img-1" class="article-img" src="data:image/gif;base64,AA">
<img id="article-img-1" class="article-img" src="//cdn.example/hero.jpg">`
	got := p4s8Field(t, kuchniaDomowaScraper, "image", p4s8Context(t, body, ""))
	p4s8Check(t, got, "https://cdn.example/hero.jpg")

	body = `<meta property="og:image" content="http://cdn.example/og.jpg">`
	got = p4s8Field(t, kuchniaDomowaScraper, "image", p4s8Context(t, body, ""))
	p4s8Check(t, got, "http://cdn.example/og.jpg")
}

func TestP4S8NibbleDishSchemaListQuirk(t *testing.T) {
	schemaJSON := p4s8RecipeSchema(`,"recipeIngredient":["one","two"]`)
	ctx := p4s8Context(t, "", schemaJSON)
	p4s8Check(t, p4s8Field(t, nibbleDishScraper, "ingredients", ctx), []string{"one", "two"})
	// Upstream's instructions() calls schema.ingredients(), so a multi-item
	// ingredient list is returned unchanged instead of instructions.
	p4s8Check(t, p4s8Field(t, nibbleDishScraper, "instructions", ctx), []string{"one", "two"})
}

func TestP4S8NibbleDishFallback(t *testing.T) {
	body := `<div class="recipe-ingredients"><ul><li>1 merged</li><li>2 merged</li></ul></div>
<div class="recipe-instructions"><ul><li>First.</li><li>Second.</li></ul></div>`
	schemaJSON := p4s8RecipeSchema(`,"recipeIngredient":["1 merged 2 merged"]`)
	ctx := p4s8Context(t, body, schemaJSON)
	p4s8Check(t, p4s8Field(t, nibbleDishScraper, "ingredients", ctx), []string{"1 merged", "2 merged"})
	p4s8Check(t, p4s8Field(t, nibbleDishScraper, "instructions", ctx), "First.\nSecond.")
}

func TestP4S8PastificioSorrentinoFields(t *testing.T) {
	schemaJSON := p4s8RecipeSchema(`,"recipeInstructions":[{"@type":"HowToStep","text":"Schema step."}]`)
	ctx := p4s8Context(t, "", schemaJSON)
	p4s8Check(t, p4s8Field(t, pastificioSorrentinoScraper, "instructions", ctx), "Schema step.")

	body := `<div class="come-preparare"><ul><li> Prepare  it. </li><li>Cook.</li></ul></div>`
	ctx = p4s8Context(t, body, "")
	p4s8Check(t, p4s8Field(t, pastificioSorrentinoScraper, "instructions", ctx), "Prepare it.\nCook.")
	p4s8Check(t, p4s8Field(t, pastificioSorrentinoScraper, "site_name", ctx), "Pastificio Sorrentino")
}

func TestP4S8ReceitasNestleBRTotalTime(t *testing.T) {
	schemaJSON := p4s8RecipeSchema(`,"totalTime":"PT25M"`)
	got := p4s8Field(t, receitasNestleBRScraper, "total_time", p4s8Context(t, "", schemaJSON))
	p4s8Check(t, got, 25)

	body := `<div class="recipeDetail__infoItem recipeDetail__infoItem--time"><strong>Total</strong> 40 min</div>`
	got = p4s8Field(t, receitasNestleBRScraper, "total_time", p4s8Context(t, body, ""))
	p4s8Check(t, got, 40)
}

func TestP4S8ReceitasNestleBRInstructions(t *testing.T) {
	body := `<div class="recipeDetail__steps"><ul>
<li><label><div><strong>1. </strong>&#160;Do it.</div></label></li>
<li><label><div>2. Next</div></label></li>
<li>No div</li>
</ul></div>`
	got := p4s8Field(t, receitasNestleBRScraper, "instructions", p4s8Context(t, body, ""))
	p4s8Check(t, got, "Do it.\nNext")
}

func TestP4S8ReceitasNestleBRRatings(t *testing.T) {
	body := `<div class="rating"><div class="stars stars--4"><div class="star"></div></div></div>`
	got := p4s8Field(t, receitasNestleBRScraper, "ratings", p4s8Context(t, body, ""))
	p4s8Check(t, got, 4)

	body = `<div class="rating"><div class="stars stars--0"></div></div>`
	got = p4s8Field(t, receitasNestleBRScraper, "ratings", p4s8Context(t, body, ""))
	p4s8Check(t, got, nil)

	got = p4s8Field(t, receitasNestleBRScraper, "ratings", p4s8Context(t, `<div class="rating"></div>`, ""))
	p4s8Check(t, got, nil)
}

func TestP4S8SunBasketFields(t *testing.T) {
	schemaJSON := p4s8RecipeSchema(`,"author":{"@type":"Person","name":"Chef"}`)
	ctx := p4s8Context(t, "", schemaJSON)
	p4s8Check(t, p4s8Field(t, sunBasketScraper, "site_name", ctx), "Chef")

	body := `<div class="instructions-container">
<div class="step"><p class="step-number">1</p><p class="step-header">Cook</p><div class="instruction-description">Boil.</div></div>
<div class="step"><p class="step-header">No number</p><div class="instruction-description">Skipped.</div></div>
</div>`
	ctx = p4s8Context(t, body, "")
	p4s8Check(t, p4s8Field(t, sunBasketScraper, "instructions", ctx), "1: Cook - Boil.")

	ctx = p4s8Context(t, `<div class="instructions-container"></div>`, "")
	p4s8Check(t, p4s8Field(t, sunBasketScraper, "instructions", ctx), nil)
}

func TestP4S8VegetarbloggenFields(t *testing.T) {
	schemaJSON := p4s8RecipeSchema(`,"recipeInstructions":[{"@type":"HowToStep","text":"  Cook it.  "}]`)
	ctx := p4s8Context(t, "", schemaJSON)
	p4s8Check(t, p4s8Field(t, vegetarbloggenScraper, "instructions", ctx), "Cook it.")
	p4s8Check(t, p4s8Field(t, vegetarbloggenScraper, "site_name", ctx), "Vegetarbloggen")
}
