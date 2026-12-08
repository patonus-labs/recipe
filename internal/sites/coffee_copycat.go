package sites

// CoffeeCopycat ports recipe_scrapers.coffeecopycat for coffeecopycat.com.
var coffeeCopycatScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": Equipment,
	},
}
