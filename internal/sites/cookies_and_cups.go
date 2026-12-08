package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
)

// CookiesAndCups ports recipe_scrapers.CookiesAndCups.
var cookiesAndCupsScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"author": func(ctx *Context) (any, bool, error) {
			if ctx == nil || ctx.DOM == nil {
				return "", true, nil
			}
			author := ctx.DOM.Selection(".post-author-detail.post-author-by .entry-author-name a")
			return cookiesAndCupsStrippedText(ctx, author), true, nil
		},
		"equipment": func(ctx *Context) (any, bool, error) {
			return cookiesAndCupsEquipment(ctx), true, nil
		},
	},
}

func cookiesAndCupsEquipment(ctx *Context) []string {
	out := []string{}
	if ctx == nil || ctx.DOM == nil {
		return out
	}
	items := ctx.DOM.Selections(".tasty-recipes-instructions-body ol li a.tasty-link")
	if items == nil {
		return out
	}
	seen := map[string]bool{}
	items.Each(func(_ int, item *goquery.Selection) {
		value := cookiesAndCupsStrippedText(ctx, item)
		if seen[value] {
			return
		}
		seen[value] = true
		out = append(out, value)
	})
	return out
}

// cookiesAndCupsStrippedText mirrors BeautifulSoup's get_text(strip=True):
// every text node is stripped and concatenated without a separator.
func cookiesAndCupsStrippedText(ctx *Context, selection *goquery.Selection) string {
	var b strings.Builder
	for _, value := range ctx.DOM.TextNodes(selection) {
		b.WriteString(strings.TrimSpace(value))
	}
	return b.String()
}
