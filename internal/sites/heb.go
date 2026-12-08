package sites

import "strings"

// HEB ports recipe_scrapers.HEB for heb.com.
// Implemented fields: host, image, ingredients, instructions, title,
// total_time, yields
var hEBScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"image": func(ctx *Context) (any, bool, error) {
			return hebImage(ctx), true, nil
		},
		"ingredients": func(ctx *Context) (any, bool, error) {
			return Texts(ctx, `div[data-qe-id="recipeIngredientsContainer"] li`), true, nil
		},
		"instructions": func(ctx *Context) (any, bool, error) {
			return hebInstructions(ctx), true, nil
		},
		"title": func(ctx *Context) (any, bool, error) {
			if ctx == nil || ctx.DOM == nil {
				return "", true, nil
			}
			return ctx.DOM.Text(`h1[data-qe-id="recipeTitle"]`), true, nil
		},
		"total_time": func(ctx *Context) (any, bool, error) {
			return Minutes(ctx, `span[data-qe-id="recipeTotalTime"]`)
		},
		"yields": func(ctx *Context) (any, bool, error) {
			return Yields(ctx, `p[data-qe-id="recipeServingSize"]`)
		},
	},
}

func hebInstructions(ctx *Context) any {
	items := Texts(ctx, `div[data-qe-id="recipeInstructionsContainer"] li`)
	if len(items) == 0 {
		return nil
	}
	return strings.Join(items, "\n")
}

func hebImage(ctx *Context) any {
	if ctx == nil || ctx.DOM == nil {
		return nil
	}
	container := ctx.DOM.Selection("div.recipeimage")
	if container == nil {
		return nil
	}
	image := container.Find("img[src]").First()
	if image.Length() == 0 {
		return nil
	}
	src, ok := image.Attr("src")
	if !ok {
		return nil
	}
	return src
}
