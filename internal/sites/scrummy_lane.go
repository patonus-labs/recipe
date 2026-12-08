package sites

// ScrummyLane ports recipe_scrapers.scrummylane for scrummylane.com.
var scrummyLaneScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": Equipment,
	},
}
