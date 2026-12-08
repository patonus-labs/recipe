package sites

// gimmeSomeOvenScraper ports recipe_scrapers.GimmeSomeOven.
var gimmeSomeOvenScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": Equipment,
	},
}
