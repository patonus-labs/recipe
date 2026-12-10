package schema

import (
	"testing"
)

var fuzzSchemaModes = []Mode{
	DefaultMode,
	ChefkochMode,
	MadameMode,
	EinfachKochenMode,
	ZeitWochenmarktMode,
	PaulaDeenMode,
}

// FuzzParseJSONLD exercises JSON-LD extraction in every site-specific schema
// mode. Malformed JSON, wrong JSON types, @graph shapes, and instruction
// nesting all reach the same field decoders, so the target checks that every
// getter is panic-free and that availability and format stay consistent.
func FuzzParseJSONLD(f *testing.F) {
	for _, seed := range []string{
		`<html></html>`,
		`<html><head><script type="application/ld+json">{"@context":"https://schema.org","@type":"Recipe","name":"Test","recipeIngredient":["1 egg"],"recipeInstructions":["Cook."]}</script></head></html>`,
		`<html><head><script type="application/ld+json">{"@context":"https://schema.org","@graph":[{"@type":"WebSite","name":"Kitchen"},{"@type":"Person","@id":"#a","name":"A"},{"@type":"Recipe","@id":"#r","name":"Graph","author":{"@id":"#a"},"recipeInstructions":{"@type":"HowToSection","name":"Bake","itemListElement":{"@type":"HowToStep","text":"Mix."}},"nutrition":{"calories":100},"recipeYield":["4 servings",4],"suitableForDiet":[{"@type":"Diet","name":"Vegan"}]}]}</script></head></html>`,
		`<html><head><script type="application/ld+json">[{"@type":"WebPage","mainEntity":{"@type":"Recipe","name":"Page"}},{"@type":"Recipe","name":"Page","recipeIngredient":null}]</script></head></html>`,
		`<html><head><script type="application/ld+json">{"@type":"ItemList","itemListElement":[{"item":{"@type":"Recipe","name":"Listed","recipeIngredient":[],"recipeInstructions":[]}}]}</script></head></html>`,
		`<html><head><script type="application/ld+json">//<![CDATA[
{"@type":"Recipe","name":"CDATA","recipeIngredient":"one thing","recipeInstructions":"do it",}
]]>//</script></head></html>`,
		`<html><head><script type="application/ld+json">{"@type":"Recipe","name":"Paula"};</script></head><body><script type="application/ld+json">{"@type":"Recipe","name":"Paula 2","recipeIngredient":["x"],"recipeInstructions":"y"}</script></body></html>`,
		`<html><head><script type="application/ld+json">{not json</script></head></html>`,
		`<html><head><script type="application/ld+json">{"@type":["Recipe","NewsArticle"],"name":["Not","A","String"],"recipeIngredient":[["nested"],{"@type":"PropertyValue","value":1,"name":"egg","unitText":"piece"}],"recipeInstructions":[{"@type":"HowToStep","text":["first","second"],"name":"Step"},{"@type":"HowToTip","text":"tip"}]}</script></head></html>`,
		string([]byte{'<', 'h', 't', 'm', 'l', '>', 0xff, 0xfe, '<', '/', 'h', 't', 'm', 'l', '>'}),
	} {
		f.Add([]byte(seed), 0)
	}

	for index := range fuzzSchemaModes {
		f.Add([]byte(`<html><head><script type="application/ld+json">{"@type":"Recipe","name":"Mode","recipeIngredient":["1"],"recipeInstructions":"2"}</script></head></html>`), index)
	}

	f.Fuzz(func(t *testing.T, html []byte, modeIndex int) {
		if len(html) > 512<<10 {
			return
		}

		index := ((modeIndex % len(fuzzSchemaModes)) + len(fuzzSchemaModes)) % len(fuzzSchemaModes)
		mode := fuzzSchemaModes[index]
		data, err := ParseMode(html, mode)
		if err != nil {
			if data != nil {
				t.Fatalf("ParseMode returned data with error: %v", err)
			}
			return
		}
		if data == nil {
			t.Fatal("ParseMode returned nil data and nil error")
		}

		if data.Available() {
			if data.Raw() == nil {
				t.Fatal("Available data has nil Raw")
			}
			if data.Format() == "" {
				t.Fatal("Available data has empty Format")
			}
		} else if data.Format() != "" {
			t.Fatalf("Unavailable data has Format %q", data.Format())
		}
		switch data.Format() {
		case "", "json-ld", "microdata":
		default:
			t.Fatalf("unexpected Format %q", data.Format())
		}

		fuzzExerciseData(data)
	})
}

// FuzzParseMicrodata exercises the custom microdata walker directly so JSON-LD
// pages do not mask it.
func FuzzParseMicrodata(f *testing.F) {
	for _, seed := range []string{
		`<html></html>`,
		`<div itemscope itemtype="https://schema.org/Recipe"><h1 itemprop="name">Micro</h1><meta itemprop="recipeYield" content="4 servings"><ul><li itemprop="recipeIngredient">1 egg</li></ul><div itemprop="recipeInstructions"><ol><li itemscope itemtype="https://schema.org/HowToStep"><span itemprop="text">Cook.</span></li></ol></div></div>`,
		`<div itemscope itemtype="https://schema.org/Recipe"><div itemprop="author" itemscope itemtype="https://schema.org/Person"><span itemprop="name">A</span></div><div itemprop="aggregateRating" itemscope itemtype="https://schema.org/AggregateRating"><span itemprop="ratingValue">4.5</span><span itemprop="ratingCount">10</span></div><div itemprop="nutrition" itemscope itemtype="https://schema.org/NutritionInformation"><span itemprop="calories">100</span></div></div>`,
		`<div itemscope itemtype="schema:Recipe"><span itemprop="schema:name">Prefixed</span><a itemprop="schema.org/image" href="https://example.com/a.jpg">x</a><time itemprop="totalTime" datetime="PT10M"></time></div>`,
		`<div itemscope itemtype="https://schema.org/Recipe"><span itemprop="name">Unclosed<div><p><ul><li itemprop="recipeIngredient">x`,
		"<div itemscope itemtype=\"Recipe\"><b itemprop=\"\xa4sChemA.org0\">x</b></div>",
		`<div itemscope itemtype="https://example.org/Recipe"><span itemprop="name">Wrong vocabulary</span></div>`,
		`<div itemscope itemtype="https://schema.org/Recipe Recipe"><span itemprop="name">Duplicate types</span></div>`,
	} {
		f.Add([]byte(seed))
	}

	f.Fuzz(func(t *testing.T, html []byte) {
		if len(html) > 512<<10 {
			return
		}

		data, err := extractMicrodata(html)
		if err != nil {
			t.Fatalf("extractMicrodata returned an error for arbitrary HTML: %v", err)
		}
		if data == nil {
			t.Fatal("extractMicrodata returned nil data and nil error")
		}
		if data.Available() {
			if data.Format() != "microdata" {
				t.Fatalf("Available microdata has Format %q", data.Format())
			}
			if data.Raw() == nil {
				t.Fatal("Available microdata has nil Raw")
			}
		} else if data.Format() != "" {
			t.Fatalf("Unavailable microdata has Format %q", data.Format())
		}

		fuzzExerciseData(data)
	})
}

// fuzzExerciseData calls every field getter. Availability only means a Recipe
// map was found; the getters are where malformed JSON types are interpreted,
// so they need direct fuzz coverage.
func fuzzExerciseData(data *Data) {
	_, _ = data.Title()
	_, _ = data.Description()
	_, _ = data.Author()
	_, _ = data.SiteName()
	_, _ = data.Language()
	_, _ = data.Category()
	_, _ = data.Cuisine()
	_, _ = data.Yields()
	_, _ = data.Image()
	_, _ = data.Keywords()
	_, _ = data.DietaryRestrictions()
	_, _ = data.Ratings()
	_, _ = data.RatingsCount()
	_, _ = data.TotalTime()
	_, _ = data.PrepTime()
	_, _ = data.CookTime()
	_, _ = data.CookingMethod()
	data.Ingredients()
	data.Instructions()
	data.Nutrients()
	data.Images()
}
