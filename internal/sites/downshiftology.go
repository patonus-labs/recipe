package sites

// Downshiftology ports recipe_scrapers.downshiftology.
// Hosts: downshiftology.com
// Implemented fields: equipment, host
var downshiftologyScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": Equipment,
	},
}
