package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
)

// RutgerBakt ports recipe_scrapers.RutgerBakt for rutgerbakt.nl.
var rutgerBaktScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"author": func(ctx *Context) (any, bool, error) {
			return "Rutger van den Broek", true, nil
		},
		"category": func(ctx *Context) (any, bool, error) {
			return rutgerBaktCategory(ctx), true, nil
		},
		"description": func(ctx *Context) (any, bool, error) {
			return rutgerBaktDescription(ctx), true, nil
		},
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return Grouped(ctx, ".cd-mod-boxed__container > .cd-mod-boxed__item strong", ".cd-mod-boxed__item:not(:has(strong))")
		},
		"instructions": func(ctx *Context) (any, bool, error) {
			return rutgerBaktInstructions(ctx), true, nil
		},
		"title": rutgerBaktTitle,
		"yields": func(ctx *Context) (any, bool, error) {
			return nil, true, nil
		},
	},
}

func rutgerBaktTitle(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.Schema == nil {
		return nil, true, nil
	}
	title, err := ctx.Schema.Title()
	if err != nil {
		return nil, true, err
	}
	title = strings.ReplaceAll(title, " – recept", "")
	title = strings.ReplaceAll(title, " – Recept", "")
	return title, true, nil
}

func rutgerBaktCategory(ctx *Context) any {
	if ctx == nil || ctx.DOM == nil {
		return nil
	}
	container := ctx.DOM.Selection("div.cd-lay-footer__sub")
	if container == nil {
		return nil
	}
	links := container.Find("a")
	if links.Length() <= 1 {
		return nil
	}
	return rutgerBaktStrippedText(ctx, links.Eq(1))
}

func rutgerBaktDescription(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	paragraph := ctx.DOM.Selection("p")
	if paragraph == nil {
		return ""
	}
	return strings.ReplaceAll(paragraph.Text(), "\n", " ")
}

func rutgerBaktInstructions(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}

	headings := []*goquery.Selection{}
	ctx.DOM.Selections("h2").Each(func(_ int, heading *goquery.Selection) {
		if class, ok := heading.Attr("class"); ok && strings.Contains(strings.ToLower(class), "photo") {
			return
		}
		headings = append(headings, heading)
	})

	// Upstream reverses the filtered headings and stops at the first one with
	// a keyword token. Without a match the last examined heading (the first in
	// document order) is still used.
	var heading *goquery.Selection
	for i := len(headings) - 1; i >= 0; i-- {
		heading = headings[i]
		if rutgerBaktInstructionHeading(heading.Text()) {
			break
		}
	}
	if heading == nil {
		return ""
	}

	lines := []string{}
	heading.NextAllFiltered("p, h2, h3, h4").Each(func(_ int, item *goquery.Selection) {
		text := strings.ToLower(item.Text())
		for _, marker := range []string{"foto: ", "foto's: ", "foto’s: "} {
			if strings.Contains(text, marker) {
				return
			}
		}
		lines = append(lines, strings.TrimSpace(strings.ReplaceAll(item.Text(), "\n", " ")))
	})
	return strings.Join(lines, "\n")
}

func rutgerBaktInstructionHeading(text string) bool {
	tokens := strings.Split(strings.ToLower(text), " ")
	for _, keyword := range []string{"recept", "bereiding", "maken", "maak"} {
		for _, token := range tokens {
			if token == keyword {
				return true
			}
		}
	}
	return false
}

// rutgerBaktStrippedText mirrors BeautifulSoup's get_text(strip=True).
func rutgerBaktStrippedText(ctx *Context, selection *goquery.Selection) string {
	if ctx == nil || ctx.DOM == nil || selection == nil {
		return ""
	}
	var b strings.Builder
	for _, node := range ctx.DOM.TextNodes(selection) {
		b.WriteString(strings.TrimSpace(node))
	}
	return b.String()
}
