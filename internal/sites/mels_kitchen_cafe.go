package sites

// MelsKitchenCafe ports recipe_scrapers.melskitchencafe.
// Hosts: melskitchencafe.com
// Implemented fields: equipment, host
var melsKitchenCafeScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": Equipment,
	},
}
