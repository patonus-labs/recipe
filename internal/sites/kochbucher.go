package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
)

// Kochbucher ports recipe_scrapers.Kochbucher for kochbucher.com.
var kochbucherScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"author": func(ctx *Context) (any, bool, error) {
			return Text(ctx, "span.author-name.vcard.fn.author"), true, nil
		},
		"category": func(ctx *Context) (any, bool, error) {
			return Text(ctx, "span.post-head-cat"), true, nil
		},
		"ingredients": func(ctx *Context) (any, bool, error) {
			return kochbucherIngredients(ctx), true, nil
		},
		"instructions": func(ctx *Context) (any, bool, error) {
			return kochbucherInstructions(ctx), true, nil
		},
		"site_name": func(ctx *Context) (any, bool, error) {
			return "Kochbucher", true, nil
		},
		"title": func(ctx *Context) (any, bool, error) {
			return Text(ctx, "h1.post-title.entry-title.left"), true, nil
		},
	},
}

// kochbucherParagraphAfter ports soup.find("p", string=<heading>).find_next(name="p"):
// the heading paragraph must have one bare text node and the result is the next
// paragraph element in document order.
func kochbucherParagraphAfter(ctx *Context, heading string) *goquery.Selection {
	if ctx == nil || ctx.DOM == nil {
		return nil
	}
	paragraphs := ctx.DOM.Selections("p")
	if paragraphs == nil {
		return nil
	}
	var next *goquery.Selection
	found := false
	paragraphs.EachWithBreak(func(_ int, paragraph *goquery.Selection) bool {
		if !found {
			contents := paragraph.Contents()
			if contents.Length() == 1 &&
				goquery.NodeName(contents.First()) == "#text" &&
				contents.First().Text() == heading {
				found = true
			}
			return true
		}
		next = paragraph
		return false
	})
	return next
}

func kochbucherIngredients(ctx *Context) []string {
	paragraph := kochbucherParagraphAfter(ctx, "Zutaten")
	if paragraph == nil {
		return nil
	}
	parts := strings.Split(paragraph.Text(), "\n")
	ingredients := make([]string, 0, len(parts))
	for _, part := range parts {
		if ingredient := strings.TrimSpace(part); ingredient != "" {
			ingredients = append(ingredients, ingredient)
		}
	}
	return ingredients
}

func kochbucherInstructions(ctx *Context) string {
	paragraph := kochbucherParagraphAfter(ctx, "Zubereitung")
	if paragraph == nil {
		return ""
	}
	raw := strings.ReplaceAll(paragraph.Text(), "– ", "")
	lines := strings.Split(raw, "\n")
	instructions := make([]string, 0, len(lines))
	for _, line := range lines {
		if line != "" {
			instructions = append(instructions, line)
		}
	}
	return strings.Join(instructions, "\n")
}
