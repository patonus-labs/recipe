package sites

// StacyLing ports recipe_scrapers.stacyling.
// Hosts: stacyling.com
// Implemented fields: equipment, host
var stacyLingScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": Equipment,
	},
}
