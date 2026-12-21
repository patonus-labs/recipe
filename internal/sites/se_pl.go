package sites

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/PuerkitoBio/goquery"
	"golang.org/x/net/html"

	"github.com/patonus-labs/recipe/internal/normalize"
)

// SePl ports rcpr's SePl extractor. Recipes are published on the Beszamel
// subdomain; its Recipe JSON-LD is complete except for categories and its
// ingredient list either includes section headings or merges lines separated
// by <br>, so both fields are read from the recipe DOM.
var sePlScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"category":    sePlCategories,
		"ingredients": sePlIngredients,
	},
}

func sePlCategories(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	var categories []string
	ctx.DOM.Selections("ol.breadcrumbs a.breadcrumbs__link").Each(func(_ int, link *goquery.Selection) {
		value := normalize.String(link.Text())
		if value == "" {
			return
		}
		switch strings.ToLower(value) {
		case "beszamel", "przepisy", "strona główna":
			return
		}
		categories = append(categories, value)
	})
	if len(categories) == 0 {
		return nil, false, nil
	}
	return categories, true, nil
}

func sePlIngredients(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	container := ctx.DOM.Selection(".ingredients__items")
	if container == nil {
		return nil, false, nil
	}
	var items []string
	container.Find("li").Each(func(_ int, item *goquery.Selection) {
		for _, line := range sePlLines(item) {
			if sePlIngredientHeading(line) {
				continue
			}
			items = append(items, line)
		}
	})
	if len(items) == 0 {
		return nil, false, nil
	}
	return items, true, nil
}

func sePlIngredientHeading(line string) bool {
	if strings.HasSuffix(line, ":") {
		return true
	}
	for _, r := range line {
		if unicode.IsDigit(r) {
			return false
		}
	}
	first, _ := utf8.DecodeRuneInString(line)
	return first != utf8.RuneError && unicode.IsUpper(first)
}

func sePlLines(root *goquery.Selection) []string {
	var lines []string
	var buffer strings.Builder
	flush := func() {
		if text := normalize.String(buffer.String()); text != "" {
			lines = append(lines, text)
		}
		buffer.Reset()
	}
	var walk func(*html.Node)
	walk = func(node *html.Node) {
		if node.Type == html.TextNode {
			buffer.WriteString(node.Data)
			return
		}
		if node.Type != html.ElementNode {
			return
		}
		if node.Data == "br" {
			flush()
			return
		}
		for child := node.FirstChild; child != nil; child = child.NextSibling {
			walk(child)
		}
	}
	if root != nil {
		for _, node := range root.Nodes {
			walk(node)
		}
	}
	flush()
	return lines
}
