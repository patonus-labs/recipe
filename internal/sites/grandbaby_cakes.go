package sites

// GrandbabyCakes ports recipe_scrapers.grandbabycakes.
// Hosts: grandbaby-cakes.com
// Implemented fields: equipment, host
var grandbabyCakesScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": Equipment,
	},
}
