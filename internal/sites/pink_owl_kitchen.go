package sites

// PinkOwlKitchen ports recipe_scrapers.PinkOwlKitchen for pinkowlkitchen.com.
var pinkOwlKitchenScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": Equipment,
	},
}
