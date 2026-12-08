package sites

// EmmiKochtEinfach ports recipe_scrapers.emmikochteinfach for emmikochteinfach.de.
var emmiKochtEinfachScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": Equipment,
	},
}
