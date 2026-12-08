package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/normalize"
)

// TastyKitchen ports recipe_scrapers.TastyKitchen for tastykitchen.com.
// Implemented fields: host, ingredients, instructions, site_name, title
var tastyKitchenScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredients": func(ctx *Context) (any, bool, error) {
			out := []string{}
			if ctx == nil || ctx.DOM == nil {
				return out, true, nil
			}
			container := ctx.DOM.Selection("ul.ingredients")
			if container == nil {
				return out, true, nil
			}
			container.Find("li").Each(func(_ int, item *goquery.Selection) {
				out = append(out, normalize.String(item.Text()))
			})
			return out, true, nil
		},
		"instructions": func(ctx *Context) (any, bool, error) {
			if ctx == nil || ctx.DOM == nil {
				return "", true, nil
			}
			container := ctx.DOM.Selection(`span[itemprop="instructions"]`)
			if container == nil {
				return "", true, nil
			}
			paragraphs := container.Find("p")
			steps := make([]string, 0, paragraphs.Length())
			paragraphs.Each(func(_ int, paragraph *goquery.Selection) {
				steps = append(steps, normalize.String(paragraph.Text()))
			})
			return strings.Join(steps, "\n"), true, nil
		},
		"site_name": func(ctx *Context) (any, bool, error) {
			if ctx == nil || ctx.DOM == nil {
				return "Tasty Kitchen", true, nil
			}
			selected := ctx.DOM.Selection("div.tpw-network a.selected")
			if selected == nil {
				return "Tasty Kitchen", true, nil
			}
			return selected.Text(), true, nil
		},
		"title": func(ctx *Context) (any, bool, error) {
			if ctx == nil || ctx.DOM == nil {
				return "", true, nil
			}
			return ctx.DOM.Text(`h1[itemprop="name"]`), true, nil
		},
	},
}
