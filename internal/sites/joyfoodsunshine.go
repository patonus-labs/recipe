package sites

// Joyfoodsunshine ports recipe_scrapers.Joyfoodsunshine for
// joyfoodsunshine.com.
var joyfoodsunshineScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": Equipment,
		"ingredients": func(ctx *Context) (any, bool, error) {
			return Texts(ctx, "li.wprm-recipe-ingredient"), true, nil
		},
	},
}
