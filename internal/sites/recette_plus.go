package sites

import "strings"

// RecettePlus ports recipe_scrapers.recetteplus.
// Hosts: recette.plus
// Implemented fields: equipment, host
var recettePlusScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": recettePlusEquipment,
	},
}

// recettePlusEquipment ports RecettePlus.equipment: it reads utensil names from
// the ustensiles list, collapses doubled spaces, and removes duplicates while
// preserving document order.
func recettePlusEquipment(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	container := ctx.DOM.Selection("ul.ustensiles-list")
	if container == nil {
		return nil, true, nil
	}
	items := ctx.DOM.Find(container, "li.ustensiles-item")
	out := make([]string, 0, items.Length())
	seen := make(map[string]bool, items.Length())
	for i := 0; i < items.Length(); i++ {
		info := items.Eq(i).Find("span.ustensiles-info").First()
		if info.Length() == 0 {
			continue
		}
		text := strings.ReplaceAll(info.Text(), "  ", " ")
		if seen[text] {
			continue
		}
		seen[text] = true
		out = append(out, text)
	}
	return out, true, nil
}
