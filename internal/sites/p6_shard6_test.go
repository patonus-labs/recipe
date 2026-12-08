package sites

import (
	"reflect"
	"testing"

	"github.com/patonus-labs/recipe/internal/dom"
	"github.com/patonus-labs/recipe/internal/grouping"
	"github.com/patonus-labs/recipe/internal/schema"
)

func p6s6Context(t *testing.T, body, schemaJSON string) *Context {
	t.Helper()
	html := "<!doctype html><html><head></head><body>" + body + "</body></html>"
	if schemaJSON != "" {
		html = `<!doctype html><html><head><script type="application/ld+json">` + schemaJSON +
			`</script></head><body>` + body + `</body></html>`
	}
	htmlBytes := []byte(html)
	doc, err := dom.Parse(htmlBytes)
	if err != nil {
		t.Fatalf("parse DOM: %v", err)
	}
	schemaData, err := schema.Parse(htmlBytes)
	if err != nil {
		t.Fatalf("parse schema: %v", err)
	}
	return &Context{HTML: htmlBytes, URL: "https://example.com/recipe", DOM: doc, Schema: schemaData}
}

func p6s6Field(t *testing.T, scraper *Scraper, field string, ctx *Context) any {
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

func p6s6Check(t *testing.T, got, want any) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v, want %#v", got, want)
	}
}

func TestP6S6LAtelierDeRoxane(t *testing.T) {
	body := `<div class="bloc_titreh1 bloc_blog"><h1>Test  Cake</h1></div>
<div class="bloc_chapeau bloc_blog"><p>  A   tasty cake. </p></div>
<div class="bloc_temps bloc_blog"><div class="infos">
<span class="valeur">1 h 05</span>
<span class="valeur">20 min</span>
<span class="valeur">45 min</span>
<span class="valeur">Facile</span>
<span class="valeur"> 6/8 </span>
</div></div>
<div class="ingredient"><p>2 eggs</p></div>
<div class="ingredient"><p>For the batter :</p></div>
<div class="ingredient"><p>1 cup flour</p></div>
<div class="ingredient"><p> </p></div>
<div class="ingredient"><p>For the topping:</p></div>
<div class="ingredient"><p>1 tbsp sugar</p></div>
<div class="bloc_texte_simple bloc_blog"><ul>
<li>Mix <b>well</b>.</li>
<li> Bake. </li>
</ul></div>`
	ctx := p6s6Context(t, body, "")

	p6s6Check(t, p6s6Field(t, lAtelierDeRoxaneScraper, "title", ctx), "Test  Cake")
	p6s6Check(t, p6s6Field(t, lAtelierDeRoxaneScraper, "description", ctx), "A tasty cake.")
	p6s6Check(t, p6s6Field(t, lAtelierDeRoxaneScraper, "total_time", ctx), 65)
	p6s6Check(t, p6s6Field(t, lAtelierDeRoxaneScraper, "prep_time", ctx), 20)
	p6s6Check(t, p6s6Field(t, lAtelierDeRoxaneScraper, "cook_time", ctx), 45)
	p6s6Check(t, p6s6Field(t, lAtelierDeRoxaneScraper, "yields", ctx), "6 servings")
	p6s6Check(t, p6s6Field(t, lAtelierDeRoxaneScraper, "ingredients", ctx), []string{
		"2 eggs", "1 cup flour", "1 tbsp sugar",
	})
	p6s6Check(t, p6s6Field(t, lAtelierDeRoxaneScraper, "ingredient_groups", ctx), []grouping.Group{
		{Ingredients: []string{"2 eggs"}, Purpose: ""},
		{Ingredients: []string{"1 cup flour"}, Purpose: "For the batter "},
		{Ingredients: []string{"1 tbsp sugar"}, Purpose: "For the topping"},
	})
	// get_text(strip=True) removes the space between "Mix " and the nested
	// bold text, so normalize_string sees "Mixwell".
	p6s6Check(t, p6s6Field(t, lAtelierDeRoxaneScraper, "instructions", ctx), "Mixwell.\nBake.")
}

func TestP6S6GrimGrains(t *testing.T) {
	body := `<main><h1>black  sesame</h1><h2>10 pieces — 20 minutes</h2>
<img src="../media/recipes/cake.jpg"/>
<dl class="ingredients"><h3>dough</h3>
<dt><a><b>flour</b></a><u>100 g</u></dt>
<dt><a><b>sugar</b></a><u>2 tbsp</u></dt>
</dl>
<dl class="ingredients"><h3>sauce</h3>
<dt><a><b>water</b></a><u>1 cup</u></dt>
</dl>
<ul class="instructions"><li>Mix <i>well</i>.</li><li>Bake.</li></ul>
</main>`
	ctx := p6s6Context(t, body, "")
	ctx.URL = "grimgrains.com"

	p6s6Check(t, p6s6Field(t, grimGrainsScraper, "title", ctx), "black  sesame")
	p6s6Check(t, p6s6Field(t, grimGrainsScraper, "author", ctx), "Hundred Rabbits")
	p6s6Check(t, p6s6Field(t, grimGrainsScraper, "image", ctx), "http://grimgrains.com/media/recipes/cake.jpg")
	p6s6Check(t, p6s6Field(t, grimGrainsScraper, "total_time", ctx), 20)
	p6s6Check(t, p6s6Field(t, grimGrainsScraper, "yields", ctx), "10 pieces")

	ingredients := p6s6Field(t, grimGrainsScraper, "ingredients", ctx)
	p6s6Check(t, ingredients, []string{"flour: 100 g", "sugar: 2 tbsp", "water: 1 cup"})
	ctx.Ingredients = ingredients.([]string)
	p6s6Check(t, p6s6Field(t, grimGrainsScraper, "ingredient_groups", ctx), []grouping.Group{
		{Ingredients: []string{"flour: 100 g", "sugar: 2 tbsp"}, Purpose: "dough"},
		{Ingredients: []string{"water: 1 cup"}, Purpose: "sauce"},
	})
	p6s6Check(t, p6s6Field(t, grimGrainsScraper, "instructions", ctx), "Mix well.\nBake.")

	single := `<main><h1>one</h1><h2>4 servings — 10 minutes</h2>
<dl class="ingredients"><h3>only</h3><dt><a><b>salt</b></a><u>1 g</u></dt></dl></main>`
	ctx = p6s6Context(t, single, "")
	ctx.Ingredients = []string{"salt: 1 g"}
	p6s6Check(t, p6s6Field(t, grimGrainsScraper, "ingredient_groups", ctx), []grouping.Group{
		{Ingredients: []string{"salt: 1 g"}, Purpose: ""},
	})
}

func TestP6S6JoshuaWeissman(t *testing.T) {
	body := `<p id="viewer-foo">Line one.   </p>
<span>Prep Time: 15 minutes</span>
<span>Cook Time: 30 min</span>
<span>Serving Size: 4-6</span>
<span style="font-weight:700">Tortillas</span>
<ul><li> 1 cup flour </li><li>Salt to taste</li></ul>
<span style="font-weight:700">Sauce</span>
<ul><li> 2 tbsp oil </li></ul>
<ol><li> Mix <b>well</b>. </li><li> Cook. </li></ol>`
	ctx := p6s6Context(t, body, "")

	p6s6Check(t, p6s6Field(t, joshuaWeissmanScraper, "description", ctx), "Line one.   ")
	p6s6Check(t, p6s6Field(t, joshuaWeissmanScraper, "prep_time", ctx), 15)
	p6s6Check(t, p6s6Field(t, joshuaWeissmanScraper, "cook_time", ctx), 30)
	p6s6Check(t, p6s6Field(t, joshuaWeissmanScraper, "total_time", ctx), 45)
	p6s6Check(t, p6s6Field(t, joshuaWeissmanScraper, "yields", ctx), "6 servings")
	p6s6Check(t, p6s6Field(t, joshuaWeissmanScraper, "instructions", ctx), "Mix well.\nCook.")

	ingredients := p6s6Field(t, joshuaWeissmanScraper, "ingredients", ctx)
	p6s6Check(t, ingredients, []string{"1 cup flour", "Salt to taste", "2 tbsp oil"})
	ctx.Ingredients = ingredients.([]string)
	p6s6Check(t, p6s6Field(t, joshuaWeissmanScraper, "ingredient_groups", ctx), []grouping.Group{
		{Ingredients: []string{"1 cup flour", "Salt to taste"}, Purpose: "Tortillas"},
		{Ingredients: []string{"2 tbsp oil"}, Purpose: "Sauce"},
	})

	none := `<main><h1>No times</h1></main>`
	ctx = p6s6Context(t, none, "")
	p6s6Check(t, p6s6Field(t, joshuaWeissmanScraper, "prep_time", ctx), nil)
	p6s6Check(t, p6s6Field(t, joshuaWeissmanScraper, "cook_time", ctx), nil)
	p6s6Check(t, p6s6Field(t, joshuaWeissmanScraper, "total_time", ctx), nil)
	p6s6Check(t, p6s6Field(t, joshuaWeissmanScraper, "yields", ctx), nil)
}

func TestP6S6RutgerBakt(t *testing.T) {
	schemaJSON := `{"@context":"https://schema.org","@type":"Recipe","name":"Test Cake – Recept","recipeIngredient":["1 cup flour","2 tbsp sugar"]}`
	body := `<div class="cd-lay-footer__sub"><a href="/">Home</a><a href="/cake"> Cake  recipes </a></div>
<p> First  paragraph
with newline. </p>
<div class="cd-mod-boxed__container">
<div class="cd-mod-boxed__item"><strong>For the cake </strong></div>
<div class="cd-mod-boxed__item"> 1 cup flour </div>
<div class="cd-mod-boxed__item"><strong>For the icing</strong></div>
<div class="cd-mod-boxed__item"> 2 tbsp sugar </div>
</div>
<h2 class="carousel-photo">Photo heading</h2>
<h2>Bereiding maken</h2>
<p>Step one.</p>
<h3>Bake</h3>
<p>Foto: skip me</p>
<p>Step <b>two</b>.</p>
<h2>Serve</h2>
<p>Step three.</p>`
	ctx := p6s6Context(t, body, schemaJSON)
	ctx.Ingredients = []string{"1 cup flour", "2 tbsp sugar"}

	p6s6Check(t, p6s6Field(t, rutgerBaktScraper, "title", ctx), "Test Cake")
	p6s6Check(t, p6s6Field(t, rutgerBaktScraper, "author", ctx), "Rutger van den Broek")
	p6s6Check(t, p6s6Field(t, rutgerBaktScraper, "category", ctx), "Cake  recipes")
	p6s6Check(t, p6s6Field(t, rutgerBaktScraper, "description", ctx), " First  paragraph with newline. ")
	p6s6Check(t, p6s6Field(t, rutgerBaktScraper, "yields", ctx), nil)
	p6s6Check(t, p6s6Field(t, rutgerBaktScraper, "ingredient_groups", ctx), []grouping.Group{
		{Ingredients: []string{"1 cup flour"}, Purpose: "For the cake"},
		{Ingredients: []string{"2 tbsp sugar"}, Purpose: "For the icing"},
	})
	p6s6Check(t, p6s6Field(t, rutgerBaktScraper, "instructions", ctx),
		"Step one.\nBake\nStep two.\nServe\nStep three.")
}
