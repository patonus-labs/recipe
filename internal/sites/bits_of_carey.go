package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
)

// bitsOfCareyScraper ports recipe_scrapers.BitsOfCarey.
var bitsOfCareyScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": func(ctx *Context) (any, bool, error) {
			return bitsOfCareyEquipment(ctx), true, nil
		},
	},
}

// bitsOfCareyEquipment ports BitsOfCarey.equipment, which folds equipment
// notes into the name and deduplicates without further normalization.
func bitsOfCareyEquipment(ctx *Context) []string {
	out := []string{}
	if ctx == nil || ctx.DOM == nil {
		return out
	}
	items := ctx.DOM.Selections(".wprm-recipe-equipment-container .wprm-recipe-equipment-item")
	if items == nil {
		return out
	}
	seen := map[string]bool{}
	items.Each(func(_ int, item *goquery.Selection) {
		nameElement := ctx.DOM.Find(item, ".wprm-recipe-equipment-name").First()
		if nameElement.Length() == 0 {
			return
		}
		name := bitsOfCareyStrippedText(ctx, nameElement)

		note := ctx.DOM.Find(item, ".wprm-recipe-equipment-notes").First()
		if note.Length() > 0 {
			noteText := bitsOfCareyStrippedText(ctx, note)
			name = strings.TrimSpace(strings.ReplaceAll(name, noteText, ""))
			name += " (note: " + noteText + ")"
		}

		if seen[name] {
			return
		}
		seen[name] = true
		out = append(out, name)
	})
	return out
}

// bitsOfCareyStrippedText mirrors BeautifulSoup's get_text(strip=True): every
// descendant text node is trimmed and then concatenated without a separator.
func bitsOfCareyStrippedText(ctx *Context, selection *goquery.Selection) string {
	var b strings.Builder
	for _, value := range ctx.DOM.TextNodes(selection) {
		b.WriteString(strings.TrimSpace(value))
	}
	return b.String()
}
