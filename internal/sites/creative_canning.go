package sites

// CreativeCanning ports recipe_scrapers.creativecanning.
// Hosts: creativecanning.com
// Implemented fields: equipment, host
var creativeCanningScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": Equipment,
	},
}
