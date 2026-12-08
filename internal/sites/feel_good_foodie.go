package sites

// feelGoodFoodieScraper ports recipe_scrapers.FeelGoodFoodie.
var feelGoodFoodieScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": Equipment,
	},
}
