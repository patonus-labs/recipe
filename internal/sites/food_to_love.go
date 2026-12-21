package sites

// FoodToLove registers foodtolove.com.au as a supported site. The archived
// recipe pages publish schema.org Recipe microdata that the generic pipeline
// already extracts; no field override is needed. The live domain now redirects
// to womensweeklyfood.com.au.
var foodToLoveScraper = &Scraper{
	Fields: map[string]FieldFunc{},
}
