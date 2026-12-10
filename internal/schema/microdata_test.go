package schema

import (
	"errors"
	"testing"
)

func extractMicrodataPage(t *testing.T, page string) *Data {
	t.Helper()
	data, err := extractMicrodata([]byte(page))
	if err != nil {
		t.Fatalf("extractMicrodata: %v", err)
	}
	if data == nil {
		t.Fatal("extractMicrodata returned nil Data")
	}
	return data
}

func TestExtractMicrodataSimpleRecipe(t *testing.T) {
	data := extractMicrodataPage(t, `<!doctype html>
<html>
<head><title>Test Recipe</title></head>
<body>
  <div itemscope itemtype="HTTPS://SCHEMA.ORG/RECIPE http://schema.org/Thing">
    <h1 itemprop="schema:name">Test Recipe</h1>
    <meta itemprop="description" content="A simple test recipe.">
    <meta itemprop="https://schema.org/totalTime" content="PT25M">
    <ul>
      <li itemprop="recipeIngredient">1 slice of bread</li>
      <li itemprop="https://schema.org/recipeIngredient">5g margarine</li>
    </ul>
    <ol>
      <li itemprop="recipeInstructions">Spread the margarine on the bread.</li>
    </ol>
  </div>
</body>
</html>`)

	if !data.Available() {
		t.Fatal("schema not available")
	}
	if got := data.Format(); got != "microdata" {
		t.Fatalf("Format = %q", got)
	}
	if got, err := data.Title(); err != nil || got != "Test Recipe" {
		t.Fatalf("Title = %q, %v", got, err)
	}
	if got, err := data.Description(); err != nil || got != "A simple test recipe." {
		t.Fatalf("Description = %q, %v", got, err)
	}
	if got, err := data.TotalTime(); err != nil || got != 25 {
		t.Fatalf("TotalTime = %d, %v", got, err)
	}
	ingredients := data.Ingredients()
	if len(ingredients) != 2 || ingredients[0] != "1 slice of bread" || ingredients[1] != "5g margarine" {
		t.Fatalf("Ingredients = %v", ingredients)
	}
	if got := data.Instructions(); got != "Spread the margarine on the bread." {
		t.Fatalf("Instructions = %q", got)
	}
	types, ok := data.Raw()["@type"].([]any)
	if !ok || len(types) != 2 || types[0] != "Recipe" || types[1] != "Thing" {
		t.Fatalf("@type = %#v", data.Raw()["@type"])
	}
}

func TestExtractMicrodataFullRecipe(t *testing.T) {
	data := extractMicrodataPage(t, `<!doctype html>
<html>
<body>
  <div itemscope itemtype="https://schema.org/WebSite">
    <meta itemprop="name" content="Example Kitchen">
  </div>

  <article itemscope itemtype="https://schema.org/Recipe">
    <h1 itemprop="https://schema.org/name">Chocolate Cake</h1>
    <img itemprop="image" src="https://example.com/cake.jpg" alt="Chocolate cake">
    <link itemprop="url" href="https://example.com/chocolate-cake">
    <p itemprop="description">A rich chocolate cake.</p>
    <time itemprop="prepTime" datetime="PT10M">10 minutes</time>
    <meta itemprop="cookTime" content="PT20M">
    <span itemprop="recipeYield" content="4 servings">for four</span>
    <span itemprop="recipeCategory">Dessert</span>
    <span itemprop="recipeCategory">Baking</span>
    <meta itemprop="recipeCuisine" content="Italian">
    <span itemprop="keywords">easy</span>
    <span itemprop="keywords">weeknight</span>

    <div itemprop="author" itemscope itemtype="https://schema.org/Person">
      <meta itemprop="name" content="Jane Doe">
    </div>

    <div itemprop="aggregateRating" itemscope itemtype="https://schema.org/AggregateRating">
      <meta itemprop="ratingValue" content="4.5">
      <meta itemprop="ratingCount" content="120">
      <meta itemprop="bestRating" content="5">
    </div>

    <div itemprop="nutrition" itemscope itemtype="https://schema.org/NutritionInformation">
      <span itemprop="calories">300</span>
      <span itemprop="fatContent">12 g</span>
    </div>

    <ul>
      <li itemprop="recipeIngredient">1 cup flour</li>
      <li itemprop="recipeIngredient" itemscope itemtype="https://schema.org/PropertyValue">
        <span itemprop="value">2</span>
        <span itemprop="unitText">cups</span>
        <span itemprop="name">sugar</span>
      </li>
    </ul>

    <ol>
      <li itemprop="recipeInstructions" itemscope itemtype="https://schema.org/HowToStep">
        <span itemprop="text">Preheat the oven.</span>
      </li>
      <li itemprop="recipeInstructions" itemscope itemtype="https://schema.org/HowToSection">
        <meta itemprop="name" content="Batter">
        <ol>
          <li itemprop="itemListElement" itemscope itemtype="https://schema.org/HowToStep">
            <span itemprop="name">First step</span>
            <span itemprop="text">First step. Mix the dry ingredients.</span>
          </li>
          <li itemprop="itemListElement" itemscope itemtype="https://schema.org/HowToStep">
            <meta itemprop="text" content="Whisk in the milk.">
          </li>
        </ol>
      </li>
    </ol>
  </article>
</body>
</html>`)

	if !data.Available() {
		t.Fatal("schema not available")
	}
	if got := data.Format(); got != "microdata" {
		t.Fatalf("Format = %q", got)
	}
	if got, err := data.SiteName(); err != nil || got != "Example Kitchen" {
		t.Fatalf("SiteName = %q, %v", got, err)
	}
	if got, err := data.Title(); err != nil || got != "Chocolate Cake" {
		t.Fatalf("Title = %q, %v", got, err)
	}
	if got, err := data.Author(); err != nil || got != "Jane Doe" {
		t.Fatalf("Author = %q, %v", got, err)
	}
	if got, err := data.PrepTime(); err != nil || got != 10 {
		t.Fatalf("PrepTime = %d, %v", got, err)
	}
	if got, err := data.CookTime(); err != nil || got != 20 {
		t.Fatalf("CookTime = %d, %v", got, err)
	}
	if got, err := data.TotalTime(); err != nil || got != 30 {
		t.Fatalf("TotalTime = %d, %v", got, err)
	}
	if got, err := data.Yields(); err != nil || got != "4 servings" {
		t.Fatalf("Yields = %q, %v", got, err)
	}
	if got, err := data.Image(); err != nil || got != "https://example.com/cake.jpg" {
		t.Fatalf("Image = %q, %v", got, err)
	}
	if got, err := data.Category(); err != nil || got != "Dessert,Baking" {
		t.Fatalf("Category = %q, %v", got, err)
	}
	if got, err := data.Cuisine(); err != nil || got != "Italian" {
		t.Fatalf("Cuisine = %q, %v", got, err)
	}
	if got, err := data.Keywords(); err != nil || len(got) != 2 || got[0] != "easy" || got[1] != "weeknight" {
		t.Fatalf("Keywords = %v, %v", got, err)
	}
	if got, err := data.Ratings(); err != nil || got != 4.5 {
		t.Fatalf("Ratings = %v, %v", got, err)
	}
	if got, err := data.RatingsCount(); err != nil || got != 120 {
		t.Fatalf("RatingsCount = %d, %v", got, err)
	}
	nutrients := data.Nutrients()
	if nutrients["calories"] != "300" || nutrients["fatContent"] != "12 g" {
		t.Fatalf("Nutrients = %v", nutrients)
	}
	ingredients := data.Ingredients()
	if len(ingredients) != 2 || ingredients[0] != "1 cup flour" || ingredients[1] != "2 cups sugar" {
		t.Fatalf("Ingredients = %v", ingredients)
	}
	wantInstructions := "Preheat the oven.\nBatter\nFirst step. Mix the dry ingredients.\nWhisk in the milk."
	if got := data.Instructions(); got != wantInstructions {
		t.Fatalf("Instructions = %q, want %q", got, wantInstructions)
	}
	if got := data.Raw()["url"]; got != "https://example.com/chocolate-cake" {
		t.Fatalf("url = %#v", got)
	}

	instructions, ok := data.Raw()["recipeInstructions"].([]any)
	if !ok || len(instructions) != 2 {
		t.Fatalf("recipeInstructions = %#v", data.Raw()["recipeInstructions"])
	}
	section, ok := instructions[1].(map[string]any)
	if !ok || section["@type"] != "HowToSection" || section["name"] != "Batter" {
		t.Fatalf("HowToSection = %#v", instructions[1])
	}
	steps, ok := section["itemListElement"].([]any)
	if !ok || len(steps) != 2 {
		t.Fatalf("itemListElement = %#v", section["itemListElement"])
	}
	if step, ok := steps[0].(map[string]any); !ok || step["@type"] != "HowToStep" {
		t.Fatalf("HowToStep = %#v", steps[0])
	}
}

func TestExtractMicrodataInlineText(t *testing.T) {
	data := extractMicrodataPage(t, `<!doctype html>
<html>
<body>
  <div itemscope itemtype="https://schema.org/Recipe">
    <meta itemprop="name" content="Inline Text">
    <ul>
      <li itemprop="recipeIngredient">2 <span>Tortillas</span>, (wheat/regular)</li>
    </ul>
    <table>
      <tr itemprop="recipeIngredient"><td>1</td><td>cup</td><th>flour</th></tr>
    </table>
  </div>
</body>
</html>`)

	ingredients := data.Ingredients()
	if len(ingredients) != 2 {
		t.Fatalf("Ingredients = %v", ingredients)
	}
	if ingredients[0] != "2 Tortillas, (wheat/regular)" {
		t.Fatalf("Ingredients[0] = %q", ingredients[0])
	}
	if ingredients[1] != "1 cup flour" {
		t.Fatalf("Ingredients[1] = %q", ingredients[1])
	}
}

func TestExtractMicrodataNestedHowToStep(t *testing.T) {
	data := extractMicrodataPage(t, `<!doctype html>
<html>
<body>
  <div itemscope itemtype="http://schema.org/Recipe">
    <meta itemprop="name" content="Nested Steps">
    <p itemprop="recipeInstructions">Toss the salad.</p>
    <div itemprop="recipeInstructions" itemscope itemtype="http://schema.org/HowToStep">
      <div itemprop="itemListElement" itemscope itemtype="http://schema.org/HowToStep">
        <meta itemprop="text" content="Nested step.">
      </div>
    </div>
  </div>
</body>
</html>`)

	if !data.Available() {
		t.Fatal("schema not available")
	}
	if got := data.Instructions(); got != "Toss the salad.\nNested step." {
		t.Fatalf("Instructions = %q", got)
	}
}

func TestExtractMicrodataNoRecipe(t *testing.T) {
	data := extractMicrodataPage(t, `<!doctype html>
<html>
<body>
  <div itemscope itemtype="https://schema.org/WebSite">
    <meta itemprop="name" content="Example Kitchen">
  </div>
  <div itemscope itemtype="https://schema.org/Article">
    <h1 itemprop="headline">News</h1>
  </div>
</body>
</html>`)

	if data.Available() {
		t.Fatal("schema should not be available")
	}
	if got := data.Format(); got != "" {
		t.Fatalf("Format = %q", got)
	}
	if data.Raw() != nil {
		t.Fatalf("Raw = %#v", data.Raw())
	}
	if _, err := data.Title(); !errors.Is(err, ErrNotAvailable) {
		t.Fatalf("Title error = %v", err)
	}
	if got := data.Ingredients(); len(got) != 0 {
		t.Fatalf("Ingredients = %v", got)
	}
	if got := data.Instructions(); got != "" {
		t.Fatalf("Instructions = %q", got)
	}
	if _, err := data.SiteName(); !errors.Is(err, ErrNotAvailable) {
		t.Fatalf("SiteName error = %v", err)
	}
}

func TestExtractMicrodataInvalidUTF8PropertyName(t *testing.T) {
	t.Parallel()
	if got := microdataPropertyName("\xa4sChemA.org0"); got != "" {
		t.Fatalf("microdataPropertyName = %q, want empty", got)
	}
	data := extractMicrodataPage(t, "<div itemscope itemtype=\"Recipe\"><b itemprop=\"\xa4sChemA.org0\">x</b></div>")
	if !data.Available() {
		t.Fatal("recipe item was not found")
	}
}
