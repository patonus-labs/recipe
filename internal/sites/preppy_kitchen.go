package sites

// PreppyKitchen ports recipe_scrapers.preppykitchen for preppykitchen.com.
var preppyKitchenScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": Equipment,
	},
}
