package sites

// AmazingRibs ports recipe_scrapers.amazingribs for amazingribs.com.
var amazingRibsScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": Equipment,
	},
}
