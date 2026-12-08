package sites

// WeDishItUp ports recipe_scrapers.wedishitup for wedishitup.com.
var weDishItUpScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": Equipment,
	},
}
