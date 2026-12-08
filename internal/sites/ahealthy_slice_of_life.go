package sites

import (
	"errors"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/normalize"
)

var aHealthySliceOfLifeScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredients": func(ctx *Context) (any, bool, error) {
			if ctx == nil || ctx.DOM == nil {
				return nil, false, nil
			}
			container := ctx.DOM.Selection("div.tasty-recipes-ingredients-body")
			if container == nil {
				return nil, true, errors.New("ahealthysliceoflife: ingredients container not found")
			}
			paragraphs := container.Find("p")
			ingredients := make([]string, 0, paragraphs.Length())
			paragraphs.Each(func(_ int, item *goquery.Selection) {
				ingredients = append(ingredients, normalize.String(strings.TrimSpace(item.Text())))
			})
			if len(ingredients) > 0 {
				return ingredients, true, nil
			}
			if ctx.Schema == nil {
				return []string{}, true, nil
			}
			return ctx.Schema.Ingredients(), true, nil
		},
	},
}
