package sites

// GlueSticksBlog registers gluesticksblog.com as a supported site. The page
// publishes Recipe JSON-LD that the generic pipeline already extracts; no
// field override is needed.
var glueSticksBlogScraper = &Scraper{
	Fields: map[string]FieldFunc{},
}
