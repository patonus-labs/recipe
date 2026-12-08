package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
)

// itsNotAboutNutritionStrippedText mirrors BeautifulSoup.get_text(strip=True).
func itsNotAboutNutritionStrippedText(selection *goquery.Selection) string {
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

var itsNotAboutNutritionScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"instructions": func(ctx *Context) (any, bool, error) {
			if ctx == nil || ctx.DOM == nil {
				return nil, false, nil
			}
			items := ctx.DOM.Selections(".wprm-recipe-instruction")
			instructions := make([]string, 0, items.Length())
			items.Each(func(_ int, item *goquery.Selection) {
				textElement := item.Find(".wprm-recipe-instruction-text").First()
				if textElement.Length() == 0 {
					return
				}
				if text := itsNotAboutNutritionStrippedText(textElement); text != "" {
					instructions = append(instructions, text)
				}
			})
			return strings.Join(instructions, "\n"), true, nil
		},
	},
}
