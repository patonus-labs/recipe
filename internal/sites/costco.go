package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/normalize"
)

// Costco ports recipe_scrapers.Costco for costco.com.
var costcoScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"author": func(*Context) (any, bool, error) {
			return "Costco Connection", true, nil
		},
		"site_name": func(*Context) (any, bool, error) {
			return "Costco", true, nil
		},
		"title": func(ctx *Context) (any, bool, error) {
			return normalize.String(Text(ctx, "h1[style='font-size: 2.5em;']")), true, nil
		},
		"ingredients":  costcoIngredients,
		"instructions": costcoInstructions,
		"image":        costcoImage,
	},
}

func costcoIngredients(ctx *Context) (any, bool, error) {
	parent := costcoDivByClass(ctx, "col-xs-12 col-md-5")
	if parent == nil {
		return nil, true, nil
	}
	list := parent.Find("ul").First()
	if list.Length() == 0 {
		return nil, true, nil
	}
	out := []string{}
	list.Find("li").Each(func(_ int, item *goquery.Selection) {
		out = append(out, normalize.String(item.Text()))
	})
	return out, true, nil
}

func costcoInstructions(ctx *Context) (any, bool, error) {
	parent := costcoDivByClass(ctx, "col-xs-12 col-md-5")
	if parent == nil {
		return nil, true, nil
	}
	lines := []string{}
	parent.Find("p").Each(func(_ int, item *goquery.Selection) {
		text := item.Text()
		if text == "" {
			return
		}
		lines = append(lines, normalize.String(text))
	})
	return strings.Join(lines, "\n"), true, nil
}

func costcoImage(ctx *Context) (any, bool, error) {
	parent := costcoDivByClass(ctx, "col-xs-12 col-md-6")
	if parent == nil {
		return nil, true, nil
	}
	image := parent.Find("img").First()
	if image.Length() == 0 {
		return nil, true, nil
	}
	src, ok := image.Attr("src")
	if !ok {
		return nil, true, nil
	}
	return src, true, nil
}

// costcoDivByClass finds the first div whose class tokens are exactly class,
// matching BeautifulSoup's order-sensitive class string comparison.
func costcoDivByClass(ctx *Context, class string) *goquery.Selection {
	if ctx == nil || ctx.DOM == nil {
		return nil
	}
	var found *goquery.Selection
	ctx.DOM.Selections("div").EachWithBreak(func(_ int, item *goquery.Selection) bool {
		value, ok := item.Attr("class")
		if ok && strings.Join(strings.Fields(value), " ") == class {
			found = item
			return false
		}
		return true
	})
	return found
}
