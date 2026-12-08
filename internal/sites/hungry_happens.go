package sites

// HungryHappens ports recipe_scrapers.hungryhappens for hungryhappens.net.
var hungryHappensScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": Equipment,
	},
}
