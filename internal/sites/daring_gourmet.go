package sites

// daringGourmetScraper ports recipe_scrapers.DaringGourmet.
var daringGourmetScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": Equipment,
	},
}
