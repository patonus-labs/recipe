package sites

// averieCooksScraper ports recipe_scrapers.AverieCooks.
var averieCooksScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": Equipment,
	},
}
