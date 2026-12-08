package sites

// Fantabulosity ports recipe_scrapers.fantabulosity.
// Hosts: fantabulosity.com
// Implemented fields: equipment, host
var fantabulosityScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": Equipment,
	},
}
