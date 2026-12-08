package sites

import "github.com/patonus-labs/recipe/internal/normalize"

// MundoDeReceitasBimby ports recipe_scrapers.MundoDeReceitasBimby for
// mundodereceitasbimby.com.pt.
var mundoDeReceitasBimbyScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"author": func(ctx *Context) (any, bool, error) {
			return normalize.String(Text(ctx, "span.recipe-author a")), true, nil
		},
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return Grouped(ctx, ".h5.padding-bottom-5.padding-top-5", "ul > li[itemprop='recipeIngredient']")
		},
		"language": func(ctx *Context) (any, bool, error) {
			return Attr(ctx, "meta[property='og:locale']", "content"), true, nil
		},
		"site_name": func(*Context) (any, bool, error) {
			return "Mundo de Receitas Bimby", true, nil
		},
	},
}
