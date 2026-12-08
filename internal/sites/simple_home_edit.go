package sites

import (
	"errors"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

// simpleHomeEditSpacedText mirrors BeautifulSoup.get_text(" ", strip=True).
func simpleHomeEditSpacedText(selection *goquery.Selection) string {
	if selection == nil {
		return ""
	}
	var parts []string
	var walk func(*goquery.Selection)
	walk = func(node *goquery.Selection) {
		node.Contents().Each(func(_ int, child *goquery.Selection) {
			if goquery.NodeName(child) == "#text" {
				text := strings.TrimSpace(child.Text())
				if text != "" {
					parts = append(parts, text)
				}
				return
			}
			walk(child)
		})
	}
	walk(selection)
	return strings.Join(parts, " ")
}

var simpleHomeEditScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"instructions": func(ctx *Context) (any, bool, error) {
			if ctx == nil || ctx.DOM == nil {
				return nil, false, nil
			}
			items := ctx.DOM.Selections("div.wprm-recipe-instructions-container li.wprm-recipe-instruction")
			instructions := make([]string, 0, items.Length())
			items.Each(func(_ int, item *goquery.Selection) {
				if text := simpleHomeEditSpacedText(item); text != "" {
					instructions = append(instructions, text)
				}
			})
			if len(instructions) == 0 {
				return nil, true, errors.New("simplehomeedit: could not find instructions")
			}
			return strings.Join(instructions, "\n"), true, nil
		},
	},
}
