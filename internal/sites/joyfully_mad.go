package sites

// JoyfullyMad ports recipe_scrapers.JoyfullyMad for joyfullymad.com.
var joyfullyMadScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": Equipment,
	},
}
