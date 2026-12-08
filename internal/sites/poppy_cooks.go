package sites

import (
	"strconv"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/normalize"
)

// PoppyCooks ports recipe_scrapers.PoppyCooks for poppycooks.com.
var poppyCooksScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"author": poppyCooksAuthor,
		"image":  poppyCooksImage,
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return Grouped(ctx, ".ingredients-groups h4", ".ingredients-list li.metric")
		},
		"ingredients": func(ctx *Context) (any, bool, error) {
			return poppyCooksIngredients(ctx), true, nil
		},
		"instructions": func(ctx *Context) (any, bool, error) {
			return poppyCooksInstructions(ctx), true, nil
		},
		"title": func(ctx *Context) (any, bool, error) {
			return Text(ctx, "h1.fl-post-title"), true, nil
		},
		"yields": func(ctx *Context) (any, bool, error) {
			return Yields(ctx, "div.kw-recipe-servings")
		},
	},
}

func poppyCooksAuthor(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	author := ctx.DOM.Selection("div[itemprop='author']")
	if author == nil {
		return nil, false, nil
	}
	name := author.Find("meta[itemprop='name']").First()
	if name.Length() == 0 {
		return nil, false, nil
	}
	content, ok := name.Attr("content")
	if !ok {
		return nil, false, nil
	}
	return normalize.String(content), true, nil
}

func poppyCooksIngredients(ctx *Context) []string {
	out := []string{}
	if ctx == nil || ctx.DOM == nil {
		return out
	}
	items := ctx.DOM.Selections("ul.ingredients-list li.metric")
	if items == nil {
		return out
	}
	items.Each(func(_ int, item *goquery.Selection) {
		out = append(out, normalize.String(item.Text()))
	})
	return out
}

func poppyCooksInstructions(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	method := ctx.DOM.Selection("ol.method")
	if method == nil {
		return ""
	}
	parts := []string{}
	method.Find("li").Each(func(_ int, item *goquery.Selection) {
		if text := normalize.String(item.Text()); text != "" {
			parts = append(parts, text)
		}
	})
	return strings.Join(parts, "\n")
}

func poppyCooksImage(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return "", true, nil
	}
	thumb := ctx.DOM.Selection("div.fl-post-thumb")
	if thumb == nil {
		return "", true, nil
	}
	image := thumb.Find("img").First()
	if image.Length() == 0 {
		return "", true, nil
	}
	srcset, _ := image.Attr("data-srcset")
	if srcset == "" {
		src, _ := image.Attr("src")
		return src, true, nil
	}
	bestURL := ""
	bestWidth := -1
	for _, item := range strings.Split(srcset, ",") {
		parts := strings.Split(strings.TrimSpace(item), " ")
		if len(parts) != 2 {
			continue
		}
		widthText := strings.TrimRight(parts[1], "w")
		if !poppyCooksDigits(widthText) {
			continue
		}
		width, err := strconv.Atoi(widthText)
		if err != nil {
			continue
		}
		if width > bestWidth {
			bestWidth = width
			bestURL = parts[0]
		}
	}
	return bestURL, true, nil
}

func poppyCooksDigits(value string) bool {
	if value == "" {
		return false
	}
	for _, r := range value {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}
