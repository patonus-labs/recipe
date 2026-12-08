package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
)

// ReceptiIndex ports recipe_scrapers.ReceptiIndex for recepti.index.hr.
var receptiIndexScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"instructions": func(ctx *Context) (any, bool, error) {
			return receptiIndexInstructions(ctx), true, nil
		},
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return Grouped(ctx, ".recipe-page__ingredients__name", ".recipe-page__ingredients__item")
		},
	},
}

func receptiIndexInstructions(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	container := ctx.DOM.Selection("div.preparation-step-new__text div.html-container")
	if container == nil {
		return ""
	}
	lines := make([]string, 0)
	container.Find("p").Each(func(_ int, tag *goquery.Selection) {
		text := receptiIndexSeparatedText(ctx, tag)
		if text != "" {
			lines = append(lines, text)
		}
	})
	return strings.Join(lines, "\n")
}

// receptiIndexSeparatedText mirrors BeautifulSoup's
// get_text(separator=" ", strip=True).
func receptiIndexSeparatedText(ctx *Context, selection *goquery.Selection) string {
	parts := make([]string, 0)
	for _, node := range ctx.DOM.TextNodes(selection) {
		node = strings.TrimSpace(node)
		if node != "" {
			parts = append(parts, node)
		}
	}
	return strings.Join(parts, " ")
}
