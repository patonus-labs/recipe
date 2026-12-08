package sites

// BowlOfDelicious ports recipe_scrapers.bowlofdelicious for bowlofdelicious.com.
var bowlOfDeliciousScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": Equipment,
	},
}
