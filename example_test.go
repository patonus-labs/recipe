package recipe_test

import (
	"errors"
	"fmt"

	"github.com/patonus-labs/recipe"
)

func ExampleScrape() {
	_, err := recipe.Scrape([]byte("<html></html>"), "https://example.com/recipe")
	fmt.Println(errors.Is(err, recipe.ErrNotFound))
	// Output: true
}
