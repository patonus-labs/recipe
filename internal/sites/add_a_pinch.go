package sites

// addAPinchScraper ports recipe_scrapers.AddAPinch.
var addAPinchScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": Equipment,
	},
}
