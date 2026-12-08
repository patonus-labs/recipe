package sites

// theKitchenCommunityScraper ports recipe_scrapers.TheKitchenCommunity.
var theKitchenCommunityScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": Equipment,
	},
}
