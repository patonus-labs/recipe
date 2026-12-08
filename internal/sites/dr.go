package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/normalize"
)

// Dr ports recipe_scrapers.Dr for dr.dk.
// Implemented fields: author, host, ingredients, instructions, title
var drScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"author": func(ctx *Context) (any, bool, error) {
			return drAuthor(ctx), true, nil
		},
		"ingredients": func(ctx *Context) (any, bool, error) {
			return drIngredients(ctx), true, nil
		},
		"instructions": func(ctx *Context) (any, bool, error) {
			return drInstructions(ctx), true, nil
		},
		"title": func(ctx *Context) (any, bool, error) {
			return drTitle(ctx), true, nil
		},
	},
}

func drTitle(ctx *Context) any {
	if ctx == nil || ctx.DOM == nil {
		return nil
	}
	title := ctx.DOM.Selection("span.dre-title-text")
	if title == nil {
		return nil
	}
	return drRawText(title)
}

func drAuthor(ctx *Context) any {
	if ctx == nil || ctx.DOM == nil {
		return nil
	}
	container := ctx.DOM.Selection("div.dre-byline__contribution-details")
	if container == nil {
		return nil
	}
	author := container.Find(`span[itemprop="name"]`).First()
	if author.Length() == 0 {
		return nil
	}
	return drRawText(author)
}

func drIngredients(ctx *Context) []string {
	out := []string{}
	if ctx == nil || ctx.DOM == nil {
		return out
	}
	ctx.DOM.Selections("div.dre-list.dre-variables").Each(func(_ int, list *goquery.Selection) {
		ul := list.Find("ul.dre-list__list").First()
		if ul.Length() == 0 {
			return
		}
		ul.Find("li.dre-list-item").Each(func(_ int, item *goquery.Selection) {
			content := item.Find("span.dre-list-item__content").First()
			if content.Length() == 0 {
				return
			}
			paragraph := content.Find("p").First()
			if paragraph.Length() == 0 {
				return
			}
			out = append(out, normalize.String(drRawText(paragraph)))
		})
	})
	return out
}

func drInstructions(ctx *Context) any {
	if ctx == nil || ctx.DOM == nil {
		return nil
	}
	var heading *goquery.Selection
	ctx.DOM.Selections("div").Each(func(_ int, div *goquery.Selection) {
		if heading != nil {
			return
		}
		if drRawText(div) == "Fremgangsmåde" {
			heading = div
		}
	})
	if heading == nil {
		return nil
	}
	section := heading.Closest("section")
	if section.Length() == 0 {
		return nil
	}
	out := []string{}
	section.Find("div.dre-speech").Each(func(_ int, speech *goquery.Selection) {
		paragraph := speech.Find("p.dre-article-body-paragraph").First()
		if paragraph.Length() == 0 {
			return
		}
		out = append(out, normalize.String(drRawText(paragraph)))
	})
	return strings.Join(out, "\n")
}

// drRawText mirrors BeautifulSoup's get_text() without stripping, which skips
// style and script contents.
func drRawText(selection *goquery.Selection) string {
	var b strings.Builder
	drWalkText(selection, func(text string) {
		b.WriteString(text)
	})
	return b.String()
}

func drWalkText(selection *goquery.Selection, visit func(string)) {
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
			drWalkText(child, visit)
		}
	})
}
