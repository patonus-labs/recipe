package sites

// joCooksScraper ports recipe_scrapers.JoCooks.
var joCooksScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": Equipment,
	},
}
