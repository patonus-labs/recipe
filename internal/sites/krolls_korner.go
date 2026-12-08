package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
)

// KrollsKorner ports recipe_scrapers.KrollsKorner.
var krollsKornerScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"author": func(ctx *Context) (any, bool, error) {
			if ctx == nil || ctx.DOM == nil {
				return "", true, nil
			}
			author := ctx.DOM.Selection(".wprm-recipe-details.wprm-recipe-author.wprm-block-text-normal a")
			return krollsKornerStrippedText(ctx, author), true, nil
		},
		"equipment": Equipment,
	},
}

// krollsKornerStrippedText mirrors BeautifulSoup's get_text(strip=True):
// every text node is stripped and concatenated without a separator.
func krollsKornerStrippedText(ctx *Context, selection *goquery.Selection) string {
	var b strings.Builder
	for _, value := range ctx.DOM.TextNodes(selection) {
		b.WriteString(strings.TrimSpace(value))
	}
	return b.String()
}
