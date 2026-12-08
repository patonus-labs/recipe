package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
)

var chefJackOvensScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"instructions": func(ctx *Context) (any, bool, error) {
			return chefJackOvensInstructions(ctx), true, nil
		},
	},
}

func chefJackOvensInstructions(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	groups := ctx.DOM.Selections("div.wprm-recipe-instruction-group")
	hasHeading := false
	if groups != nil {
		groups.Each(func(_ int, group *goquery.Selection) {
			if group.Find("h4").Length() > 0 {
				hasHeading = true
			}
		})
	}
	if hasHeading {
		steps := []string{}
		groups.Each(func(_ int, group *goquery.Selection) {
			if group.Find("h4").Length() == 0 {
				return
			}
			group.Find("ul.wprm-recipe-instructions li.wprm-recipe-instruction").Each(func(_ int, li *goquery.Selection) {
				text := li.Find(".wprm-recipe-instruction-text").First()
				if text.Length() == 0 {
					return
				}
				steps = append(steps, chefJackOvensStrippedText(ctx, text))
			})
		})
		return strings.Join(steps, "\n")
	}
	if ctx.Schema != nil {
		return ctx.Schema.Instructions()
	}
	return ""
}

func chefJackOvensStrippedText(ctx *Context, selection *goquery.Selection) string {
	var b strings.Builder
	for _, node := range ctx.DOM.TextNodes(selection) {
		b.WriteString(strings.TrimSpace(node))
	}
	return b.String()
}
