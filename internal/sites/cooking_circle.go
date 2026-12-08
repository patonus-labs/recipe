package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
)

var cookingCircleScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"author": func(ctx *Context) (any, bool, error) {
			return cookingCircleAuthor(ctx), true, nil
		},
		"ingredients": cookingCircleIngredients,
		"instructions": func(ctx *Context) (any, bool, error) {
			return cookingCircleInstructions(ctx), true, nil
		},
	},
}

func cookingCircleAuthor(ctx *Context) string {
	return Text(ctx, "div.recipe-author span.text-uppercase")
}

func cookingCircleIngredients(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return []string{}, true, nil
	}
	group := ctx.DOM.Selection("div.single-ingredients__group[data-unit='metric']")
	if group == nil {
		return []string{}, true, nil
	}
	list := group.Find("ul.single-ingredients__list").First()
	if list.Length() == 0 {
		return []string{}, true, nil
	}
	values := []string{}
	list.Find("li").Each(func(_ int, item *goquery.Selection) {
		values = append(values, item.Text())
	})
	for i, value := range values {
		value = strings.ReplaceAll(value, "\t", "")
		value = strings.ReplaceAll(value, "\n\n", " ")
		value = strings.ReplaceAll(value, "\n", "")
		values[i] = strings.TrimSpace(value)
	}
	return values, true, nil
}

func cookingCircleInstructions(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	values := ctx.DOM.Texts("ul.single-method__method li")
	lines := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		value = strings.ReplaceAll(value, "\n", " ")
		value = strings.Join(strings.Fields(value), " ")
		lines = append(lines, value)
	}
	return strings.Join(lines, "\n")
}
