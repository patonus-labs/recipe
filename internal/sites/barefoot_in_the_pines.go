package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
)

// BarefootInThePines ports recipe_scrapers.BarefootInThePines for
// barefootinthepines.com.
var barefootInThePinesScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return Grouped(ctx, ".mv-create-ingredients h4", ".mv-create-ingredients ul li")
		},
		"nutrients": barefootInThePinesNutrients,
	},
}

// barefootInThePinesNutrients ports the site's MV Create nutrition box parser:
// read each labelled item, remove the label text, and keep known nutrients.
func barefootInThePinesNutrients(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	section := ctx.DOM.Selection(".mv-create-nutrition-box")
	if section == nil {
		return nil, true, nil
	}
	labels := map[string]string{
		"calories":        "calories",
		"carbohydrates":   "carbohydrateContent",
		"cholesterol":     "cholesterolContent",
		"total fat":       "fatContent",
		"fiber":           "fiberContent",
		"protein":         "proteinContent",
		"saturated fat":   "saturatedFatContent",
		"serving size":    "servingSize",
		"sodium":          "sodiumContent",
		"sugar":           "sugarContent",
		"trans fat":       "transFatContent",
		"unsaturated fat": "unsaturatedFatContent",
	}
	out := map[string]string{}
	items := section.Find(".mv-create-nutrition-item")
	if items == nil {
		return out, true, nil
	}
	items.Each(func(_ int, item *goquery.Selection) {
		labelElement := item.Find(".mv-create-nutrition-label").First()
		if labelElement.Length() == 0 {
			return
		}
		labelText := barefootInThePinesStrippedText(ctx, labelElement)
		label := strings.TrimRight(strings.ToLower(labelText), ":")
		value := strings.TrimSpace(strings.ReplaceAll(barefootInThePinesStrippedText(ctx, item), labelText, ""))
		if key, ok := labels[label]; ok {
			out[key] = value
		}
	})
	return out, true, nil
}

// barefootInThePinesStrippedText mirrors BeautifulSoup's get_text(strip=True):
// every descendant text node is trimmed and concatenated without a separator.
func barefootInThePinesStrippedText(ctx *Context, selection *goquery.Selection) string {
	var b strings.Builder
	for _, value := range ctx.DOM.TextNodes(selection) {
		b.WriteString(strings.TrimSpace(value))
	}
	return b.String()
}
