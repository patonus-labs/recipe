package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
)

// Yamasa ports recipe_scrapers.Yamasa for recipe.yamasa.com.
// Implemented fields: author, cuisine, host, ingredient_groups, ingredients,
// instructions
var yamasaScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"author": func(ctx *Context) (any, bool, error) {
			return yamasaAuthor(ctx), true, nil
		},
		"cuisine": func(ctx *Context) (any, bool, error) {
			return "Japanese", true, nil
		},
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return Grouped(ctx, ".group-head", ".ingredient")
		},
		"ingredients": func(ctx *Context) (any, bool, error) {
			return yamasaIngredients(ctx), true, nil
		},
		"instructions": func(ctx *Context) (any, bool, error) {
			return yamasaInstructions(ctx), true, nil
		},
	},
}

func yamasaAuthor(ctx *Context) any {
	if ctx != nil && ctx.DOM != nil {
		var authorHeader *goquery.Selection
		ctx.DOM.Selections("th").Each(func(_ int, header *goquery.Selection) {
			if authorHeader != nil {
				return
			}
			if value, ok := yamasaSingleString(header); ok && value == "Author" {
				authorHeader = header
			}
		})
		if authorHeader != nil {
			if cell := authorHeader.NextAllFiltered("td").First(); cell.Length() > 0 {
				return yamasaStrippedText(cell)
			}
		}
	}
	if ctx != nil && ctx.Schema != nil {
		if author, err := ctx.Schema.Author(); err == nil && author != "" {
			return author
		}
	}
	return ""
}

func yamasaIngredients(ctx *Context) []string {
	out := []string{}
	if ctx == nil || ctx.DOM == nil {
		return out
	}
	ctx.DOM.Selections(".ingredients .ingredient").Each(func(_ int, item *goquery.Selection) {
		out = append(out, yamasaStrippedStrings(item))
	})
	return out
}

func yamasaInstructions(ctx *Context) string {
	if ctx == nil || ctx.Schema == nil {
		return ""
	}
	lines := strings.Split(ctx.Schema.Instructions(), "\n")
	filtered := make([]string, 0, len(lines))
	for _, line := range lines {
		if strings.ToLower(strings.TrimSpace(line)) == "preparation" {
			continue
		}
		filtered = append(filtered, line)
	}
	return strings.Join(filtered, "\n")
}

// yamasaSingleString mirrors BeautifulSoup's Tag.string: a tag has a string
// value only when it has exactly one child and that child is a text node or a
// tag with a single string child.
func yamasaSingleString(selection *goquery.Selection) (string, bool) {
	if selection == nil {
		return "", false
	}
	contents := selection.Contents()
	if contents.Length() != 1 {
		return "", false
	}
	child := contents.First()
	switch goquery.NodeName(child) {
	case "#text":
		return child.Text(), true
	case "#comment", "script", "style", "template":
		return "", false
	default:
		return yamasaSingleString(child)
	}
}

// yamasaStrippedText mirrors BeautifulSoup's get_text(strip=True).
func yamasaStrippedText(selection *goquery.Selection) string {
	var b strings.Builder
	yamasaWalkText(selection, func(text string) {
		b.WriteString(strings.TrimSpace(text))
	})
	return b.String()
}

// yamasaStrippedStrings mirrors " ".join(selection.stripped_strings).
func yamasaStrippedStrings(selection *goquery.Selection) string {
	var parts []string
	yamasaWalkText(selection, func(text string) {
		if text = strings.TrimSpace(text); text != "" {
			parts = append(parts, text)
		}
	})
	return strings.Join(parts, " ")
}

func yamasaWalkText(selection *goquery.Selection, visit func(string)) {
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
			yamasaWalkText(child, visit)
		}
	})
}
