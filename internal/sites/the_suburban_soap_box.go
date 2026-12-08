package sites

// theSuburbanSoapBoxScraper ports recipe_scrapers.TheSuburbanSoapBox.
var theSuburbanSoapBoxScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": Equipment,
	},
}
