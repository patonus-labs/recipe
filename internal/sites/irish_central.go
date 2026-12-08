package sites

import (
	"strings"
	"unicode"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/normalize"
	"golang.org/x/net/html"
)

// IrishCentral ports recipe_scrapers.IrishCentral for irishcentral.com.
// Hosts: irishcentral.com
// Implemented fields: author, description, ingredients, instructions,
// keywords, title, total_time, yields
var irishCentralScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"author": func(ctx *Context) (any, bool, error) {
			return irishCentralAuthor(ctx), true, nil
		},
		"description": func(ctx *Context) (any, bool, error) {
			return Attr(ctx, "meta[property='og:description']", "content"), true, nil
		},
		"ingredients": func(ctx *Context) (any, bool, error) {
			return irishCentralIngredients(ctx), true, nil
		},
		"instructions": func(ctx *Context) (any, bool, error) {
			return irishCentralInstructions(ctx), true, nil
		},
		"keywords": func(ctx *Context) (any, bool, error) {
			return irishCentralKeywords(ctx), true, nil
		},
		"title": func(ctx *Context) (any, bool, error) {
			return Attr(ctx, "meta[property='og:title']", "content"), true, nil
		},
		"total_time": func(ctx *Context) (any, bool, error) {
			// Upstream raises FieldNotProvidedByWebsiteException(return_value=None).
			return nil, true, nil
		},
		"yields": irishCentralYields,
	},
}

func irishCentralAuthor(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	element := ctx.DOM.Selection("div.article-header-byline-author")
	if element == nil {
		return ""
	}
	return irishCentralStrippedText(element.Get(0))
}

// irishCentralIngredients reads the "-" paragraphs after "Ingredients:", then
// falls back to the first ul after the label.
func irishCentralIngredients(ctx *Context) []string {
	if ctx == nil || ctx.DOM == nil {
		return []string{}
	}
	label := irishCentralFindByString(ctx, "p", "Ingredients:")
	if label == nil {
		return []string{}
	}

	out := make([]string, 0)
	label.NextAllFiltered("p").EachWithBreak(func(_ int, paragraph *goquery.Selection) bool {
		text := normalize.String(paragraph.Text())
		if text == "" {
			return true
		}
		lower := strings.ToLower(text)
		if lower == "most read" || lower == "popular" {
			return true
		}
		if !strings.HasPrefix(text, "-") && !irishCentralHasDigit(text) {
			return false
		}
		out = append(out, strings.TrimSpace(strings.TrimLeft(text, "-")))
		return true
	})
	if len(out) > 0 {
		return out
	}

	list := irishCentralFindNextElement(label.Get(0), "ul")
	if list == nil {
		return []string{}
	}
	items := goquery.NewDocumentFromNode(list).Find("li")
	fallback := make([]string, 0, items.Length())
	items.Each(func(_ int, item *goquery.Selection) {
		plain := irishCentralStrippedText(item.Get(0))
		if plain == "" {
			return
		}
		lower := strings.ToLower(plain)
		if lower == "most read" || lower == "popular" {
			return
		}
		fallback = append(fallback, normalize.String(item.Text()))
	})
	return fallback
}

func irishCentralInstructions(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	label := irishCentralFindByString(ctx, "p", "Method")
	if label == nil {
		return ""
	}
	out := make([]string, 0)
	label.NextAllFiltered("p").EachWithBreak(func(_ int, step *goquery.Selection) bool {
		text := normalize.String(step.Text())
		if text == "" || strings.HasPrefix(text, "*") {
			return false
		}
		out = append(out, text)
		return true
	})
	return strings.Join(out, "\n")
}

func irishCentralKeywords(ctx *Context) []string {
	value := Attr(ctx, "meta[name='keywords']", "content")
	if value == "" {
		return []string{}
	}
	parts := strings.Split(value, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		out = append(out, strings.TrimSpace(part))
	}
	return out
}

func irishCentralYields(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, true, nil
	}
	label := irishCentralFindByString(ctx, "strong", "Serves:")
	if label == nil {
		return nil, true, nil
	}
	text := normalize.String(label.Text())
	value := strings.TrimSpace(strings.ReplaceAll(text, "Serves:", ""))
	yields, err := normalize.Yields(value)
	if err != nil {
		return nil, true, err
	}
	return yields, true, nil
}

// irishCentralFindByString returns the first element matching selector whose
// BeautifulSoup-style .string contains needle.
func irishCentralFindByString(ctx *Context, selector, needle string) *goquery.Selection {
	selections := ctx.DOM.Selections(selector)
	if selections == nil {
		return nil
	}
	var found *goquery.Selection
	selections.EachWithBreak(func(_ int, selection *goquery.Selection) bool {
		text, ok := irishCentralBSString(selection.Get(0))
		if ok && strings.Contains(text, needle) {
			found = selection
			return false
		}
		return true
	})
	return found
}

func irishCentralBSString(node *html.Node) (string, bool) {
	if node == nil {
		return "", false
	}
	var only *html.Node
	for child := node.FirstChild; child != nil; child = child.NextSibling {
		if child.Type == html.CommentNode {
			continue
		}
		if only != nil {
			return "", false
		}
		only = child
	}
	if only == nil {
		return "", false
	}
	if only.Type == html.TextNode {
		return only.Data, true
	}
	if only.Type == html.ElementNode {
		return irishCentralBSString(only)
	}
	return "", false
}

func irishCentralFindNextElement(start *html.Node, name string) *html.Node {
	for child := start.FirstChild; child != nil; child = child.NextSibling {
		if found := irishCentralFirstElement(child, name); found != nil {
			return found
		}
	}
	for current := start; current != nil; current = current.Parent {
		for sibling := current.NextSibling; sibling != nil; sibling = sibling.NextSibling {
			if found := irishCentralFirstElement(sibling, name); found != nil {
				return found
			}
		}
	}
	return nil
}

func irishCentralFirstElement(node *html.Node, name string) *html.Node {
	if node == nil {
		return nil
	}
	if node.Type == html.ElementNode && node.Data == name {
		return node
	}
	for child := node.FirstChild; child != nil; child = child.NextSibling {
		if found := irishCentralFirstElement(child, name); found != nil {
			return found
		}
	}
	return nil
}

func irishCentralStrippedText(node *html.Node) string {
	if node == nil {
		return ""
	}
	if node.Type == html.TextNode {
		return strings.TrimSpace(node.Data)
	}
	var b strings.Builder
	for child := node.FirstChild; child != nil; child = child.NextSibling {
		b.WriteString(irishCentralStrippedText(child))
	}
	return b.String()
}

func irishCentralHasDigit(value string) bool {
	for _, r := range value {
		if unicode.IsDigit(r) {
			return true
		}
	}
	return false
}
