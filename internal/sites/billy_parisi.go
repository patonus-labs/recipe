package sites

// BillyParisi ports recipe_scrapers.billyparisi.
// Hosts: billyparisi.com
// Implemented fields: equipment, host
var billyParisiScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": Equipment,
	},
}
