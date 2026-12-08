package sites

// IAmAFoodBlog ports recipe_scrapers.iamafoodblog.
// Hosts: iamafoodblog.com
// Implemented fields: equipment, host
var iAmAFoodBlogScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": Equipment,
	},
}
