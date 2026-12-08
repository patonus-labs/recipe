package sites

// TheMagicalSlowCooker ports recipe_scrapers.themagicalslowcooker for themagicalslowcooker.com.
var theMagicalSlowCookerScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": Equipment,
	},
}
