package sites

// CastIronSkilletCooking ports recipe_scrapers.castironskilletcooking.
// Hosts: castironskilletcooking.com
// Implemented fields: equipment, host
var castIronSkilletCookingScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": Equipment,
	},
}
