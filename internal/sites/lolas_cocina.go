package sites

// LolasCocina ports recipe_scrapers.lolascocina.
// Hosts: lolascocina.com
// Implemented fields: equipment, host
var lolasCocinaScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": Equipment,
	},
}
