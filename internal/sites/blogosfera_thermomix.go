//nolint:misspell // Spanish page vocabulary
package sites

import (
	"strings"
	"unicode"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/normalize"
	"golang.org/x/net/html"
)

// BlogosferaThermomix ports recipe_scrapers.BlogosferaThermomix for the
// Blogosfera Thermomix domains.
var blogosferaThermomixScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"author":        blogosferaThermomixAuthor,
		"canonical_url": blogosferaThermomixCanonicalURL,
		"image":         blogosferaThermomixImage,
		"ingredients": func(ctx *Context) (any, bool, error) {
			return blogosferaThermomixIngredients(ctx), true, nil
		},
		"instructions": func(ctx *Context) (any, bool, error) {
			return blogosferaThermomixInstructions(ctx), true, nil
		},
		"language": func(*Context) (any, bool, error) {
			return "es", true, nil
		},
		"site_name": blogosferaThermomixSiteName,
		"title": func(ctx *Context) (any, bool, error) {
			return Text(ctx, "h1"), true, nil
		},
		"yields": blogosferaThermomixYields,
	},
}

func blogosferaThermomixCanonicalURL(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, true, nil
	}
	var value string
	found := false
	ctx.DOM.Selections("link").EachWithBreak(func(_ int, link *goquery.Selection) bool {
		rel, _ := link.Attr("rel")
		if !strings.Contains(rel, "canonical") {
			return true
		}
		href, _ := link.Attr("href")
		value = strings.Trim(href, "\\\"")
		found = true
		return false
	})
	if !found {
		return nil, true, nil
	}
	return value, true, nil
}

func blogosferaThermomixAuthor(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, true, nil
	}
	var value string
	found := false
	ctx.DOM.Selections("nav").EachWithBreak(func(_ int, nav *goquery.Selection) bool {
		label, _ := nav.Attr("aria-label")
		if !strings.Contains(label, "breadcrumb") {
			return true
		}
		links := nav.Find("a")
		if links.Length() < 3 {
			return true
		}
		value = blogosferaThermomixPythonTitle(strings.TrimSpace(links.Eq(2).Text()))
		found = true
		return false
	})
	if !found {
		return nil, true, nil
	}
	return value, true, nil
}

func blogosferaThermomixSiteName(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, true, nil
	}
	var value string
	found := false
	ctx.DOM.Selections("meta").EachWithBreak(func(_ int, meta *goquery.Selection) bool {
		property, _ := meta.Attr("property")
		if !strings.Contains(property, "og:site_name") {
			return true
		}
		content, _ := meta.Attr("content")
		value = strings.Trim(content, "\\\"")
		found = true
		return false
	})
	if !found {
		return nil, true, nil
	}
	return value, true, nil
}

func blogosferaThermomixImage(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, true, nil
	}
	var value string
	found := false
	ctx.DOM.Selections("main p a img, main p img").EachWithBreak(func(_ int, img *goquery.Selection) bool {
		raw, _ := img.Attr("src")
		if raw == "" {
			raw, _ = img.Attr("data-src")
		}
		raw = strings.Trim(raw, "\\\"")
		if raw != "" && !strings.Contains(raw, "recipeImgFallback") {
			value = raw
			found = true
			return false
		}
		return true
	})
	if !found {
		return nil, true, nil
	}
	return value, true, nil
}

func blogosferaThermomixIngredients(ctx *Context) []string {
	if ctx == nil || ctx.DOM == nil {
		return nil
	}

	// Format 1: <p><strong>Ingredientes</strong></p> followed by a <ul>.
	var out []string
	handled := false
	ctx.DOM.Selections("strong").EachWithBreak(func(_ int, strong *goquery.Selection) bool {
		if strings.TrimSpace(strong.Text()) != "Ingredientes" {
			return true
		}
		list := strong.Parent().NextAllFiltered("ul").First()
		if list.Length() == 0 {
			return true
		}
		out = []string{}
		list.Find("li").Each(func(_ int, item *goquery.Selection) {
			out = append(out, normalize.String(item.Text()))
		})
		handled = true
		return false
	})
	if handled {
		return out
	}

	// Formats 2 and 3: a <p> header followed by paragraphs or lists.
	header := blogosferaThermomixSectionHeader(ctx, "Ingredientes")
	if header == nil {
		return nil
	}
	result := []string{}
loop:
	for sibling := header.Next(); sibling.Length() > 0; sibling = sibling.Next() {
		switch goquery.NodeName(sibling) {
		case "p":
			if keyword := blogosferaThermomixSectionKeyword(sibling.Text()); keyword == "Preparación" || keyword == "Elaboración" {
				break loop
			}
			if blogosferaThermomixHasSectionTag(sibling) {
				break loop
			}
			if sibling.Find("img").Length() > 0 && strings.TrimSpace(sibling.Text()) == "" {
				continue
			}
			for _, line := range blogosferaThermomixLines(blogosferaThermomixText(sibling, "\n")) {
				if line = normalize.String(line); line != "" {
					result = append(result, line)
				}
			}
		case "ul":
			sibling.Find("li").Each(func(_ int, item *goquery.Selection) {
				result = append(result, normalize.String(item.Text()))
			})
		}
	}
	if len(result) > 0 {
		return result
	}
	return nil
}

func blogosferaThermomixInstructions(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}

	// Format 1: <p><strong>Preparación</strong></p> followed by an <ol>.
	var out []string
	handled := false
	ctx.DOM.Selections("strong").EachWithBreak(func(_ int, strong *goquery.Selection) bool {
		if strings.TrimSpace(strong.Text()) != "Preparación" {
			return true
		}
		list := strong.Parent().NextAllFiltered("ol").First()
		if list.Length() == 0 {
			return true
		}
		out = []string{}
		list.Find("li").Each(func(_ int, item *goquery.Selection) {
			out = append(out, normalize.String(blogosferaThermomixText(item, " ")))
		})
		handled = true
		return false
	})
	if handled {
		return strings.Join(out, "\n")
	}

	// Formats 2 and 3: a <p> header followed by paragraphs or ordered lists.
	header := blogosferaThermomixSectionHeader(ctx, "Preparación")
	if header == nil {
		header = blogosferaThermomixSectionHeader(ctx, "Elaboración")
	}
	if header == nil {
		return ""
	}
	result := []string{}
	for sibling := header.Next(); sibling.Length() > 0; sibling = sibling.Next() {
		switch goquery.NodeName(sibling) {
		case "p":
			if sibling.Find("img").Length() > 0 && strings.TrimSpace(sibling.Text()) == "" {
				continue
			}
			for _, line := range blogosferaThermomixLines(blogosferaThermomixText(sibling, "\n")) {
				if line = normalize.String(line); line != "" {
					result = append(result, line)
				}
			}
		case "ol":
			sibling.Find("li").Each(func(_ int, item *goquery.Selection) {
				result = append(result, normalize.String(blogosferaThermomixText(item, " ")))
			})
		}
	}
	if len(result) > 0 {
		return strings.Join(result, "\n")
	}
	return ""
}

func blogosferaThermomixYields(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, true, nil
	}
	var value string
	found := false
	ctx.DOM.Selections("p").EachWithBreak(func(_ int, paragraph *goquery.Selection) bool {
		if !strings.Contains(paragraph.Text(), "Ración para") {
			return true
		}
		sibling := paragraph.NextAllFiltered("p").First()
		if sibling.Length() == 0 {
			return true
		}
		value = normalize.String(sibling.Text())
		found = true
		return false
	})
	if !found {
		return nil, true, nil
	}
	return value, true, nil
}

func blogosferaThermomixSectionHeader(ctx *Context, keyword string) *goquery.Selection {
	if ctx == nil || ctx.DOM == nil {
		return nil
	}
	var header *goquery.Selection
	ctx.DOM.Selections("p").EachWithBreak(func(_ int, paragraph *goquery.Selection) bool {
		if blogosferaThermomixSectionKeyword(paragraph.Text()) != keyword {
			return true
		}
		header = paragraph
		return false
	})
	return header
}

func blogosferaThermomixSectionKeyword(text string) string {
	return strings.TrimSpace(strings.TrimRight(strings.TrimSpace(text), ".:"))
}

func blogosferaThermomixHasSectionTag(paragraph *goquery.Selection) bool {
	found := false
	paragraph.Find("b, strong, u").EachWithBreak(func(_ int, element *goquery.Selection) bool {
		text := element.Text()
		if strings.Contains(text, "Preparación") || strings.Contains(text, "Elaboración") {
			found = true
			return false
		}
		return true
	})
	return found
}

// blogosferaThermomixText concatenates descendant text while treating <br> as
// breakText, mirroring the upstream replace_with then get_text sequence.
func blogosferaThermomixText(selection *goquery.Selection, breakText string) string {
	if selection == nil || selection.Length() == 0 {
		return ""
	}
	var builder strings.Builder
	var walk func(*html.Node)
	walk = func(node *html.Node) {
		if node.Type == html.TextNode {
			builder.WriteString(node.Data)
			return
		}
		if node.Type != html.ElementNode {
			return
		}
		if node.Data == "br" {
			builder.WriteString(breakText)
			return
		}
		for child := node.FirstChild; child != nil; child = child.NextSibling {
			walk(child)
		}
	}
	walk(selection.Get(0))
	return builder.String()
}

func blogosferaThermomixLines(text string) []string {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	return strings.FieldsFunc(text, func(r rune) bool {
		switch r {
		case '\n', '\r', '\v', '\f', '\u0085', '\u2028', '\u2029':
			return true
		}
		return false
	})
}

// blogosferaThermomixPythonTitle ports Python str.title for breadcrumb names.
func blogosferaThermomixPythonTitle(text string) string {
	var builder strings.Builder
	previousCased := false
	for _, r := range text {
		if unicode.IsUpper(r) || unicode.IsLower(r) || unicode.IsTitle(r) {
			if previousCased {
				builder.WriteRune(unicode.ToLower(r))
			} else {
				builder.WriteRune(unicode.ToTitle(r))
			}
			previousCased = true
			continue
		}
		builder.WriteRune(r)
		previousCased = false
	}
	return builder.String()
}
