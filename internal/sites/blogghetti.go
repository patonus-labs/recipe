package sites

// Blogghetti ports recipe_scrapers.Blogghetti for blogghetti.com.
var blogghettiScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": Equipment,
	},
}
