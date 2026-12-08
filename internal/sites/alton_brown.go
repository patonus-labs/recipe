package sites

// AltonBrown ports recipe_scrapers.AltonBrown for altonbrown.com.
var altonBrownScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": Equipment,
	},
}
