package sites

// ACozyKitchen ports recipe_scrapers.ACozyKitchen for acozykitchen.com.
var aCozyKitchenScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": Equipment,
	},
}
