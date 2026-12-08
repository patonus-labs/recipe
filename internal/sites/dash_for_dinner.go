package sites

// DashForDinner ports recipe_scrapers.DashForDinner for dashfordinner.com.
var dashForDinnerScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": Equipment,
	},
}
