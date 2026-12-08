package sites

// OneSweetAppetite ports recipe_scrapers.OneSweetAppetite for onesweetappetite.com.
var oneSweetAppetiteScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": Equipment,
	},
}
