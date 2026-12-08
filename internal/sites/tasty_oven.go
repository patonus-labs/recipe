package sites

// TastyOven ports recipe_scrapers.tastyoven.
// Hosts: tastyoven.com
// Implemented fields: equipment, host
var tastyOvenScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": Equipment,
	},
}
