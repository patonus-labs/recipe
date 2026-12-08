package sites

// Lmld ports recipe_scrapers.lmld for lmld.org.
var lmldScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": Equipment,
	},
}
