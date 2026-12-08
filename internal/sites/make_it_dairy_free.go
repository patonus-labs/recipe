package sites

// makeItDairyFreeScraper ports recipe_scrapers.MakeItDairyFree.
var makeItDairyFreeScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": Equipment,
	},
}
