package schema

import (
	"strings"
	"testing"
)

const pageTemplate = `<html><head><script type="application/ld+json">%s</script></head></html>`

func parseJSONLD(t *testing.T, body string) *Data {
	t.Helper()
	data, err := Parse([]byte(strings.Replace(pageTemplate, "%s", body, 1)))
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestSimple(t *testing.T) {
	data := parseJSONLD(t, `{
  "@context": "https://schema.org",
  "@type": "Recipe",
  "name": "Test Recipe",
  "recipeIngredient": ["1 slice of bread", "5g margarine"],
  "recipeInstructions": ["spread the margarine on the bread"]
}`)
	if !data.Available() {
		t.Fatal("schema not available")
	}
	if got, _ := data.Title(); got != "Test Recipe" {
		t.Fatalf("Title = %q", got)
	}
	ingredients := data.Ingredients()
	if len(ingredients) != 2 || ingredients[0] != "1 slice of bread" || ingredients[1] != "5g margarine" {
		t.Fatalf("Ingredients = %v", ingredients)
	}
	if got := data.Instructions(); got != "spread the margarine on the bread" {
		t.Fatalf("Instructions = %q", got)
	}
}

func TestMultiEntityAggregation(t *testing.T) {
	data := parseJSONLD(t, `[
  {"@context":"https://schema.org","@type":"Recipe","@id":"http://recipe.test/template","name":"Test Recipe"},
  {"@context":"https://schema.org","@type":"Recipe","@id":"http://recipe.test/other","name":"Another great test recipe"},
  {"@context":"https://schema.org","@type":"WebPage","@id":"http://recipe.test/template","mainEntity":{
    "@context":"https://schema.org","@type":"Recipe","@id":"http://recipe.test/template",
    "recipeIngredient":["1 slice of bread","5g margarine"],
    "recipeInstructions":["spread the margarine on the bread"]}}
]`)
	if got, _ := data.Title(); got != "Test Recipe" {
		t.Fatalf("Title = %q", got)
	}
	if got := data.Instructions(); got != "spread the margarine on the bread" {
		t.Fatalf("Instructions = %q", got)
	}
}

func TestPropertyValueIngredients(t *testing.T) {
	data := parseJSONLD(t, `{
  "@context":"https://schema.org","@type":"Recipe","name":"PropertyValue Recipe",
  "recipeIngredient":["3 or 4 ripe bananas, smashed",
    {"@type":"PropertyValue","value":1,"name":"egg"},
    {"@type":"PropertyValue","value":"3/4","name":"sugar","unitCode":"G21"},
    {"@type":"PropertyValue","value":"1/2","name":"flour","unitText":"cup"}],
  "recipeInstructions":"Mix and bake."
}`)
	got := data.Ingredients()
	for _, want := range []string{"3 or 4 ripe bananas, smashed", "1 egg", "3/4 G21 sugar", "1/2 cup flour"} {
		if !contains(got, want) {
			t.Fatalf("ingredients %v missing %q", got, want)
		}
	}
}

func TestHowToShapes(t *testing.T) {
	tests := []struct {
		name string
		json string
		want string
	}{
		{"dict section", `{"@context":"https://schema.org","@type":"Recipe","name":"x","recipeIngredient":[],"recipeInstructions":[
			{"@type":"HowToStep","text":"First step."},
			{"@type":"HowToSection","itemListElement":{"@type":"HowToStep","text":"Wrapped step."}}]}`, "First step.\nWrapped step."},
		{"empty section", `{"@context":"https://schema.org","@type":"Recipe","name":"x","recipeIngredient":[],"recipeInstructions":[
			{"@type":"HowToStep","text":"First step."},{"@type":"HowToSection"}]}`, "First step."},
		{"mixed", `{"@context":"https://schema.org","@type":"Recipe","name":"x","recipeIngredient":[],"recipeInstructions":[
			{"@type":"HowToStep","text":"Prep."},
			{"@type":"HowToSection","name":"Standard section","itemListElement":[{"@type":"HowToStep","text":"List step one."},{"@type":"HowToStep","text":"List step two."}]},
			{"@type":"HowToSection","name":"Wrapped section","itemListElement":{"@type":"HowToStep","text":"Dict step."}}]}`,
			"Prep.\nStandard section\nList step one.\nList step two.\nWrapped section\nDict step."},
		{"tips ignored", `{"@context":"https://schema.org","@type":"Recipe","name":"x","recipeIngredient":[],"recipeInstructions":[
			{"@type":"HowToStep","text":"Slice the leek."},
			{"@type":"HowToStep","text":"Serve.","itemListElement":[{"@type":"HowToTip","text":"Keep the green parts for a soup."}]}]}`,
			"Slice the leek.\nServe."},
		{"nested step", `{"@context":"https://schema.org","@type":"Recipe","name":"x","recipeIngredient":[],"recipeInstructions":[
			{"@type":"HowToStep","text":"First step."},
			{"@type":"HowToStep","itemListElement":{"@type":"HowToStep","text":"Nested step."}}]}`,
			"First step.\nNested step."},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			data := parseJSONLD(t, test.json)
			if got := data.Instructions(); got != test.want {
				t.Fatalf("Instructions = %q, want %q", got, test.want)
			}
		})
	}
}

func TestDietaryRestrictions(t *testing.T) {
	data := parseJSONLD(t, `{"@context":"https://schema.org","@type":"Recipe","name":"x","recipeIngredient":[],"recipeInstructions":[],
	"suitableForDiet":["https://schema.org/VegetarianDiet",{"@type":"Diet","name":"Vegan"},{"@type":"Diet","name":"Mediterranean"}]}`)
	got, err := data.DietaryRestrictions()
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"Vegetarian Diet", "Vegan", "Mediterranean"}
	if len(got) != len(want) {
		t.Fatalf("DietaryRestrictions = %v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("DietaryRestrictions = %v", got)
		}
	}
}

func contains(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}

func TestZeitWochenmarktItemListMode(t *testing.T) {
	body := `{
  "@context": "https://schema.org",
  "@type": "ItemList",
  "itemListElement": [{
    "@type": "ListItem",
    "position": 1,
    "item": {
      "@type": "Recipe",
      "name": "ItemList Recipe",
      "recipeYield": "2 servings",
      "totalTime": "PT30M"
    }
  }]
}`
	data, err := ParseMode([]byte(strings.Replace(pageTemplate, "%s", body, 1)), ZeitWochenmarktMode)
	if err != nil {
		t.Fatal(err)
	}
	if !data.Available() {
		t.Fatal("schema not available")
	}
	if got, _ := data.Title(); got != "ItemList Recipe" {
		t.Fatalf("Title = %q", got)
	}
	if got, _ := data.Yields(); got != "2 servings" {
		t.Fatalf("Yields = %q", got)
	}
	if got, _ := data.TotalTime(); got != 30 {
		t.Fatalf("TotalTime = %d", got)
	}
}

func TestRatingsZeroSemantics(t *testing.T) {
	body := `{"@context":"https://schema.org","@type":"Recipe","name":"x","aggregateRating":{"@type":"AggregateRating","ratingValue":0}}`
	data := parseJSONLD(t, body)
	if _, err := data.Ratings(); err == nil {
		t.Fatal("numeric zero rating should be unavailable")
	}

	body = `{"@context":"https://schema.org","@type":"Recipe","name":"x","aggregateRating":{"@type":"AggregateRating","ratingValue":"0.0"}}`
	data = parseJSONLD(t, body)
	if _, err := data.Ratings(); err == nil {
		t.Fatal("string zero rating should be unavailable")
	}
}

func TestAuthorStripsMarkup(t *testing.T) {
	t.Parallel()
	body := `{"@context":"https://schema.org","@type":"Recipe","name":"x","author":"<a href=\"/people/uno\">Uno Cookbook</a>"}`
	data := parseJSONLD(t, body)
	got, err := data.Author()
	if err != nil || got != "Uno Cookbook" {
		t.Fatalf("Author = %q, %v", got, err)
	}
}

func TestRatingsNormalizesScale(t *testing.T) {
	t.Parallel()
	body := `{"@context":"https://schema.org","@type":"Recipe","name":"x","aggregateRating":{"@type":"AggregateRating","ratingValue":"97.7","bestRating":"100"}}`
	data := parseJSONLD(t, body)
	got, err := data.Ratings()
	if err != nil || got != 4.89 {
		t.Fatalf("Ratings = %v, %v, want 4.89", got, err)
	}

	body = `{"@context":"https://schema.org","@type":"Recipe","name":"x","aggregateRating":{"@type":"AggregateRating","ratingValue":"7.9","bestRating":"10"}}`
	data = parseJSONLD(t, body)
	got, err = data.Ratings()
	if err != nil || got != 3.95 {
		t.Fatalf("Ratings = %v, %v, want 3.95", got, err)
	}
}

func TestCDATAWrappedJSONLD(t *testing.T) {
	body := "// <![CDATA[\n" + `{"@context":"https://schema.org","@type":"Recipe","name":"CDATA Recipe","recipeIngredient":["1 thing"],"recipeInstructions":["do it"]}` + "\n// ]]>"
	data := parseJSONLD(t, body)
	if !data.Available() {
		t.Fatal("schema not available")
	}
	if got, _ := data.Title(); got != "CDATA Recipe" {
		t.Fatalf("Title = %q", got)
	}
}

func TestPaulaDeenModeRepairsTrailingSemicolon(t *testing.T) {
	html := strings.Replace(pageTemplate, "%s",
		`{"@context":"https://schema.org","@type":"Recipe","name":"Repaired","recipeCuisine":"Southern"};`, 1)
	data, err := ParseMode([]byte(html), PaulaDeenMode)
	if err != nil {
		t.Fatal(err)
	}
	if !data.Available() {
		t.Fatal("schema not available")
	}
	if got, _ := data.Title(); got != "Repaired" {
		t.Fatalf("Title = %q", got)
	}
	if got, _ := data.Cuisine(); got != "Southern" {
		t.Fatalf("Cuisine = %q", got)
	}
}
