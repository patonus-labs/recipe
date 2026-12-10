package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
)

// Rewe ports recipe_scrapers.Rewe for rewe.de.
var reweScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": func(ctx *Context) (any, bool, error) {
			return reweEquipment(ctx), true, nil
		},
		"instructions": func(ctx *Context) (any, bool, error) {
			return reweInstructions(ctx), true, nil
		},
	},
}

// reweEquipment parses the comma-separated kitchen tools paragraph under the
// "Utensilien" heading.
func reweEquipment(ctx *Context) []string {
	out := []string{}
	if ctx == nil || ctx.DOM == nil {
		return out
	}
	var header *goquery.Selection
	ctx.DOM.Selections("h2").EachWithBreak(func(_ int, item *goquery.Selection) bool {
		if item.Text() == "Utensilien" {
			header = item
			return false
		}
		return true
	})
	if header == nil {
		return out
	}
	section := header.Closest("div")
	if section.Length() == 0 {
		return out
	}
	tools := section.Find("p.kitchen-tools-entries").First()
	if tools.Length() == 0 {
		return out
	}
	for item := range strings.SplitSeq(reweJoinedText(ctx, tools, ","), ",") {
		if item = strings.TrimSpace(item); item != "" {
			out = append(out, item)
		}
	}
	return out
}

// reweInstructions drops the German schema step headings.
func reweInstructions(ctx *Context) string {
	if ctx == nil || ctx.Schema == nil {
		return ""
	}
	lines := strings.Split(ctx.Schema.Instructions(), "\n")
	filtered := make([]string, 0, len(lines))
	for _, line := range lines {
		if strings.HasPrefix(line, "Schritt") {
			continue
		}
		filtered = append(filtered, line)
	}
	return strings.Join(filtered, "\n")
}

// reweJoinedText mirrors BeautifulSoup's get_text(separator, strip=True).
func reweJoinedText(ctx *Context, selection *goquery.Selection, separator string) string {
	parts := []string{}
	for _, text := range ctx.DOM.TextNodes(selection) {
		if text = strings.TrimSpace(text); text != "" {
			parts = append(parts, text)
		}
	}
	return strings.Join(parts, separator)
}
