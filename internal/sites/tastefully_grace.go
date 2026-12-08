package sites

// TastefullyGrace ports recipe_scrapers.TastefullyGrace for tastefullygrace.com.
var tastefullyGraceScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": Equipment,
	},
}
