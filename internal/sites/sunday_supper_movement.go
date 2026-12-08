package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
)

// sundaySupperMovementStrippedText mirrors BeautifulSoup.get_text(strip=True).
func sundaySupperMovementStrippedText(selection *goquery.Selection) string {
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

var sundaySupperMovementScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"instructions": func(ctx *Context) (any, bool, error) {
			if ctx == nil || ctx.DOM == nil {
				return nil, false, nil
			}
			container := ctx.DOM.Selection("div.wprm-recipe-instructions-container")
			if container == nil {
				return "", true, nil
			}
			steps := container.Find("li.wprm-recipe-instruction")
			instructions := make([]string, 0, steps.Length())
			steps.Each(func(_ int, step *goquery.Selection) {
				textDiv := step.Find("div.wprm-recipe-instruction-text").First()
				if textDiv.Length() == 0 {
					return
				}
				if text := sundaySupperMovementStrippedText(textDiv); text != "" {
					instructions = append(instructions, text)
				}
			})
			return strings.Join(instructions, "\n"), true, nil
		},
	},
}
