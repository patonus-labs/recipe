package sites

// ForkToSpoon ports recipe_scrapers.forktospoon for forktospoon.com.
var forkToSpoonScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": Equipment,
	},
}
