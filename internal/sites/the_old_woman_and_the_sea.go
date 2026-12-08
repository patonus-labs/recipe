package sites

// TheOldWomanAndTheSea ports recipe_scrapers.TheOldWomanAndTheSea for
// theoldwomanandthesea.com.
// Implemented fields: description, host, ingredient_groups
var theOldWomanAndTheSeaScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"description": func(ctx *Context) (any, bool, error) {
			return Attr(ctx, `meta[property="og:description"]`, "content"), true, nil
		},
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return Grouped(
				ctx,
				".tasty-recipes-ingredients-body h4",
				".tasty-recipes-ingredients-body p",
			)
		},
	},
}
