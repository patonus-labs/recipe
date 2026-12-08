package sites

// ElaVegan ports recipe_scrapers.ElaVegan for elavegan.com.
var elaVeganScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": Equipment,
	},
}
