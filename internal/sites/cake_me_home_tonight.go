package sites

// CakeMeHomeTonight ports recipe_scrapers.CakeMeHomeTonight for cakemehometonight.com.
var cakeMeHomeTonightScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": Equipment,
	},
}
