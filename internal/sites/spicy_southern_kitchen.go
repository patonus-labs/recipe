package sites

// SpicySouthernKitchen ports recipe_scrapers.spicysouthernkitchen for spicysouthernkitchen.com.
var spicySouthernKitchenScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": Equipment,
	},
}
