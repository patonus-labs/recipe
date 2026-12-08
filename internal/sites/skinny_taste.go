package sites

// skinnyTasteScraper ports recipe_scrapers.SkinnyTaste.
var skinnyTasteScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": Equipment,
	},
}
