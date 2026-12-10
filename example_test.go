package recipe_test

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/patonus-labs/recipe"
)

func ExampleScrape() {
	_, err := recipe.Scrape([]byte("<html></html>"), "")
	fmt.Println(errors.Is(err, recipe.ErrNotFound))
	// Output: true
}

func ExampleScrape_recipe() {
	html := []byte(`<html><head><script type="application/ld+json">{
	  "@context": "https://schema.org",
	  "@type": "Recipe",
	  "name": "Pancakes",
	  "recipeIngredient": ["1 cup flour", "1 egg"],
	  "recipeInstructions": ["Mix.", "Cook."]
	}</script></head></html>`)

	r, err := recipe.Scrape(html, "")
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(r.Title)
	fmt.Println(len(r.Ingredients))
	// Output:
	// Pancakes
	// 2
}

func ExampleScrapeReader() {
	html := `<html><head><script type="application/ld+json">{"@context":"https://schema.org","@type":"Recipe","name":"Soup","recipeIngredient":["water"],"recipeInstructions":["Boil."]}</script></head></html>`
	r, err := recipe.ScrapeReader(strings.NewReader(html), "")
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(r.Title)
	// Output: Soup
}

func ExampleScrape_incomplete() {
	html := []byte(`<html><head><script type="application/ld+json">{"@context":"https://schema.org","@type":"Recipe","name":"Empty"}</script></head></html>`)
	_, err := recipe.Scrape(html, "", recipe.WithRequireComplete())
	var incomplete *recipe.IncompleteError
	fmt.Println(errors.As(err, &incomplete))
	// Output: true
}

func ExampleSupportedHosts() {
	fmt.Println(slices.Contains(recipe.SupportedHosts(), "allrecipes.com"))
	// Output: true
}
