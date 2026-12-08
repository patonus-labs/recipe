package sites

// MellisaKNorris ports recipe_scrapers.mellisaknorris for melissaknorris.com.
var mellisaKNorrisScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": Equipment,
	},
}
