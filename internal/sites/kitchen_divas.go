package sites

// KitchenDivas ports recipe_scrapers.kitchendivas for kitchendivas.com.
var kitchenDivasScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": Equipment,
	},
}
