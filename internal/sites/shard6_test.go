package sites

import (
	"reflect"
	"testing"

	"github.com/patonus-labs/recipe/internal/dom"
	"github.com/patonus-labs/recipe/internal/schema"
)

func shard6Context(t *testing.T, head, body, schemaJSON string) *Context {
	t.Helper()
	html := "<html><head>" + head + "</head><body>" + body + "</body></html>"
	if schemaJSON != "" {
		html = `<!doctype html><html><head>` + head +
			`<script type="application/ld+json">` + schemaJSON + `</script></head><body>` + body + `</body></html>`
	}
	doc, err := dom.Parse([]byte(html))
	if err != nil {
		t.Fatalf("parse dom: %v", err)
	}
	schemaData, err := schema.Parse([]byte(html))
	if err != nil {
		t.Fatalf("parse schema: %v", err)
	}
	return &Context{
		HTML:   []byte(html),
		URL:    "https://example.com/recipe",
		DOM:    doc,
		Schema: schemaData,
	}
}

func shard6Field(t *testing.T, scraper *Scraper, field string, ctx *Context) (any, bool) {
	t.Helper()
	fn := scraper.Fields[field]
	if fn == nil {
		t.Fatalf("missing field %q", field)
	}
	value, handled, err := fn(ctx)
	if err != nil {
		t.Fatalf("field %q: %v", field, err)
	}
	return value, handled
}

func shard6Want(t *testing.T, got, want any) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v, want %#v", got, want)
	}
}

func TestShard6AbrilInstructionsAndTimes(t *testing.T) {
	ctx := shard6Context(t, "", `<section class="receita-preparo">
		<span class="preparo-item">Step <b>one</b></span>
		<span class="preparo-item"> Step two </span>
	</section>`, "")
	got, _ := shard6Field(t, abrilScraper, "instructions", ctx)
	shard6Want(t, got, "Step one\nStep two")

	ctx = shard6Context(t, "", `<section class="receita-lista-preparo">
		<div class="box-primario">
			<span class="box-primario-title">Tempo de preparo</span>
			<div class="progress-text">30</div>
		</div>
		<div class="box-primario">
			<span class="box-primario-title">Tempo de cocção</span>
			<div class="progress-text">15</div>
		</div>
		<div class="box-primario">
			<span class="box-primario-title">Tempo de coccao</span>
			<div class="progress-text">7</div>
		</div>
	</section>`, "")
	got, _ = shard6Field(t, abrilScraper, "prep_time", ctx)
	shard6Want(t, got, 30)
	got, _ = shard6Field(t, abrilScraper, "cook_time", ctx)
	shard6Want(t, got, 15)
}

func TestShard6AldiSuisseIngredients(t *testing.T) {
	ctx := shard6Context(t, "", `<div class="base-rich-text"><p>Intro</p></div>
	<div class="base-rich-text">
		<p>Zutaten für 2</p>
		<ul>
			<li>
				1
				Stück
				Knoblauchzehe
			</li>
			<li>2 EL Sojasauce</li>
			<li></li>
		</ul>
	</div>`, "")
	got, _ := shard6Field(t, aldiSuisseScraper, "ingredients", ctx)
	shard6Want(t, got, []string{"1 Stück Knoblauchzehe", "2 EL Sojasauce", ""})

	ctx = shard6Context(t, "", `<ul id="recipeIngredients">
		<li><span class="receipe-list-item-text"> 1 cup   flour </span></li>
	</ul>`, "")
	got, _ = shard6Field(t, aldiSuisseScraper, "ingredients", ctx)
	shard6Want(t, got, []string{"1 cup flour"})

	ctx = shard6Context(t, "", `<h2>Zutaten</h2><p>For 2</p><ul><li>1 Ei</li></ul>`, "")
	got, _ = shard6Field(t, aldiSuisseScraper, "ingredients", ctx)
	shard6Want(t, got, []string{"1 Ei"})
}

func TestShard6AldiSuisseSchemaFallbacks(t *testing.T) {
	schemaJSON := `{"@context":"https://schema.org","@type":"Recipe","name":"Test","recipeIngredient":["1 cup flour"],"recipeInstructions":[{"@type":"HowToStep","text":"Mix\u00adwell."},{"@type":"HowToStep","text":""}]}`
	ctx := shard6Context(t, "", "", schemaJSON)
	got, _ := shard6Field(t, aldiSuisseScraper, "ingredients", ctx)
	shard6Want(t, got, []string{"1 cup flour"})
	got, _ = shard6Field(t, aldiSuisseScraper, "instructions", ctx)
	shard6Want(t, got, "Mixwell.")
}

func TestShard6CuisinezPourBebe(t *testing.T) {
	ctx := shard6Context(t, "", `<div class="wprm-recipe-summary">
		<span> First  line </span><span>Second</span>
	</div>
	<div class="wprm-recipe-instruction-text"> Mix <strong>well</strong>. </div>
	<div class="wprm-recipe-instruction-text">Bake.</div>`, "")
	got, _ := shard6Field(t, cuisinezPourBebeScraper, "description", ctx)
	shard6Want(t, got, "First line\nSecond")
	got, _ = shard6Field(t, cuisinezPourBebeScraper, "instructions", ctx)
	shard6Want(t, got, "Mix well.\nBake.")
}

func TestShard6EDEKA(t *testing.T) {
	ctx := shard6Context(t, "", `<li class="o-recipes-m314-ingredients-and-serves__ingredients-item">
		<span data-element="o-recipes-m314-ingredients-and-serves__ingredients-count">500</span>
		<span data-element="o-recipes-m314-ingredients-and-serves__ingredients-unit">g</span>
		<span data-element="o-recipes-m314-ingredients-and-serves__ingredients-label">Kichererbse, gegart </span>
	</li>
	<li class="o-recipes-m314-ingredients-and-serves__ingredients-item">
		<span data-element="o-recipes-m314-ingredients-and-serves__ingredients-count">2</span>
		<span data-element="o-recipes-m314-ingredients-and-serves__ingredients-unit">Zehen</span>
		<span data-element="o-recipes-m314-ingredients-and-serves__ingredients-label">Knoblauch</span>
	</li>`, "")
	got, _ := shard6Field(t, eDEKAScraper, "ingredients", ctx)
	shard6Want(t, got, []string{"500 g Kichererbse, gegart", "2 Zehen Knoblauch"})

	ctx = shard6Context(t, "", `<div class="o-recipes-m315-method__item-content"><p>First.</p></div>
	<div class="o-recipes-m315-method__item-content"></div>
	<div class="o-recipes-m315-method__item-content"><p>Second.</p></div>`, "")
	got, _ = shard6Field(t, eDEKAScraper, "instructions", ctx)
	shard6Want(t, got, "First.\n\nSecond.")
}

func TestShard6FifteenGram(t *testing.T) {
	ctx := shard6Context(t, `<meta property="og:url" content="https://15gram.be/recepten/mac-n-cheese">`, "", "")
	got, _ := shard6Field(t, fifteenGramScraper, "author", ctx)
	shard6Want(t, got, "15gram")
	got, _ = shard6Field(t, fifteenGramScraper, "canonical_url", ctx)
	shard6Want(t, got, "https://15gram.be/recepten/mac-n-cheese")
}

func TestShard6FranzoesischKochen(t *testing.T) {
	head := `<meta name="author" content="Aurélie Bastian">`
	schemaJSON := `{"@context":"https://schema.org","@type":"Recipe","name":"Test","recipeInstructions":[{"@type":"HowToStep","name":"Schritt 1","text":"Do it."},{"@type":"HowToStep","name":"Schritt 2","text":"Bake."}]}`
	ctx := shard6Context(t, head, "", schemaJSON)
	got, _ := shard6Field(t, franzoesischKochenScraper, "author", ctx)
	shard6Want(t, got, "Aurélie Bastian")
	got, _ = shard6Field(t, franzoesischKochenScraper, "instructions", ctx)
	shard6Want(t, got, "Do it.\nBake.")
	got, _ = shard6Field(t, franzoesischKochenScraper, "yields", ctx)
	shard6Want(t, got, "")
}

func TestShard6Gourmandize(t *testing.T) {
	ctx := shard6Context(t, `<meta property="og:title" content="Lemon Meringue Tartlets">`, "", "")
	got, _ := shard6Field(t, gourmandizeScraper, "title", ctx)
	shard6Want(t, got, "Lemon Meringue Tartlets")
	if _, _, err := gourmandizeScraper.Fields["yields"](ctx); err == nil {
		t.Fatal("yields error = nil, want unavailable")
	}
}

func TestShard6IG(t *testing.T) {
	ctx := shard6Context(t, "", `<nav class="nav-mais-receitas"><ul>
		<li class="first"><p><a href="/busca">Fabiana Badra</a></p></li>
	</ul></nav>
	<div class="box-info-rendimento"><p><span class="valor">4</span> porções</p></div>
	<div class="box-preparo"><p>Mix
	well.</p></div>`, "")
	got, _ := shard6Field(t, iGScraper, "author", ctx)
	shard6Want(t, got, "Fabiana Badra")
	got, _ = shard6Field(t, iGScraper, "yields", ctx)
	shard6Want(t, got, "4 servings")
	got, _ = shard6Field(t, iGScraper, "instructions", ctx)
	shard6Want(t, got, "Mix well.")

	ctx = shard6Context(t, "", "", "")
	got, handled := shard6Field(t, iGScraper, "yields", ctx)
	if !handled || got != nil {
		t.Fatalf("missing yield container = %#v, handled %v", got, handled)
	}
}

func TestShard6Maangchi(t *testing.T) {
	ctx := shard6Context(t, "", `<ul><li>nav item</li></ul>
	<h2>Ingredients</h2>
	<ul>
		<li>1 cup  flour</li>
		<li>2 eggs</li>
	</ul>
	<h2>Directions</h2>
	<ol><li>Mix.</li></ol>
	<ul><li>footer item</li></ul>
	<div class="entry"><ol><li>Mix <b>well</b>.</li><li>Bake.</li></ol></div>`, "")
	got, _ := shard6Field(t, maangchiScraper, "ingredients", ctx)
	shard6Want(t, got, []string{"1 cup flour", "2 eggs"})
	got, _ = shard6Field(t, maangchiScraper, "instructions", ctx)
	shard6Want(t, got, "Mix well.\nBake.")
}

func TestShard6OmnivoresCookbook(t *testing.T) {
	ctx := shard6Context(t, `<meta property="og:description" content="Quick stir fry.">`, `<li class="wprm-recipe-ingredient">1 lb (450 g) bok choy , chopped</li>
	<li class="wprm-recipe-ingredient">2 green onions , sliced</li>`, "")
	got, _ := shard6Field(t, omnivoresCookbookScraper, "description", ctx)
	shard6Want(t, got, "Quick stir fry.")
	got, _ = shard6Field(t, omnivoresCookbookScraper, "ingredients", ctx)
	shard6Want(t, got, []string{"1 lb (450 g) bok choy , chopped", "2 green onions , sliced"})
}

func TestShard6PingoDoce(t *testing.T) {
	ctx := shard6Context(t, "", `<div class="step-description">Step one</div>
	<div class="step-description">Step two</div>`, "")
	got, _ := shard6Field(t, pingoDoceScraper, "instructions", ctx)
	shard6Want(t, got, "Step one\nStep two")
	got, _ = shard6Field(t, pingoDoceScraper, "category", ctx)
	shard6Want(t, got, "")
	got, _ = shard6Field(t, pingoDoceScraper, "cuisine", ctx)
	shard6Want(t, got, "")
}

func TestShard6Ricetta(t *testing.T) {
	schemaJSON := `{"@context":"https://schema.org","@type":"Recipe","name":"Test","recipeInstructions":"First [1]. Second [2]. Tail."}`
	ctx := shard6Context(t, "", "", schemaJSON)
	got, _ := shard6Field(t, ricettaScraper, "site_name", ctx)
	shard6Want(t, got, "Ricetta.it")
	got, _ = shard6Field(t, ricettaScraper, "instructions", ctx)
	shard6Want(t, got, "First [1].\nSecond [2].\nTail.")

	schemaJSON = `{"@context":"https://schema.org","@type":"Recipe","name":"Test","recipeInstructions":"First [1].. Second [2]."}`
	ctx = shard6Context(t, "", "", schemaJSON)
	got, _ = shard6Field(t, ricettaScraper, "instructions", ctx)
	shard6Want(t, got, "First [1].\nSecond [2].")
}

func TestShard6SundPaaBudget(t *testing.T) {
	ctx := shard6Context(t, `<meta property="og:description" content="Nem og lækker one pot.">`, "", "")
	got, _ := shard6Field(t, sundPaaBudgetScraper, "description", ctx)
	shard6Want(t, got, "Nem og lækker one pot.")
	if _, _, err := sundPaaBudgetScraper.Fields["nutrients"](ctx); err == nil {
		t.Fatal("nutrients error = nil, want unavailable")
	}
}

func TestShard6ZauberTopf(t *testing.T) {
	ctx := shard6Context(t, "", `<h2>Other</h2><ul><li>wrong</li></ul>
	<h2>Die Zutaten</h2><p>For 2</p>
	<ul><li> 250 g Mehl </li><li></li><li>1 Ei</li></ul>
	<h2>Die Zubereitung</h2><p>Steps</p>
	<ol><li>Mix <b>well</b>.</li><li></li><li>Bake.</li></ol>`, "")
	got, _ := shard6Field(t, zauberTopfScraper, "ingredients", ctx)
	shard6Want(t, got, []string{"250 g Mehl", "1 Ei"})
	got, _ = shard6Field(t, zauberTopfScraper, "instructions", ctx)
	shard6Want(t, got, "Mix well.\nBake.")
}
