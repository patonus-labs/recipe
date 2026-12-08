package sites

// BrokenOvenBaking ports recipe_scrapers.brokenovenbaking.
// Hosts: brokenovenbaking.com
// Implemented fields: equipment, host
var brokenOvenBakingScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": Equipment,
	},
}
