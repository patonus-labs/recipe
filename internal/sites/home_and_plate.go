package sites

// homeAndPlateScraper ports recipe_scrapers.HomeAndPlate.
var homeAndPlateScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": Equipment,
	},
}
