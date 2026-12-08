package sites

// PeelWithZeal ports recipe_scrapers.peelwithzeal.
// Hosts: peelwithzeal.com
// Implemented fields: equipment, host
var peelWithZealScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": Equipment,
	},
}
