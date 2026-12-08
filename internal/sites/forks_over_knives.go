package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/normalize"
)

// ForksOverKnives ports recipe_scrapers.ForksOverKnives for
// forksoverknives.com.
var forksOverKnivesScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"author": func(ctx *Context) (any, bool, error) {
			if ctx == nil || ctx.DOM == nil {
				return "", true, nil
			}
			link := ctx.DOM.Selection(`a[href*="/contributors/"]`)
			if link == nil {
				return "", true, nil
			}
			return forksOverKnivesStrippedText(link), true, nil
		},
		"yields": func(ctx *Context) (any, bool, error) {
			if ctx == nil || ctx.DOM == nil {
				return "", true, nil
			}
			value := ctx.DOM.Selection(".add-info li:nth-of-type(2) span")
			if value == nil {
				return "", true, nil
			}
			text := forksOverKnivesStrippedText(value)
			if text == "" {
				return "", true, nil
			}
			yield, err := normalize.Yields(text)
			if err != nil {
				return nil, true, err
			}
			return yield, true, nil
		},
	},
}

// forksOverKnivesStrippedText mirrors BeautifulSoup.get_text(strip=True).
func forksOverKnivesStrippedText(selection *goquery.Selection) string {
	if selection == nil {
		return ""
	}
	var parts []string
	var walk func(*goquery.Selection)
	walk = func(node *goquery.Selection) {
		node.Contents().Each(func(_ int, child *goquery.Selection) {
			if goquery.NodeName(child) == "#text" {
				if text := strings.TrimSpace(child.Text()); text != "" {
					parts = append(parts, text)
				}
				return
			}
			walk(child)
		})
	}
	walk(selection)
	return strings.Join(parts, "")
}
