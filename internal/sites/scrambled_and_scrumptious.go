package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
)

// ScrambledAndScrumptious ports recipe_scrapers.ScrambledAndScrumptious for
// scrambledandscrumptious.com.
// Implemented fields: host, ingredient_groups, ingredients, instructions
var scrambledAndScrumptiousScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredients": func(ctx *Context) (any, bool, error) {
			return scrambledAndScrumptiousTexts(ctx, `div._33 ul[role="list"] li`), true, nil
		},
		"instructions": func(ctx *Context) (any, bool, error) {
			return strings.Join(scrambledAndScrumptiousTexts(ctx, `div._66 ol[role="list"] li`), "\n"), true, nil
		},
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return Grouped(
				ctx,
				"div._33 p",
				`div._33 ul[role="list"] li`,
			)
		},
	},
}

func scrambledAndScrumptiousTexts(ctx *Context, selector string) []string {
	out := []string{}
	if ctx == nil || ctx.DOM == nil {
		return out
	}
	elements := ctx.DOM.Selections(selector)
	if elements == nil {
		return out
	}
	elements.Each(func(_ int, element *goquery.Selection) {
		out = append(out, scrambledAndScrumptiousStrippedText(ctx, element))
	})
	return out
}

// scrambledAndScrumptiousStrippedText mirrors BeautifulSoup's
// get_text(strip=True) without a separator.
func scrambledAndScrumptiousStrippedText(ctx *Context, element *goquery.Selection) string {
	var builder strings.Builder
	for _, node := range ctx.DOM.TextNodes(element) {
		builder.WriteString(strings.TrimSpace(node))
	}
	return builder.String()
}
