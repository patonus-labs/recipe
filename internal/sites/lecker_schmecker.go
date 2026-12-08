package sites

// LeckerSchmecker ports recipe_scrapers.leckerschmecker.
// Hosts: leckerschmecker.me
// Implemented fields: equipment, host
var leckerSchmeckerScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": Equipment,
	},
}
