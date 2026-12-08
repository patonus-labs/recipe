package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
)

// AdrianasBestRecipes ports recipe_scrapers.AdrianasBestRecipes.
var adrianasBestRecipesScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": Equipment,
		"instructions": func(ctx *Context) (any, bool, error) {
			return adrianasBestRecipesInstructions(ctx), true, nil
		},
	},
}

func adrianasBestRecipesInstructions(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	steps := []string{}
	groups := ctx.DOM.Selections("div.wprm-recipe-instruction-group")
	if groups != nil {
		groups.Each(func(_ int, group *goquery.Selection) {
			group.Find("li.wprm-recipe-instruction").Each(func(_ int, step *goquery.Selection) {
				if text := adrianasBestRecipesStrippedText(ctx, step); text != "" {
					steps = append(steps, text)
				}
			})
		})
	}
	return strings.Join(steps, "\n")
}

// adrianasBestRecipesStrippedText mirrors BeautifulSoup's get_text(strip=True):
// every text node is stripped and concatenated without a separator.
func adrianasBestRecipesStrippedText(ctx *Context, selection *goquery.Selection) string {
	var b strings.Builder
	for _, value := range ctx.DOM.TextNodes(selection) {
		b.WriteString(strings.TrimSpace(value))
	}
	return b.String()
}
