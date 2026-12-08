package sites

// eatingOnADimeScraper ports recipe_scrapers.EatingOnADime.
var eatingOnADimeScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": Equipment,
	},
}
