package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
)

// HersheyLand ports recipe_scrapers.HersheyLand for hersheyland.com.
// Implemented fields: author, equipment, host, instructions, site_name
var hersheyLandScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"author": func(ctx *Context) (any, bool, error) {
			return "Hersheyland", true, nil
		},
		"equipment": func(ctx *Context) (any, bool, error) {
			return hersheyLandEquipment(ctx), true, nil
		},
		"instructions": func(ctx *Context) (any, bool, error) {
			return hersheyLandInstructions(ctx), true, nil
		},
		"site_name": func(ctx *Context) (any, bool, error) {
			return "Hersheyland", true, nil
		},
	},
}

func hersheyLandEquipment(ctx *Context) []string {
	out := []string{}
	if ctx == nil || ctx.DOM == nil {
		return out
	}
	seen := map[string]bool{}
	ctx.DOM.Selections("div.equipment-item").Each(func(_ int, item *goquery.Selection) {
		name := item.Find("span.h6").First()
		if name.Length() == 0 {
			return
		}
		value := hersheyLandRawText(name)
		if seen[value] {
			return
		}
		seen[value] = true
		out = append(out, value)
	})
	return out
}

func hersheyLandInstructions(ctx *Context) string {
	if ctx == nil || ctx.Schema == nil {
		return ""
	}
	lines := strings.Split(ctx.Schema.Instructions(), "\n")
	filtered := make([]string, 0, len(lines))
	for _, line := range lines {
		if strings.HasPrefix(line, "Step") {
			continue
		}
		filtered = append(filtered, line)
	}
	return strings.Join(filtered, "\n")
}

// hersheyLandRawText mirrors BeautifulSoup's get_text() without stripping,
// which skips style and script contents.
func hersheyLandRawText(selection *goquery.Selection) string {
	var b strings.Builder
	hersheyLandWalkText(selection, func(text string) {
		b.WriteString(text)
	})
	return b.String()
}

func hersheyLandWalkText(selection *goquery.Selection, visit func(string)) {
	if selection == nil {
		return
	}
	selection.Contents().Each(func(_ int, child *goquery.Selection) {
		switch goquery.NodeName(child) {
		case "#text":
			visit(child.Text())
		case "#comment", "script", "style", "template":
			return
		default:
			hersheyLandWalkText(child, visit)
		}
	})
}
