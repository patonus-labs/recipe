package sites

// AubreysKitchen ports recipe_scrapers.aubreyskitchen.
// Hosts: aubreyskitchen.com
// Implemented fields: equipment, host
var aubreysKitchenScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": Equipment,
	},
}
