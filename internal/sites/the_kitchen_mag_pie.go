package sites

import (
	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/normalize"
)

// TheKitchenMagPie ports recipe_scrapers.TheKitchenMagPie for
// thekitchenmagpie.com.
var theKitchenMagPieScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": func(ctx *Context) (any, bool, error) {
			return theKitchenMagPieEquipment(ctx), true, nil
		},
	},
}

// theKitchenMagPieEquipment ports the site's custom equipment method: read the
// dd following an exact "Equipment" dt inside the details container, then split
// its comma-separated text and deduplicate case-insensitively.
func theKitchenMagPieEquipment(ctx *Context) []string {
	if ctx == nil || ctx.DOM == nil {
		return []string{}
	}
	container := ctx.DOM.Selection(".wprm-recipe-details-container")
	if container == nil {
		return []string{}
	}
	equipmentLabel := theKitchenMagPieExactText(container.Find("dt"), "Equipment")
	if equipmentLabel == nil {
		return []string{}
	}
	var equipmentList *goquery.Selection
	equipmentLabel.NextAll().EachWithBreak(func(_ int, sibling *goquery.Selection) bool {
		if goquery.NodeName(sibling) == "dd" {
			equipmentList = sibling
			return false
		}
		return true
	})
	if equipmentList == nil {
		return []string{}
	}
	return normalize.CSVTags(equipmentList.Text(), false)
}

// theKitchenMagPieExactText mirrors BeautifulSoup's find(string=...): the tag
// must contain exactly one text node whose contents equal value.
func theKitchenMagPieExactText(nodes *goquery.Selection, value string) *goquery.Selection {
	if nodes == nil {
		return nil
	}
	var found *goquery.Selection
	nodes.EachWithBreak(func(_ int, node *goquery.Selection) bool {
		contents := node.Contents()
		if contents.Length() != 1 {
			return true
		}
		child := contents.First()
		if goquery.NodeName(child) != "#text" || child.Text() != value {
			return true
		}
		found = node
		return false
	})
	return found
}
