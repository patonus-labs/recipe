package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/grouping"
	"golang.org/x/net/html"
)

// Bakels ports recipe_scrapers.Bakels for bakels.co.uk and bakels.com.au.
// Hosts: bakels.co.uk, bakels.com.au
// Implemented fields: author, category, description, ingredient_groups,
// ingredients, instructions, title
var bakelsScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"author": func(ctx *Context) (any, bool, error) {
			return bakelsAuthor(ctx), true, nil
		},
		"category": func(ctx *Context) (any, bool, error) {
			return bakelsCategory(ctx), true, nil
		},
		"description": func(ctx *Context) (any, bool, error) {
			return bakelsDescription(ctx), true, nil
		},
		"ingredient_groups": bakelsIngredientGroups,
		"ingredients": func(ctx *Context) (any, bool, error) {
			return bakelsIngredients(ctx), true, nil
		},
		"instructions": func(ctx *Context) (any, bool, error) {
			return bakelsInstructions(ctx), true, nil
		},
		"title": func(ctx *Context) (any, bool, error) {
			if ctx == nil || ctx.DOM == nil {
				return "", true, nil
			}
			heading := ctx.DOM.Selection("h1")
			if heading == nil {
				return "", true, nil
			}
			return bakelsNodeText(heading.Get(0)), true, nil
		},
	},
}

// bakelsAuthor reads site_name(), which the OpenGraph fill plugin supplies.
func bakelsAuthor(ctx *Context) string {
	if ctx != nil && ctx.OpenGraph != nil {
		if name, err := ctx.OpenGraph.SiteName(); err == nil {
			return name
		}
	}
	return Attr(ctx, "meta[property='og:site_name']", "content")
}

func bakelsCategory(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	headings := ctx.DOM.Selections("h4")
	if headings == nil {
		return ""
	}
	var heading *html.Node
	headings.EachWithBreak(func(_ int, candidate *goquery.Selection) bool {
		text, ok := bakelsBSString(candidate.Get(0))
		if ok && text == "Category" {
			heading = candidate.Get(0)
			return false
		}
		return true
	})
	if heading == nil {
		return ""
	}
	for sibling := heading.NextSibling; sibling != nil; sibling = sibling.NextSibling {
		if sibling.Type == html.ElementNode && sibling.Data == "p" {
			return bakelsNodeText(sibling)
		}
	}
	return ""
}

func bakelsDescription(ctx *Context) any {
	if ctx == nil || ctx.DOM == nil {
		return nil
	}
	meta := ctx.DOM.Selection("meta[property='og:title']")
	if meta == nil {
		return nil
	}
	return meta.AttrOr("content", "")
}

func bakelsIngredients(ctx *Context) []string {
	if ctx == nil || ctx.DOM == nil {
		return nil
	}
	div := ctx.DOM.Selection("div#tab-ingredients_1")
	if div == nil {
		return nil
	}
	out := make([]string, 0)
	div.Find("div.row").Each(func(_ int, row *goquery.Selection) {
		row.Find(".text-xs-left").Each(func(_ int, ingredient *goquery.Selection) {
			text := bakelsStrippedText(ingredient.Get(0))
			if text == "Ingredient" || strings.HasPrefix(text, "Group") {
				return
			}
			out = append(out, text)
		})
	})
	return out
}

// bakelsIngredientGroups groups with the upstream text exclusions. The
// :has(:not) filters stand in for soupsieve :-soup-contains exclusions.
func bakelsIngredientGroups(ctx *Context) (any, bool, error) {
	value, handled, err := Grouped(
		ctx,
		".group-label",
		"div#tab-ingredients_1 .text-xs-left:not(:has(.group-label)):not(:has(.sr-only))",
	)
	if err != nil || !handled {
		return value, handled, err
	}
	groups, _ := value.([]grouping.Group)
	if len(groups) == 1 {
		groups[0].Purpose = ""
	}
	return groups, true, nil
}

func bakelsInstructions(ctx *Context) any {
	if ctx == nil || ctx.DOM == nil {
		return nil
	}
	div := ctx.DOM.Selection("div#tab-method_1")
	if div == nil {
		return nil
	}
	if div.Find("p").First().Length() == 0 {
		return nil
	}
	var texts []string
	bakelsCollectTextNodes(div.Get(0), &texts)
	out := make([]string, 0, len(texts))
	for _, text := range texts {
		for line := range strings.SplitSeq(text, "\n") {
			if parts := strings.SplitN(line, ". ", 2); len(parts) == 2 {
				line = parts[1]
			}
			out = append(out, line)
		}
	}
	return strings.Join(out, "\n")
}

// bakelsCollectTextNodes mirrors get_text(separator="\n", strip=True): every
// non-empty stripped text node becomes one line.
func bakelsCollectTextNodes(node *html.Node, out *[]string) {
	if node == nil {
		return
	}
	if node.Type == html.TextNode {
		if text := strings.TrimSpace(node.Data); text != "" {
			*out = append(*out, text)
		}
		return
	}
	for child := node.FirstChild; child != nil; child = child.NextSibling {
		bakelsCollectTextNodes(child, out)
	}
}

func bakelsNodeText(node *html.Node) string {
	if node == nil {
		return ""
	}
	if node.Type == html.TextNode {
		return node.Data
	}
	var b strings.Builder
	for child := node.FirstChild; child != nil; child = child.NextSibling {
		b.WriteString(bakelsNodeText(child))
	}
	return b.String()
}

func bakelsStrippedText(node *html.Node) string {
	if node == nil {
		return ""
	}
	if node.Type == html.TextNode {
		return strings.TrimSpace(node.Data)
	}
	var b strings.Builder
	for child := node.FirstChild; child != nil; child = child.NextSibling {
		b.WriteString(bakelsStrippedText(child))
	}
	return b.String()
}

func bakelsBSString(node *html.Node) (string, bool) {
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
		return bakelsBSString(only)
	}
	return "", false
}
