package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
)

// Magimix ports recipe_scrapers.Magimix.
var magimixScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": func(ctx *Context) (any, bool, error) {
			return magimixEquipment(ctx), true, nil
		},
		"instructions": func(ctx *Context) (any, bool, error) {
			return magimixInstructions(ctx), true, nil
		},
	},
}

func magimixInstructions(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	steps := []string{}
	ctx.DOM.Selections("div.recipe-steps-content div.recipe-step").Each(func(_ int, step *goquery.Selection) {
		title := step.Find("div.recipe-step-title").First()
		if title.Length() == 0 {
			return
		}
		// Upstream extracts the step number before reading the title text.
		clone := title.Clone()
		clone.Find("span.step-number").First().Remove()
		if text := magimixStrippedText(ctx, clone); text != "" {
			steps = append(steps, text)
		}
	})
	return strings.Join(steps, "\n")
}

func magimixEquipment(ctx *Context) []string {
	out := []string{}
	if ctx == nil || ctx.DOM == nil {
		return out
	}
	items := ctx.DOM.Selections("div.recipe-equipment-content p")
	if items == nil {
		return out
	}
	items.Each(func(_ int, item *goquery.Selection) {
		if text := magimixStrippedText(ctx, item); text != "" {
			out = append(out, text)
		}
	})
	return out
}

// magimixStrippedText mirrors BeautifulSoup's get_text(strip=True):
// every text node is stripped and concatenated without a separator.
func magimixStrippedText(ctx *Context, selection *goquery.Selection) string {
	var b strings.Builder
	for _, value := range ctx.DOM.TextNodes(selection) {
		b.WriteString(strings.TrimSpace(value))
	}
	return b.String()
}
