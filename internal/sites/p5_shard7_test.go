package sites

import (
	"reflect"
	"testing"

	"github.com/patonus-labs/recipe/internal/dom"
	"github.com/patonus-labs/recipe/internal/grouping"
	"github.com/patonus-labs/recipe/internal/schema"
)

func p5s7Context(t *testing.T, body, schemaJSON string) *Context {
	t.Helper()
	html := "<html><head></head><body>" + body + "</body></html>"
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

func p5s7Field(t *testing.T, scraper *Scraper, field string, ctx *Context) any {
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

func p5s7Check(t *testing.T, got, want any) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v, want %#v", got, want)
	}
}

func TestP5S7PotatoRollsIngredientsAndYields(t *testing.T) {
	body := `<div itemprop="ingredients recipeIngredient">
<div class="ingredient"><div><p><strong><em>For the sauce:</em></strong></p></div></div>
<div class="ingredient"><div><p>2 eggs</p></div></div>
<div class="ingredient"><div><p><strong>Heading</strong></p></div></div>
</div>
<p>Serves: 12</p>
<div itemprop="recipeInstructions"><p> Mix <b>well</b>. </p><p>Bake.</p></div>`
	ctx := p5s7Context(t, body, "")
	p5s7Check(t, p5s7Field(t, potatoRollsScraper, "ingredients", ctx), []string{"2 eggs"})
	p5s7Check(t, p5s7Field(t, potatoRollsScraper, "yields", ctx), "12 servings")
	p5s7Check(t, p5s7Field(t, potatoRollsScraper, "instructions", ctx), "Mix well.\nBake.")
	p5s7Check(t, p5s7Field(t, potatoRollsScraper, "author", ctx), "Martin's Famous Potato Rolls and Bread")
	p5s7Check(t, p5s7Field(t, potatoRollsScraper, "language", ctx), "en-US")

	ctx.Ingredients = []string{"2 eggs"}
	groups, handled, err := potatoRollsScraper.Fields["ingredient_groups"](ctx)
	if err != nil || !handled {
		t.Fatalf("groups handled=%v err=%v", handled, err)
	}
	p5s7Check(t, groups, []grouping.Group{{Ingredients: []string{"2 eggs"}, Purpose: "For the sauce:"}})
}

func TestP5S7KitchenAidAustraliaFields(t *testing.T) {
	body := `<div class="blogRecipe-summary"><ul>
<li><strong>Makes</strong><p>a dozen buns</p></li>
<li><strong>Prep Time</strong><p>10 minutes</p></li>
<li><strong>Total Time</strong><p>1 hour 20 minutes</p></li>
</ul></div>
<article><div class="leftPanel">
<h2>Ingredients</h2><ul><li>4 cups flour</li><li>2 eggs</li></ul>
<p> </p><h2>Glaze</h2><ul><li>1 cup sugar</li></ul>
</div><div class="rightPanel"><ol><li>Mix.</li><li>Bake.</li></ol></div></article>`
	ctx := p5s7Context(t, body, "")
	p5s7Check(t, p5s7Field(t, kitchenAidAustraliaScraper, "total_time", ctx), 80)
	p5s7Check(t, p5s7Field(t, kitchenAidAustraliaScraper, "yields", ctx), "a dozen buns")
	p5s7Check(t, p5s7Field(t, kitchenAidAustraliaScraper, "ingredients", ctx), []string{"4 cups flour", "2 eggs", "1 cup sugar"})
	p5s7Check(t, p5s7Field(t, kitchenAidAustraliaScraper, "instructions_list", ctx), []string{"Mix.", "Bake."})
	p5s7Check(t, p5s7Field(t, kitchenAidAustraliaScraper, "instructions", ctx), "Mix.\nBake.")
	p5s7Check(t, p5s7Field(t, kitchenAidAustraliaScraper, "ingredient_groups", ctx), []grouping.Group{
		{Ingredients: []string{"4 cups flour", "2 eggs"}, Purpose: "Ingredients"},
		{Ingredients: []string{"1 cup sugar"}, Purpose: "Glaze"},
	})
}

func TestP5S7WoopFields(t *testing.T) {
	body := `<meta property="og:title" content=" Beef  Dish ">
<div class="ingredients"><ul><li>1 pack beef</li><li></li><li>2 cups rice</li></ul></div>
<div class="serving-amount"><div class="value">Serves 2 people</div></div>
<div class="cook-time"><p>Ready in around 20 mins</p></div>
<div class="cooking-instructions"><ul><li><h5>Step</h5> <p>Cook.</p></li><li><h5> </h5></li></ul></div>
<div class="nutritional-info"><ul><li>Energy: 100kj</li><li>Fat: 3g</li></ul></div>`
	ctx := p5s7Context(t, body, "")
	p5s7Check(t, p5s7Field(t, woopScraper, "title", ctx), "Beef Dish")
	p5s7Check(t, p5s7Field(t, woopScraper, "ingredients", ctx), []string{"1 pack beef", "2 cups rice"})
	p5s7Check(t, p5s7Field(t, woopScraper, "instructions", ctx), "Step Cook.")
	p5s7Check(t, p5s7Field(t, woopScraper, "yields", ctx), "2 servings")
	p5s7Check(t, p5s7Field(t, woopScraper, "total_time", ctx), 20)
	p5s7Check(t, p5s7Field(t, woopScraper, "nutrients", ctx), map[string]string{"Energy": "100kj", "Fat": "3g"})

	bad := `<div class="nutritional-info"><ul><li>Bad entry</li></ul></div>`
	badCtx := p5s7Context(t, bad, "")
	if _, _, err := woopScraper.Fields["nutrients"](badCtx); err == nil {
		t.Fatal("nutrients error = nil, want malformed entry error")
	}
}

func TestP5S7KalciReceptFields(t *testing.T) {
	body := `<meta property="og:title" content="Csokis kuglóf - Kálci receptjei">
<meta property="og:image" content="https://example.test/cake.png">
<h1><span>Hozzávalók</span></h1>
<div><ul>
<li><div><span>4 db</span><span>tojás</span></div></li>
<li><span>250 g</span><span>porcukor</span></li>
<li>no spans here</li>
</ul></div>
<h1><span>A recept</span></h1>
<div><section><p>Keverjük össze.&nbsp;</p><p> </p><p>Süssük meg.</p></section></div>`
	ctx := p5s7Context(t, body, "")
	p5s7Check(t, p5s7Field(t, kalciReceptScraper, "site_name", ctx), "Kálci receptjei")
	p5s7Check(t, p5s7Field(t, kalciReceptScraper, "title", ctx), "Csokis kuglóf")
	p5s7Check(t, p5s7Field(t, kalciReceptScraper, "image", ctx), "https://example.test/cake.png")
	p5s7Check(t, p5s7Field(t, kalciReceptScraper, "ingredients", ctx), []string{"4 db tojás", "250 g porcukor"})
	p5s7Check(t, p5s7Field(t, kalciReceptScraper, "instructions", ctx), "Keverjük össze.\nSüssük meg.")
}

func TestP5S7KalciReceptTitleHeadingWins(t *testing.T) {
	body := `<h1 class="text-white"><span> Csokis  kuglóf </span></h1>
<meta property="og:title" content="Other - Site">`
	ctx := p5s7Context(t, body, "")
	p5s7Check(t, p5s7Field(t, kalciReceptScraper, "title", ctx), "Csokis kuglóf")
}

func TestP5S7NutritionByNathalieFields(t *testing.T) {
	body := `<h1> Mexican  Rice </h1>
<img id="innercomp_1" src="https://example.test/rice.jpg"/>
<div class="post">
<p> </p>
<p><span>Ingredients:</span></p>
<p><span>• 1 cup rice</span></p>
<p><span>• 2 eggs</span></p>
<p><span> </span></p>
<p><span>Directions:</span></p>
<ol><li><p>Cook.</p></li><li><p> Eat. </p></li></ol>
</div>`
	ctx := p5s7Context(t, body, "")
	p5s7Check(t, p5s7Field(t, nutritionByNathalieScraper, "title", ctx), " Mexican  Rice ")
	p5s7Check(t, p5s7Field(t, nutritionByNathalieScraper, "image", ctx), "https://example.test/rice.jpg")
	p5s7Check(t, p5s7Field(t, nutritionByNathalieScraper, "ingredients", ctx), []string{"1 cup rice", "2 eggs"})
	p5s7Check(t, p5s7Field(t, nutritionByNathalieScraper, "instructions", ctx), "Cook.\nEat.")
	p5s7Check(t, p5s7Field(t, nutritionByNathalieScraper, "ratings", ctx), nil)
}

func TestP5S7GoldnPlumpIngredientsAndGroups(t *testing.T) {
	body := `<div class="recipe-ingredeients"><div class="field-item">
<p><b>MASHED POTATOES</b><br/>
1-1/2 pounds potatoes<br/>
<b>2 to 3 (1 pound) Chicken</b><br/>
salt</p>
<p><b>DRESSING (whisk together; chill)</b><br/>
1/2 cup mayonnaise</p>
</div></div>`
	ctx := p5s7Context(t, body, "")
	wantIngredients := []string{
		"1-1/2 pounds potatoes",
		"2 to 3 (1 pound) Chicken",
		"salt",
		"1/2 cup mayonnaise",
	}
	p5s7Check(t, p5s7Field(t, goldnPlumpScraper, "ingredients", ctx), wantIngredients)
	p5s7Check(t, p5s7Field(t, goldnPlumpScraper, "ingredient_groups", ctx), []grouping.Group{
		{Ingredients: []string{"1-1/2 pounds potatoes", "2 to 3 (1 pound) Chicken", "salt"}, Purpose: "Mashed Potatoes"},
		{Ingredients: []string{"1/2 cup mayonnaise"}, Purpose: "Dressing (Whisk Together; Chill)"},
	})
	p5s7Check(t, p5s7Field(t, goldnPlumpScraper, "author", ctx), "Gold'n Plump")
}

func TestP5S7GoldnPlumpSingleGroup(t *testing.T) {
	body := `<div class="recipe-ingredeients"><div class="field-item"><p>1 cup flour<br/>2 eggs</p></div></div>`
	ctx := p5s7Context(t, body, "")
	p5s7Check(t, p5s7Field(t, goldnPlumpScraper, "ingredient_groups", ctx), []grouping.Group{
		{Ingredients: []string{"1 cup flour", "2 eggs"}, Purpose: ""},
	})
}

func TestP5S7GoldnPlumpTotalTime(t *testing.T) {
	schemaJSON := `{"@context":"https://schema.org","@type":"Recipe","name":"Test","totalTime":"PT45M"}`
	ctx := p5s7Context(t, "", schemaJSON)
	p5s7Check(t, p5s7Field(t, goldnPlumpScraper, "total_time", ctx), 45)

	emptyCtx := p5s7Context(t, "", "")
	p5s7Check(t, p5s7Field(t, goldnPlumpScraper, "total_time", emptyCtx), nil)
}

func TestP5S7GoldnPlumpGroupHeadingAndTitle(t *testing.T) {
	cases := map[string]bool{
		"MASHED POTATOES":                  true,
		"DRESSING (whisk together; chill)": true,
		"2 to 3 (1 pound) Chicken":         false,
		"  ":                               false,
		"lowercase heading":                false,
		"3":                                false,
	}
	for value, want := range cases {
		if got := goldnPlumpIsGroupHeading(value); got != want {
			t.Fatalf("goldnPlumpIsGroupHeading(%q) = %v, want %v", value, got, want)
		}
	}
	p5s7Check(t, goldnPlumpTitle("DRESSING (whisk together; chill)"), "Dressing (Whisk Together; Chill)")
	p5s7Check(t, goldnPlumpTitle("gold'n plump"), "Gold'N Plump")
}

func TestP5S7Number2PencilSchemaFirst(t *testing.T) {
	schemaJSON := `{"@context":"https://schema.org","@type":"Recipe","name":"Test","author":{"@type":"Person","name":"Melissa"},"recipeCategory":"Dinner","description":"From schema","recipeIngredient":["1 cup flour","2 eggs"]}`
	body := `<div class="wprm-recipe-ingredient-group-name">Dough</div>
<ul><li class="wprm-recipe-ingredient">1 cup flour</li><li class="wprm-recipe-ingredient">2 eggs</li></ul>`
	ctx := p5s7Context(t, body, schemaJSON)
	ctx.Ingredients = []string{"1 cup flour", "2 eggs"}
	p5s7Check(t, p5s7Field(t, number2PencilScraper, "author", ctx), "Melissa")
	p5s7Check(t, p5s7Field(t, number2PencilScraper, "category", ctx), "Dinner")
	p5s7Check(t, p5s7Field(t, number2PencilScraper, "description", ctx), "From schema")
	p5s7Check(t, p5s7Field(t, number2PencilScraper, "ingredient_groups", ctx), []grouping.Group{
		{Ingredients: []string{"1 cup flour", "2 eggs"}, Purpose: "Dough"},
	})
}

func TestP5S7Number2PencilFallbacks(t *testing.T) {
	body := `<span class="entry-author"><span class="entry-author-name">Jane</span></span>
<span class="entry-categories"><a href="/dinner">Dinner</a><a>Ignored</a><a href="/dessert">Dessert</a></span>
<div class="entry-content"><p><em>Tasty description</em></p></div>`
	ctx := p5s7Context(t, body, "")
	p5s7Check(t, p5s7Field(t, number2PencilScraper, "author", ctx), "Jane")
	p5s7Check(t, p5s7Field(t, number2PencilScraper, "category", ctx), "Dinner, Dessert")
	p5s7Check(t, p5s7Field(t, number2PencilScraper, "description", ctx), "Tasty description")

	fallback := p5s7Context(t, "", "")
	p5s7Check(t, p5s7Field(t, number2PencilScraper, "author", fallback), "number-2-pencil")
}

func TestP5S7TastyKitchenFields(t *testing.T) {
	body := `<div class="tpw-network"><a href="#">The Pioneer Woman</a><a href="#" class="selected">Tasty Kitchen</a></div>
<h1 itemprop="name"> Salsa </h1>
<ul class="ingredients"><li>1 can tomatoes</li><li>¼ cup onion</li></ul>
<span itemprop="instructions"><p> Mix  well. </p><p>Chill.</p></span>`
	ctx := p5s7Context(t, body, "")
	p5s7Check(t, p5s7Field(t, tastyKitchenScraper, "title", ctx), " Salsa ")
	p5s7Check(t, p5s7Field(t, tastyKitchenScraper, "site_name", ctx), "Tasty Kitchen")
	p5s7Check(t, p5s7Field(t, tastyKitchenScraper, "ingredients", ctx), []string{"1 can tomatoes", "¼ cup onion"})
	p5s7Check(t, p5s7Field(t, tastyKitchenScraper, "instructions", ctx), "Mix well.\nChill.")
}

func TestP5S7TastyKitchenSiteNameFallback(t *testing.T) {
	ctx := p5s7Context(t, `<div class="tpw-network"><a href="#">Only</a></div>`, "")
	p5s7Check(t, p5s7Field(t, tastyKitchenScraper, "site_name", ctx), "Tasty Kitchen")
}
