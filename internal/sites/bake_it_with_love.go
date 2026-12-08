package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
)

// bakeItWithLoveSpacedText mirrors BeautifulSoup.get_text(" ", strip=True).
func bakeItWithLoveSpacedText(selection *goquery.Selection) string {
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

var bakeItWithLoveScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"instructions": func(ctx *Context) (any, bool, error) {
			if ctx == nil || ctx.DOM == nil {
				return nil, false, nil
			}
			elements := ctx.DOM.Selections(".wprm-recipe-instruction-text")
			if elements == nil {
				return "", true, nil
			}
			instructions := make([]string, 0, elements.Length())
			elements.Each(func(_ int, element *goquery.Selection) {
				instructions = append(instructions, bakeItWithLoveSpacedText(element))
			})
			return strings.Join(instructions, "\n"), true, nil
		},
	},
}
