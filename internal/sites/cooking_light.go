package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/normalize"
)

// CookingLight ports recipe_scrapers.CookingLight for cookinglight.com.
var cookingLightScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredients": func(ctx *Context) (any, bool, error) {
			return cookingLightIngredients(ctx), true, nil
		},
		"instructions": func(ctx *Context) (any, bool, error) {
			return cookingLightInstructions(ctx), true, nil
		},
		"ratings": func(ctx *Context) (any, bool, error) {
			if ctx == nil || ctx.Schema == nil {
				return nil, true, nil
			}
			value, err := ctx.Schema.Ratings()
			if err != nil {
				return nil, true, nil
			}
			return value, true, nil
		},
	},
}

func cookingLightIngredients(ctx *Context) []string {
	if ctx == nil || ctx.DOM == nil {
		return nil
	}
	container := ctx.DOM.Selection("div.ingredients")
	if container == nil {
		return nil
	}
	list := container.Find("ul").First()
	if list.Length() == 0 {
		return nil
	}
	items := list.Find("li")
	parts := make([]string, 0, items.Length())
	items.Each(func(_ int, item *goquery.Selection) {
		if text := normalize.String(item.Text()); text != "" {
			parts = append(parts, text)
		}
	})
	return parts
}

func cookingLightInstructions(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	container := ctx.DOM.Selection("div.recipe-instructions")
	if container == nil {
		return ""
	}
	steps := container.Find("div.step")
	parts := make([]string, 0, steps.Length())
	steps.Each(func(_ int, step *goquery.Selection) {
		parts = append(parts, normalize.String(step.Text()))
	})
	return strings.Join(parts, "\n")
}
