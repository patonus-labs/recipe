package sites

// plowingThroughLifeScraper ports recipe_scrapers.PlowingThroughLife.
var plowingThroughLifeScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": Equipment,
	},
}
