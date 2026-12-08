package sites

// Thinlicious ports recipe_scrapers.Thinlicious for thinlicious.com.
var thinliciousScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": Equipment,
	},
}
