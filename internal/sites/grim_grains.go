package sites

import (
	"net/url"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/grouping"
	"github.com/patonus-labs/recipe/internal/normalize"
)

// GrimGrains ports recipe_scrapers.GrimGrains for grimgrains.com.
var grimGrainsScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"author": func(ctx *Context) (any, bool, error) {
			return "Hundred Rabbits", true, nil
		},
		"image": func(ctx *Context) (any, bool, error) {
			return grimGrainsImage(ctx), true, nil
		},
		"ingredient_groups": grimGrainsIngredientGroups,
		"ingredients": func(ctx *Context) (any, bool, error) {
			return grimGrainsIngredients(ctx), true, nil
		},
		"instructions": func(ctx *Context) (any, bool, error) {
			return grimGrainsInstructions(ctx), true, nil
		},
		"title": func(ctx *Context) (any, bool, error) {
			return grimGrainsText(ctx, "main h1"), true, nil
		},
		"total_time": grimGrainsTotalTime,
		"yields":     grimGrainsYields,
	},
}

func grimGrainsText(ctx *Context, selector string) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	return ctx.DOM.Text(selector)
}

func grimGrainsImage(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	main := ctx.DOM.Selection("main")
	if main == nil {
		return ""
	}
	image := main.Find("img").First()
	if image.Length() == 0 {
		return ""
	}
	source, _ := image.Attr("src")
	return grimGrainsJoinURL(ctx.URL, source)
}

// grimGrainsJoinURL mirrors urljoin for the relative image sources used by
// the site. The scraper URL is often a bare hostname, so it gains an http
// scheme like the upstream best-image plugin does before resolving.
func grimGrainsJoinURL(base, reference string) string {
	base = strings.TrimSpace(base)
	if base == "" {
		return reference
	}
	if !strings.HasPrefix(base, "http://") && !strings.HasPrefix(base, "https://") {
		base = "http://" + strings.TrimLeft(base, "/")
	}
	baseURL, err := url.Parse(base)
	if err != nil {
		return reference
	}
	referenceURL, err := url.Parse(reference)
	if err != nil {
		return reference
	}
	if referenceURL.IsAbs() {
		return reference
	}
	return baseURL.ResolveReference(referenceURL).String()
}

func grimGrainsH2Part(ctx *Context, index int) (string, bool) {
	parts := strings.Split(grimGrainsText(ctx, "main h2"), "—")
	if index < 0 || index >= len(parts) {
		return "", false
	}
	return parts[index], true
}

func grimGrainsTotalTime(ctx *Context) (any, bool, error) {
	value, ok := grimGrainsH2Part(ctx, 1)
	if !ok {
		return nil, true, nil
	}
	minutes, ok, err := normalize.Minutes(value)
	if err != nil {
		return nil, true, err
	}
	if !ok {
		return nil, true, nil
	}
	return minutes, true, nil
}

func grimGrainsYields(ctx *Context) (any, bool, error) {
	value, ok := grimGrainsH2Part(ctx, 0)
	if !ok {
		return nil, true, nil
	}
	yields, err := normalize.Yields(value)
	if err != nil {
		return nil, true, err
	}
	return yields, true, nil
}

func grimGrainsIngredients(ctx *Context) []string {
	out := []string{}
	if ctx == nil || ctx.DOM == nil {
		return out
	}
	lists := ctx.DOM.Selections("main dl.ingredients")
	if lists == nil {
		return out
	}
	lists.Each(func(_ int, list *goquery.Selection) {
		list.Children().Each(func(_ int, item *goquery.Selection) {
			name := item.Find("b").First()
			if name.Length() == 0 {
				return
			}
			amount := item.Find("u").First()
			out = append(out, name.Text()+": "+amount.Text())
		})
	})
	return out
}

func grimGrainsIngredientGroups(ctx *Context) (any, bool, error) {
	headings := 0
	if ctx != nil && ctx.DOM != nil {
		if selections := ctx.DOM.Selections("dl.ingredients h3"); selections != nil {
			headings = selections.Length()
		}
	}
	if headings <= 1 {
		return []grouping.Group{{Ingredients: grimGrainsIngredients(ctx)}}, true, nil
	}
	return Grouped(ctx, "dl.ingredients h3", "dl.ingredients dt")
}

func grimGrainsInstructions(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	lines := []string{}
	ctx.DOM.Selections("main ul.instructions li").Each(func(_ int, item *goquery.Selection) {
		lines = append(lines, item.Text())
	})
	return strings.Join(lines, "\n")
}
