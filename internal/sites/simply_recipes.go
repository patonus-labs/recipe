package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/normalize"
)

var simplyRecipesScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"instructions": func(ctx *Context) (any, bool, error) {
			return simplyRecipesInstructions(ctx), true, nil
		},
	},
}

func simplyRecipesInstructions(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	container := ctx.DOM.Selection("div.structured-project__steps")
	if container == nil {
		return ""
	}
	list := container.Find("ol").First()
	if list.Length() == 0 {
		return ""
	}
	steps := list.Find("li")
	out := make([]string, 0, steps.Length())
	steps.Each(func(_ int, step *goquery.Selection) {
		var b strings.Builder
		if div := step.Find("div").First(); div.Length() > 0 {
			b.WriteString(div.Text())
		}
		step.Find("p").Each(func(_ int, paragraph *goquery.Selection) {
			b.WriteString(paragraph.Text())
		})
		out = append(out, normalize.String(b.String()))
	})
	return strings.Join(out, "\n")
}
