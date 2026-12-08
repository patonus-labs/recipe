package sites

// DeliciouslySprinkled ports recipe_scrapers.deliciouslysprinkled for deliciouslysprinkled.com.
var deliciouslySprinkledScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": Equipment,
	},
}
