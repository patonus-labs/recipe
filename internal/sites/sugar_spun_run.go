package sites

// sugarSpunRunScraper ports recipe_scrapers.SugarSpunRun.
var sugarSpunRunScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": Equipment,
	},
}
