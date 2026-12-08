package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/normalize"
)

// BricelEtBaklava ports recipe_scrapers.BricelEtBaklava for briceletbaklava.ch.
var bricelEtBaklavaScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"author": func(*Context) (any, bool, error) {
			return "Michel/Bricelet & Baklava", true, nil
		},
		"category": func(ctx *Context) (any, bool, error) {
			return strings.Join(Texts(ctx, "a.Post-tag"), "\n"), true, nil
		},
		"description": func(ctx *Context) (any, bool, error) {
			return Text(ctx, "div.ob-section.ob-section-html"), true, nil
		},
		"image": func(ctx *Context) (any, bool, error) {
			return Attr(ctx, "a.ob-link-img", "href"), true, nil
		},
		"ingredients": bricelEtBaklavaIngredients,
		"instructions": func(ctx *Context) (any, bool, error) {
			return bricelEtBaklavaInstructions(ctx), true, nil
		},
		"site_name": func(ctx *Context) (any, bool, error) {
			if ctx == nil || ctx.OpenGraph == nil {
				return nil, false, nil
			}
			name, err := ctx.OpenGraph.SiteName()
			if err != nil {
				return nil, false, nil
			}
			return normalize.String(name), true, nil
		},
		"title": func(ctx *Context) (any, bool, error) {
			if ctx == nil || ctx.DOM == nil {
				return "", true, nil
			}
			title := ctx.DOM.Selection("h1.Post-title")
			if title == nil {
				return "", true, nil
			}
			return strings.TrimSpace(title.Text()), true, nil
		},
		"yields": bricelEtBaklavaYields,
	},
}

func bricelEtBaklavaSections(ctx *Context) *goquery.Selection {
	if ctx == nil || ctx.DOM == nil {
		return nil
	}
	return ctx.DOM.Selections("div.Post-body div.ob-section.ob-section-html")
}

func bricelEtBaklavaIngredients(ctx *Context) (any, bool, error) {
	out := []string{}
	sections := bricelEtBaklavaSections(ctx)
	if sections == nil || sections.Length() < 2 {
		return out, true, nil
	}
	sections.Eq(1).Find("b").Each(func(_ int, item *goquery.Selection) {
		out = append(out, normalize.String(item.Text()))
	})
	return out, true, nil
}

func bricelEtBaklavaYields(ctx *Context) (any, bool, error) {
	sections := bricelEtBaklavaSections(ctx)
	if sections == nil || sections.Length() < 2 {
		return "", true, nil
	}
	paragraph := sections.Eq(1).Find("p").First()
	if paragraph.Length() == 0 {
		return "", true, nil
	}
	return normalize.String(paragraph.Text()), true, nil
}

func bricelEtBaklavaInstructions(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	parts := []string{}
	ctx.DOM.Selections("div.Post-body ul").Each(func(_ int, item *goquery.Selection) {
		parts = append(parts, normalize.String(item.Text()))
	})
	return strings.Join(parts, "\n")
}
