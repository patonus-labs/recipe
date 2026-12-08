package sites

// CambreaBakes ports recipe_scrapers.cambreabakes for cambreabakes.com.
var cambreaBakesScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": Equipment,
	},
}
