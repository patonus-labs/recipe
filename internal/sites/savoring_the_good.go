package sites

// savoringTheGoodScraper ports recipe_scrapers.SavoringTheGood.
var savoringTheGoodScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": Equipment,
	},
}
