package sites

// aBeautifulMessScraper ports recipe_scrapers.ABeautifulMess.
var aBeautifulMessScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": Equipment,
	},
}
