package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/normalize"
)

const (
	felixKitchenMarkSeparator       = " "
	felixKitchenIngredientSeparator = "• "
)

// FelixKitchen ports recipe_scrapers.FelixKitchen for felix.kitchen.
var felixKitchenScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"author": func(ctx *Context) (any, bool, error) {
			return felixKitchenAuthor(ctx), true, nil
		},
		"description": func(ctx *Context) (any, bool, error) {
			return felixKitchenDescription(ctx), true, nil
		},
		"ingredients": func(ctx *Context) (any, bool, error) {
			return felixKitchenIngredients(ctx), true, nil
		},
		"instructions": func(ctx *Context) (any, bool, error) {
			return felixKitchenInstructions(ctx), true, nil
		},
		"title": func(ctx *Context) (any, bool, error) {
			return normalize.String(Attr(ctx, `meta[property="og:title"]`, "content")), true, nil
		},
		"total_time": func(ctx *Context) (any, bool, error) {
			return nil, true, nil
		},
		"yields": func(ctx *Context) (any, bool, error) {
			return felixKitchenYields(ctx), true, nil
		},
	},
}

// felixKitchenStepDivs returns the columns blocks that hold each preparation
// step and its ingredient column.
func felixKitchenStepDivs(ctx *Context) *goquery.Selection {
	if ctx == nil || ctx.DOM == nil {
		return nil
	}
	return ctx.DOM.Selections(`div[class*="wp-block-columns is-layout-flex"]`)
}

func felixKitchenAuthor(ctx *Context) any {
	if ctx == nil || ctx.DOM == nil {
		return nil
	}
	links := ctx.DOM.Selections("span.author > a")
	if links == nil || links.Length() == 0 {
		return nil
	}
	return links.First().Text()
}

func felixKitchenYields(ctx *Context) any {
	if ctx == nil || ctx.DOM == nil {
		return nil
	}
	heading := ctx.DOM.Selection("p.ti")
	if heading == nil {
		return nil
	}
	container := heading.NextAllFiltered("p").First()
	if container.Length() == 0 {
		return nil
	}
	strong := container.Find("strong").First()
	if strong.Length() == 0 {
		return nil
	}
	return strong.Text()
}

// felixKitchenIngredients splits each em element's bullet list into individual
// ingredients.
func felixKitchenIngredients(ctx *Context) []string {
	out := []string{}
	steps := felixKitchenStepDivs(ctx)
	if steps == nil {
		return out
	}
	steps.Each(func(_ int, step *goquery.Selection) {
		container := step.Find("div").First()
		if container.Length() == 0 {
			return
		}
		container.Find("em").Each(func(_ int, em *goquery.Selection) {
			text := normalize.String(em.Text())
			text = strings.TrimLeft(text, felixKitchenIngredientSeparator)
			out = append(out, strings.Split(text, felixKitchenIngredientSeparator)...)
		})
	})
	return out
}

// felixKitchenInstructions collects the paragraph lines from the second div of
// every step. The first direct mark in a paragraph gains a trailing space, and
// br elements become newlines before each line is normalized.
func felixKitchenInstructions(ctx *Context) string {
	lines := []string{}
	steps := felixKitchenStepDivs(ctx)
	if steps == nil {
		return ""
	}
	steps.Each(func(_ int, step *goquery.Selection) {
		divs := step.Find("div")
		if divs.Length() < 2 {
			return
		}
		instructions := divs.Eq(1)
		instructions.Find("p").Each(func(_ int, paragraph *goquery.Selection) {
			text := felixKitchenInstructionParagraph(paragraph)
			for line := range strings.SplitSeq(text, "\n") {
				lines = append(lines, normalize.String(line))
			}
		})
	})
	return strings.Join(lines, "\n")
}

// felixKitchenInstructionParagraph concatenates a paragraph's contents like
// BeautifulSoup's .text after the upstream mark/br mutations.
func felixKitchenInstructionParagraph(paragraph *goquery.Selection) string {
	var b strings.Builder
	markSeparated := false
	paragraph.Contents().Each(func(_ int, child *goquery.Selection) {
		name := goquery.NodeName(child)
		switch {
		case name == "#text":
			b.WriteString(child.Text())
		case name == "br":
			b.WriteString("\n")
		case name == "mark" && !markSeparated:
			markSeparated = true
			b.WriteString(felixKitchenInstructionInnerText(child))
			b.WriteString(felixKitchenMarkSeparator)
		default:
			b.WriteString(felixKitchenInstructionInnerText(child))
		}
	})
	return b.String()
}

func felixKitchenInstructionInnerText(selection *goquery.Selection) string {
	var b strings.Builder
	selection.Contents().Each(func(_ int, child *goquery.Selection) {
		name := goquery.NodeName(child)
		if name == "#text" {
			b.WriteString(child.Text())
			return
		}
		if name == "br" {
			b.WriteString("\n")
			return
		}
		b.WriteString(felixKitchenInstructionInnerText(child))
	})
	return b.String()
}

// felixKitchenDescription concatenates the leading direct p children of
// div.entry-content, stopping at the first other element.
func felixKitchenDescription(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	content := ctx.DOM.Selection("div.entry-content")
	if content == nil {
		return ""
	}
	lines := []string{}
	content.Children().EachWithBreak(func(_ int, child *goquery.Selection) bool {
		if goquery.NodeName(child) != "p" {
			return false
		}
		lines = append(lines, child.Text())
		return true
	})
	return strings.Join(lines, "\n")
}
