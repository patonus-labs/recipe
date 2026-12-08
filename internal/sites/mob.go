package sites

import (
	"errors"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

// mobStrippedText mirrors BeautifulSoup.get_text(strip=True).
func mobStrippedText(selection *goquery.Selection) string {
	if selection == nil {
		return ""
	}
	var builder strings.Builder
	var walk func(*goquery.Selection)
	walk = func(node *goquery.Selection) {
		node.Contents().Each(func(_ int, child *goquery.Selection) {
			if goquery.NodeName(child) == "#text" {
				builder.WriteString(strings.TrimSpace(child.Text()))
				return
			}
			walk(child)
		})
	}
	walk(selection)
	return builder.String()
}

var mobScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"author": func(ctx *Context) (any, bool, error) {
			if ctx == nil || ctx.DOM == nil {
				return nil, false, nil
			}
			author := ctx.DOM.Selection("div.RecipeHero__detailsContainer h3")
			if author == nil {
				return nil, true, errors.New("mob: author heading not found")
			}
			return mobStrippedText(author), true, nil
		},
	},
}
