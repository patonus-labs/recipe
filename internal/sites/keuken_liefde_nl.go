package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/normalize"
)

// KeukenLiefdeNL ports recipe_scrapers.KeukenLiefdeNL for keukenliefde.nl.
var keukenLiefdeNLScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"author": func(ctx *Context) (any, bool, error) {
			return keukenLiefdeNLAttr(ctx, "meta[name=author]", "content"), true, nil
		},
		"category": func(ctx *Context) (any, bool, error) {
			return keukenLiefdeNLRawText(ctx, "div.article-meta-item.sp.gerecht"), true, nil
		},
		"description": func(ctx *Context) (any, bool, error) {
			return keukenLiefdeNLAttr(ctx, "meta[name=description]", "content"), true, nil
		},
		"ingredients": func(ctx *Context) (any, bool, error) {
			return keukenLiefdeNLIngredients(ctx), true, nil
		},
		"instructions": func(ctx *Context) (any, bool, error) {
			return keukenLiefdeNLInstructions(ctx), true, nil
		},
		"title": func(ctx *Context) (any, bool, error) {
			return keukenLiefdeNLAttr(ctx, `meta[property="og:title"]`, "content"), true, nil
		},
		"total_time": func(ctx *Context) (any, bool, error) {
			return Minutes(ctx, "div.article-meta-item.sp.tijd")
		},
		"yields": func(ctx *Context) (any, bool, error) {
			return Yields(ctx, "div.article-meta-item.sp.aantal")
		},
	},
}

func keukenLiefdeNLAttr(ctx *Context, selector, attribute string) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	return ctx.DOM.Attr(selector, attribute)
}

// keukenLiefdeNLRawText mirrors getText()/get_text() without normalization.
func keukenLiefdeNLRawText(ctx *Context, selector string) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	return ctx.DOM.Text(selector)
}

// keukenLiefdeNLIngredients prefers the clipboard container and falls back to
// the ingredients heading's next sibling list used by old recipes.
func keukenLiefdeNLIngredients(ctx *Context) []string {
	if ctx == nil || ctx.DOM == nil {
		return nil
	}
	if container := ctx.DOM.Selection("div#clipboard-ingredients"); container != nil {
		return keukenLiefdeNLListItems(container)
	}
	header := keukenLiefdeNLFindStrong(ctx, "Ingrediënten")
	if header == nil {
		return nil
	}
	parent := header.Parent()
	if parent.Length() == 0 {
		return nil
	}
	list := parent.NextAllFiltered("ul").First()
	if list.Length() == 0 {
		return nil
	}
	return keukenLiefdeNLListItems(list)
}

// keukenLiefdeNLListItems normalizes every li descendant of container.
func keukenLiefdeNLListItems(container *goquery.Selection) []string {
	out := []string{}
	items := container.Find("li")
	if items == nil {
		return out
	}
	items.Each(func(_ int, item *goquery.Selection) {
		out = append(out, normalize.String(item.Text()))
	})
	return out
}

// keukenLiefdeNLInstructions handles the two upstream layouts: a
// div.preparation with paragraphs and/or list items, and an old "Bereiding"
// heading followed by paragraph siblings.
func keukenLiefdeNLInstructions(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	if preparation := ctx.DOM.Selection("div.preparation"); preparation != nil {
		items := append(keukenLiefdeNLSelections(preparation, "p"), keukenLiefdeNLSelections(preparation, "li")...)
		return keukenLiefdeNLNormalizeInstructions(items)
	}
	heading := keukenLiefdeNLFindStrong(ctx, "Bereiding")
	if heading == nil {
		return ""
	}
	parent := heading.Parent()
	if parent.Length() == 0 {
		return ""
	}
	items := make([]*goquery.Selection, 0, 1+len(keukenLiefdeNLNextParagraphs(parent)))
	items = append(items, parent)
	items = append(items, keukenLiefdeNLNextParagraphs(parent)...)
	return keukenLiefdeNLNormalizeInstructions(items)
}

func keukenLiefdeNLSelections(parent *goquery.Selection, selector string) []*goquery.Selection {
	out := []*goquery.Selection{}
	parent.Find(selector).Each(func(_ int, item *goquery.Selection) {
		out = append(out, item)
	})
	return out
}

func keukenLiefdeNLNextParagraphs(parent *goquery.Selection) []*goquery.Selection {
	out := []*goquery.Selection{}
	parent.NextAllFiltered("p").Each(func(_ int, item *goquery.Selection) {
		out = append(out, item)
	})
	return out
}

// keukenLiefdeNLNormalizeInstructions normalizes each selection's text, drops
// empty entries, and joins the remainder with newlines.
func keukenLiefdeNLNormalizeInstructions(items []*goquery.Selection) string {
	lines := make([]string, 0, len(items))
	for _, item := range items {
		text := normalize.String(item.Text())
		if text == "" {
			continue
		}
		lines = append(lines, text)
	}
	return strings.Join(lines, "\n")
}

// keukenLiefdeNLFindStrong returns the first strong element whose exact text
// matches the requested string, mirroring BeautifulSoup's string= filter.
func keukenLiefdeNLFindStrong(ctx *Context, text string) *goquery.Selection {
	if ctx == nil || ctx.DOM == nil {
		return nil
	}
	strongs := ctx.DOM.Selections("strong")
	if strongs == nil {
		return nil
	}
	var found *goquery.Selection
	strongs.EachWithBreak(func(_ int, item *goquery.Selection) bool {
		if item.Text() == text {
			found = item
			return false
		}
		return true
	})
	return found
}
