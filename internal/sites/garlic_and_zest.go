package sites

// GarlicAndZest ports recipe_scrapers.garlicandzest.
// Hosts: garlicandzest.com
// Implemented fields: equipment, host
var garlicAndZestScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": Equipment,
	},
}
