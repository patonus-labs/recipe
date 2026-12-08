package sites

// ministryOfCurryScraper ports recipe_scrapers.MinistryOfCurry.
var ministryOfCurryScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": Equipment,
	},
}
