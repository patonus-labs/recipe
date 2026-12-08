package sites

// ASweetPeaChef ports recipe_scrapers.asweetpeachef.
// Hosts: asweetpeachef.com
// Implemented fields: equipment, host
var aSweetPeaChefScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": Equipment,
	},
}
