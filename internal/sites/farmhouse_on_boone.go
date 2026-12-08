package sites

import "github.com/PuerkitoBio/goquery"

// FarmhouseOnBoone ports recipe_scrapers.FarmhouseOnBoone for
// farmhouseonboone.com.
var farmhouseOnBooneScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": func(ctx *Context) (any, bool, error) {
			return farmhouseOnBooneEquipment(ctx), true, nil
		},
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return Grouped(ctx, ".wprm-recipe-ingredient-group .wprm-recipe-group-name", ".wprm-recipe-ingredient")
		},
	},
}

// farmhouseOnBooneEquipment keeps the first anchor text of each equipment
// entry, dropping empty labels and duplicates in document order.
func farmhouseOnBooneEquipment(ctx *Context) []string {
	out := []string{}
	if ctx == nil || ctx.DOM == nil {
		return out
	}
	seen := map[string]bool{}
	ctx.DOM.Selections("div.wprm-recipe-equipment-name").Each(func(_ int, item *goquery.Selection) {
		link := item.Find("a").First()
		if link.Length() == 0 {
			return
		}
		text := link.Text()
		if text == "" || seen[text] {
			return
		}
		seen[text] = true
		out = append(out, text)
	})
	return out
}
