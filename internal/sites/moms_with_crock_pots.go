package sites

// MomsWithCrockPots ports recipe_scrapers.momswithcrockpots for momswithcrockpots.com.
var momsWithCrockPotsScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": Equipment,
	},
}
