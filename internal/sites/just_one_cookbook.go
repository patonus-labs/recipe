package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/normalize"
)

var justOneCookbookScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredients": func(ctx *Context) (any, bool, error) {
			return justOneCookbookIngredients(ctx), true, nil
		},
	},
}

func justOneCookbookIngredients(ctx *Context) []string {
	out := []string{}
	if ctx == nil || ctx.DOM == nil {
		return out
	}
	items := ctx.DOM.Selections("li.wprm-recipe-ingredient")
	if items == nil {
		return out
	}
	items.Each(func(_ int, item *goquery.Selection) {
		spans := item.Find("span")
		filtered := make([]*goquery.Selection, 0, spans.Length())
		spans.Each(func(_ int, span *goquery.Selection) {
			// BeautifulSoup passes the class attribute as a string here, so
			// the lambda only excludes an element whose class is exactly
			// "wprm-checkbox-container".
			if class, _ := span.Attr("class"); class == "wprm-checkbox-container" {
				return
			}
			filtered = append(filtered, span)
		})
		parts := make([]string, 0, len(filtered))
		for index, span := range filtered {
			if index == 0 {
				continue
			}
			parts = append(parts, normalize.String(span.Text()))
		}
		out = append(out, strings.Join(parts, " "))
	})
	return out
}
