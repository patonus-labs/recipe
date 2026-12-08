package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/normalize"
)

// JustBento ports recipe_scrapers.JustBento for justbento.com.
var justBentoScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"image": justBentoImage,
		"ingredients": func(ctx *Context) (any, bool, error) {
			return justBentoIngredients(ctx), true, nil
		},
		"instructions": justBentoInstructions,
		"site_name": func(*Context) (any, bool, error) {
			return "Just Bento", true, nil
		},
		"title": func(ctx *Context) (any, bool, error) {
			return justBentoTitle(ctx), true, nil
		},
		"total_time": justBentoTotalTime,
		"yields": func(*Context) (any, bool, error) {
			return "1", true, nil
		},
	},
}

func justBentoBody(ctx *Context) *goquery.Selection {
	if ctx == nil || ctx.DOM == nil {
		return nil
	}
	return ctx.DOM.Selection("div.field-name-body")
}

func justBentoImage(ctx *Context) (any, bool, error) {
	body := justBentoBody(ctx)
	if body == nil {
		return nil, false, nil
	}
	image := body.Find("img.centerimg[src]").First()
	if image.Length() == 0 {
		return nil, false, nil
	}
	src, ok := image.Attr("src")
	if !ok {
		return nil, false, nil
	}
	return src, true, nil
}

func justBentoIngredients(ctx *Context) []string {
	out := []string{}
	body := justBentoBody(ctx)
	if body == nil {
		return out
	}
	list := body.Find("ul").First()
	if list.Length() == 0 {
		return out
	}
	list.Find("li").Each(func(_ int, item *goquery.Selection) {
		out = append(out, normalize.String(item.Text()))
	})
	return out
}

func justBentoInstructions(ctx *Context) (any, bool, error) {
	body := justBentoBody(ctx)
	if body == nil {
		return nil, false, nil
	}
	heading := body.Find("h3").First()
	if heading.Length() == 0 {
		return nil, false, nil
	}
	ingredientList := heading.NextAllFiltered("ul").First()
	if ingredientList.Length() == 0 {
		return nil, false, nil
	}
	parts := []string{}
	ingredientList.NextAll().EachWithBreak(func(_ int, sibling *goquery.Selection) bool {
		if len(parts) > 0 && goquery.NodeName(sibling) != "p" {
			return false
		}
		if goquery.NodeName(sibling) == "p" {
			parts = append(parts, normalize.String(sibling.Text()))
		}
		return true
	})
	if len(parts) == 0 {
		return nil, true, nil
	}
	return strings.Join(parts, "\n"), true, nil
}

func justBentoTitle(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	content := Attr(ctx, "meta[property='og:title'][content]", "content")
	return strings.ReplaceAll(content, "Recipe: ", "")
}

func justBentoTotalTime(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	container := ctx.DOM.Selection("div.field-name-taxonomy-vocabulary-2")
	if container == nil {
		return nil, false, nil
	}
	link := container.Find("a[typeof='skos:Concept']").First()
	if link.Length() == 0 {
		return nil, false, nil
	}
	return normalize.Minutes(normalize.String(link.Text()))
}
