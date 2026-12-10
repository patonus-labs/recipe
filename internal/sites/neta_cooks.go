package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/grouping"
)

// NetaCooks ports recipe_scrapers.NetaCooks for netacooks.com.
var netaCooksScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredients": func(ctx *Context) (any, bool, error) {
			return netaCooksIngredients(ctx), true, nil
		},
		"ingredient_groups": netaCooksIngredientGroups,
	},
}

func netaCooksIngredients(ctx *Context) []string {
	out := []string{}
	if ctx == nil || ctx.DOM == nil {
		return out
	}
	elements := ctx.DOM.Selections(".wprm-recipe-ingredient")
	if elements == nil {
		return out
	}
	elements.Each(func(_ int, element *goquery.Selection) {
		nameElement := element.Find(".wprm-recipe-ingredient-name").First()
		if nameElement.Length() == 0 {
			return
		}
		boldElement := nameElement.Find("strong").First()
		if boldElement.Length() > 0 &&
			netaCooksStrippedText(ctx, nameElement) == netaCooksStrippedText(ctx, boldElement) {
			return
		}
		out = append(out, netaCooksSeparatedText(ctx, element))
	})
	return out
}

func netaCooksIngredientGroups(ctx *Context) (any, bool, error) {
	ingredients := netaCooksIngredients(ctx)
	if ctx == nil {
		return nil, false, nil
	}
	groups, err := grouping.WithSelectorsDocument(
		ingredients,
		ctx.DOM,
		".wprm-recipe-ingredient-group-name, .wprm-recipe-ingredient-name strong",
		".wprm-recipe-ingredient:not(:has(strong))",
	)
	if err != nil {
		return nil, true, err
	}
	return groups, true, nil
}

// netaCooksStrippedText mirrors BeautifulSoup's get_text(strip=True): every
// text node is stripped and concatenated without separators.
func netaCooksStrippedText(ctx *Context, selection *goquery.Selection) string {
	var b strings.Builder
	for _, node := range ctx.DOM.TextNodes(selection) {
		b.WriteString(strings.TrimSpace(node))
	}
	return b.String()
}

// netaCooksSeparatedText mirrors BeautifulSoup's
// get_text(separator=" ", strip=True).
func netaCooksSeparatedText(ctx *Context, selection *goquery.Selection) string {
	parts := make([]string, 0)
	for _, node := range ctx.DOM.TextNodes(selection) {
		node = strings.TrimSpace(node)
		if node != "" {
			parts = append(parts, node)
		}
	}
	return strings.Join(parts, " ")
}
