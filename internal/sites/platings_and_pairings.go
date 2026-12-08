package sites

// PlatingsAndPairings ports recipe_scrapers.platingsandpairings.
// Hosts: platingsandpairings.com
// Implemented fields: equipment, host
var platingsAndPairingsScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": Equipment,
	},
}
