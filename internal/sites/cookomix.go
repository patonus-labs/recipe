package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
)

var cookomixScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"instructions": func(ctx *Context) (any, bool, error) {
			return cookomixInstructions(ctx), true, nil
		},
	},
}

func cookomixInstructions(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	container := ctx.DOM.Selection(".instructions.dsb-select")
	if container == nil {
		return ""
	}
	instructions := []string{}
	container.Children().Each(func(_ int, child *goquery.Selection) {
		switch goquery.NodeName(child) {
		case "h2":
			if text := child.Text(); text != "" {
				instructions = append(instructions, text)
			}
		case "ol":
			child.Find("li").Each(func(_ int, li *goquery.Selection) {
				if text := li.Text(); text != "" {
					instructions = append(instructions, text)
				}
			})
		}
	})
	return strings.Join(instructions, "\n")
}
