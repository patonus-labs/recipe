package sites

// ModernHoney ports recipe_scrapers.ModernHoney for modernhoney.com.
var modernHoneyScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": Equipment,
	},
}
