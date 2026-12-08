package sites

// myKitchen101enScraper ports recipe_scrapers.MyKitchen101en.
var myKitchen101enScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": Equipment,
	},
}
