package sites

// SimplyScratch ports recipe_scrapers.simplyscratch.
// Hosts: simplyscratch.com
// Implemented fields: equipment, host
var simplyScratchScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": Equipment,
	},
}
