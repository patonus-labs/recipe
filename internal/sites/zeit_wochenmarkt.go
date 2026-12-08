package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/normalize"
)

var zeitWochenmarktScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"author": func(ctx *Context) (any, bool, error) {
			return zeitWochenmarktAuthor(ctx), true, nil
		},
		"ingredients":  zeitWochenmarktIngredients,
		"instructions": zeitWochenmarktInstructions,
	},
}

func zeitWochenmarktAuthor(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	link := ctx.DOM.Selection("a[rel='author']")
	if link == nil {
		return ""
	}
	return strings.TrimSpace(link.Text())
}

func zeitWochenmarktIngredients(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return []string{}, true, nil
	}
	collections := ctx.DOM.Selections(".recipe-list-collection")
	if collections == nil {
		return []string{}, true, nil
	}
	out := []string{}
	collections.Each(func(_ int, collection *goquery.Selection) {
		collection.Find(".recipe-list-collection__special-ingredient").Each(func(_ int, item *goquery.Selection) {
			out = append(out, normalize.String(item.Text()))
		})
		collection.Find(".recipe-list-collection__list li").Each(func(_ int, item *goquery.Selection) {
			out = append(out, normalize.String(item.Text()))
		})
	})
	return out, true, nil
}

func zeitWochenmarktInstructions(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return "", true, nil
	}
	heading := ctx.DOM.Selection("h2.article__subheading.article__subheading--recipe.article__item")
	if heading == nil {
		return "", true, nil
	}
	paragraphs := heading.NextAllFiltered("p.paragraph.article__item")
	paragraphs = paragraphs.AddSelection(heading.NextAll().Find("p.paragraph.article__item"))
	lines := make([]string, 0, paragraphs.Length())
	paragraphs.Each(func(_ int, paragraph *goquery.Selection) {
		lines = append(lines, normalize.String(paragraph.Text()))
	})
	return strings.Join(lines, "\n"), true, nil
}
