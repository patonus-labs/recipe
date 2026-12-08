package sites

// FitHealthyMacros ports recipe_scrapers.FitHealthyMacros for fithealthymacros.com.
var fitHealthyMacrosScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": Equipment,
	},
}
