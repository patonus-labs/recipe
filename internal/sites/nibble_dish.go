package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/normalize"
)

// NibbleDish ports recipe_scrapers.NibbleDish for nibbledish.com.
var nibbleDishScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredients": func(ctx *Context) (any, bool, error) {
			return nibbleDishIngredients(ctx), true, nil
		},
		"instructions": nibbleDishInstructions,
	},
}

func nibbleDishIngredients(ctx *Context) []string {
	if ctx == nil {
		return nil
	}
	var schemaIngredients []string
	if ctx.Schema != nil {
		schemaIngredients = ctx.Schema.Ingredients()
	}
	if len(schemaIngredients) > 1 {
		return schemaIngredients
	}
	if ctx.DOM == nil {
		return []string{}
	}
	container := ctx.DOM.Selection("div.recipe-ingredients")
	if container == nil {
		return []string{}
	}
	items := container.Find("li")
	out := make([]string, 0, items.Length())
	items.Each(func(_ int, item *goquery.Selection) {
		out = append(out, normalize.String(item.Text()))
	})
	return out
}

func nibbleDishInstructions(ctx *Context) (any, bool, error) {
	if ctx == nil {
		return nil, false, nil
	}
	var schemaIngredients []string
	if ctx.Schema != nil {
		schemaIngredients = ctx.Schema.Ingredients()
	}
	// Upstream reads schema.ingredients() here, not schema.instructions().
	if len(schemaIngredients) > 1 {
		return schemaIngredients, true, nil
	}
	if ctx.DOM == nil {
		return "", true, nil
	}
	container := ctx.DOM.Selection("div.recipe-instructions")
	if container == nil {
		return "", true, nil
	}
	items := container.Find("li")
	parts := make([]string, 0, items.Length())
	items.Each(func(_ int, item *goquery.Selection) {
		parts = append(parts, normalize.String(item.Text()))
	})
	return strings.Join(parts, "\n"), true, nil
}
