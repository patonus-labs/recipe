package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/normalize"
)

// Abril ports recipe_scrapers.Abril for claudia.abril.com.br.
var abrilScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"instructions": func(ctx *Context) (any, bool, error) {
			return abrilInstructions(ctx), true, nil
		},
		"prep_time": func(ctx *Context) (any, bool, error) {
			return abrilTime(ctx, []string{"preparo"})
		},
		"cook_time": func(ctx *Context) (any, bool, error) {
			return abrilTime(ctx, []string{"cocção", "coccao"})
		},
	},
}

func abrilInstructions(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	items := ctx.DOM.Selections("section.receita-preparo .preparo-item")
	out := make([]string, 0, items.Length())
	items.Each(func(_ int, item *goquery.Selection) {
		nodes := ctx.DOM.TextNodes(item)
		parts := make([]string, 0, len(nodes))
		for _, node := range nodes {
			parts = append(parts, strings.TrimSpace(node))
		}
		text := strings.Join(parts, " ")
		if text != "" {
			out = append(out, text)
		}
	})
	return strings.Join(out, "\n")
}

func abrilTime(ctx *Context, keywords []string) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	boxes := ctx.DOM.Selections("section.receita-lista-preparo .box-primario")
	var minutes any
	found := false
	var parseErr error
	boxes.EachWithBreak(func(_ int, box *goquery.Selection) bool {
		title := box.Find(".box-primario-title").First()
		if title.Length() == 0 {
			return true
		}
		titleText := strings.ToLower(title.Text())
		matches := false
		for _, keyword := range keywords {
			if strings.Contains(titleText, keyword) {
				matches = true
				break
			}
		}
		if !matches {
			return true
		}
		value := box.Find(".progress-text").First()
		if value.Length() == 0 {
			return true
		}
		parsed, ok, err := normalize.Minutes(value.Text())
		if err != nil {
			parseErr = err
			return false
		}
		if ok {
			minutes = parsed
		}
		found = true
		return false
	})
	if parseErr != nil {
		return nil, true, parseErr
	}
	if !found {
		return nil, true, nil
	}
	return minutes, true, nil
}
