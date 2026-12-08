package sites

// SheLikesFood ports recipe_scrapers.SheLikesFood.
// Hosts: shelikesfood.com
// Implemented fields: host, ingredient_groups
var sheLikesFoodScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return Grouped(
				ctx,
				".tasty-recipes-ingredients p",
				".tasty-recipes-ingredients ul li",
			)
		},
	},
}
