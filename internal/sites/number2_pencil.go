package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
)

// Number2Pencil ports recipe_scrapers.Number2Pencil for number-2-pencil.com.
// Implemented fields: author, category, description, host, ingredient_groups
var number2PencilScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"author": func(ctx *Context) (any, bool, error) {
			if ctx != nil && ctx.Schema != nil {
				if author, err := ctx.Schema.Author(); err == nil && author != "" {
					return author, true, nil
				}
			}
			if ctx != nil && ctx.DOM != nil {
				span := ctx.DOM.Selection("span.entry-author")
				if span != nil {
					name := span.Find("span.entry-author-name").First()
					if name.Length() > 0 {
						return name.Text(), true, nil
					}
				}
			}
			return "number-2-pencil", true, nil
		},
		"category": func(ctx *Context) (any, bool, error) {
			if ctx != nil && ctx.Schema != nil {
				if category, err := ctx.Schema.Category(); err == nil && category != "" {
					return category, true, nil
				}
			}
			if ctx == nil || ctx.DOM == nil {
				return "", true, nil
			}
			container := ctx.DOM.Selection("span.entry-categories")
			if container == nil {
				return "", true, nil
			}
			categories := []string{}
			container.Find("a[href]").Each(func(_ int, link *goquery.Selection) {
				categories = append(categories, link.Text())
			})
			return strings.Join(categories, ", "), true, nil
		},
		"description": func(ctx *Context) (any, bool, error) {
			if ctx != nil && ctx.Schema != nil {
				if description, err := ctx.Schema.Description(); err == nil && description != "" {
					return description, true, nil
				}
			}
			if ctx == nil || ctx.DOM == nil {
				return nil, true, nil
			}
			container := ctx.DOM.Selection("div.entry-content")
			if container == nil {
				return nil, true, nil
			}
			em := container.Find("em").First()
			if em.Length() == 0 {
				return nil, true, nil
			}
			return em.Text(), true, nil
		},
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return Grouped(
				ctx,
				"div.wprm-recipe-ingredient-group-name",
				"li.wprm-recipe-ingredient",
			)
		},
	},
}
