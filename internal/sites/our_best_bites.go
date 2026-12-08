package sites

// OurBestBites ports recipe_scrapers.ourbestbites for ourbestbites.com.
var ourBestBitesScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": Equipment,
	},
}
