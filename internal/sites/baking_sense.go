package sites

// BakingSense ports recipe_scrapers.BakingSense for baking-sense.com.
var bakingSenseScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": Equipment,
	},
}
