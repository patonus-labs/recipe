package sites

// SavoryNothings ports recipe_scrapers.SavoryNothings for savorynothings.com.
var savoryNothingsScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": Equipment,
	},
}
