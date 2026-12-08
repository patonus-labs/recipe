package sites

// ChewOutLoud ports recipe_scrapers.ChewOutLoud for chewoutloud.com.
var chewOutLoudScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": Equipment,
	},
}
