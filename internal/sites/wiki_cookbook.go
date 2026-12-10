package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
	"golang.org/x/net/html"

	"github.com/patonus-labs/recipe/internal/normalize"
)

// wikiCookbookScraper ports recipe_scrapers.WikiCookbook for en.wikibooks.org.
var wikiCookbookScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"description": func(ctx *Context) (any, bool, error) {
			return wikiCookbookDescription(ctx), true, nil
		},
		"image": func(ctx *Context) (any, bool, error) {
			return wikiCookbookImage(ctx), true, nil
		},
		"ingredients": func(ctx *Context) (any, bool, error) {
			return wikiCookbookList(ctx, "Ingredients", "ul"), true, nil
		},
		"instructions": func(ctx *Context) (any, bool, error) {
			return strings.Join(wikiCookbookList(ctx, "Procedure", "ol"), "\n"), true, nil
		},
		"site_name": func(ctx *Context) (any, bool, error) {
			return "Wikibooks", true, nil
		},
		"title": func(ctx *Context) (any, bool, error) {
			return wikiCookbookTitle(ctx), true, nil
		},
		"total_time": func(ctx *Context) (any, bool, error) {
			return wikiCookbookMinutes(ctx, "Time")
		},
		"yields": func(ctx *Context) (any, bool, error) {
			return wikiCookbookYields(ctx, "Servings")
		},
	},
}

func wikiCookbookTitle(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	return strings.ReplaceAll(ctx.DOM.Text("h1#firstHeading"), "Cookbook:", "")
}

// wikiCookbookDescription collects the intro paragraphs of the parser output
// until the table of contents or the next section.
func wikiCookbookDescription(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	root := ctx.DOM.Selection(".mw-parser-output")
	if root == nil {
		return ""
	}
	paragraphs := []string{}
	root.Contents().EachWithBreak(func(_ int, child *goquery.Selection) bool {
		if child.Length() == 0 || child.Nodes[0].Type != html.ElementNode {
			return true
		}
		name := goquery.NodeName(child)
		if strings.TrimSpace(child.Text()) != "" && name == "p" && child.Find("span#displaytitle").Length() == 0 {
			paragraphs = append(paragraphs, normalize.String(child.Text()))
		}
		id, _ := child.Attr("id")
		if id == "toc" || name == "h2" {
			return false
		}
		return true
	})
	return strings.Join(paragraphs, "\n\n")
}

func wikiCookbookImage(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	anchor := ctx.DOM.Selection("a.mw-file-description")
	if anchor == nil {
		return ""
	}
	image := anchor.Find("img[src]").First()
	if image.Length() == 0 {
		return ""
	}
	src, _ := image.Attr("src")
	return src
}

// wikiCookbookList returns the normalized list items of the first tag of the
// given name that follows the section heading.
func wikiCookbookList(ctx *Context, headingID, tag string) []string {
	out := []string{}
	if ctx == nil || ctx.DOM == nil {
		return out
	}
	heading := ctx.DOM.Selection("h2#" + headingID)
	if heading == nil {
		return out
	}
	list := wikiCookbookNextTag(ctx, heading, tag)
	if list == nil {
		return out
	}
	list.Find("li").Each(func(_ int, item *goquery.Selection) {
		out = append(out, normalize.String(item.Text()))
	})
	return out
}

// wikiCookbookNextTag mirrors BeautifulSoup's find_next: the first element
// with the given name after start in document order.
func wikiCookbookNextTag(ctx *Context, start *goquery.Selection, tag string) *goquery.Selection {
	if ctx == nil || ctx.DOM == nil || start == nil || start.Length() == 0 {
		return nil
	}
	startNode := start.Nodes[0]
	seen := false
	var found *goquery.Selection
	ctx.DOM.Selections("*").EachWithBreak(func(_ int, item *goquery.Selection) bool {
		if item.Nodes[0] == startNode {
			seen = true
			return true
		}
		if seen && goquery.NodeName(item) == tag {
			found = item
			return false
		}
		return true
	})
	return found
}

// wikiCookbookCell returns the next td sibling of the th whose only text is
// label, matching BeautifulSoup's find("th", string=...).
func wikiCookbookCell(ctx *Context, label string) *goquery.Selection {
	if ctx == nil || ctx.DOM == nil {
		return nil
	}
	var cell *goquery.Selection
	ctx.DOM.Selections("th").EachWithBreak(func(_ int, th *goquery.Selection) bool {
		if th.Length() == 0 || th.Nodes[0].Type != html.ElementNode {
			return true
		}
		onlyText := true
		var text strings.Builder
		for child := th.Nodes[0].FirstChild; child != nil; child = child.NextSibling {
			switch child.Type {
			case html.TextNode:
				text.WriteString(child.Data)
			case html.CommentNode:
			default:
				onlyText = false
			}
		}
		if !onlyText || text.String() != label {
			return true
		}
		cell = th.NextAllFiltered("td").First()
		return false
	})
	if cell == nil || cell.Length() == 0 {
		return nil
	}
	return cell
}

func wikiCookbookMinutes(ctx *Context, label string) (any, bool, error) {
	cell := wikiCookbookCell(ctx, label)
	if cell == nil {
		return nil, true, nil
	}
	minutes, ok, err := normalize.Minutes(cell.Text())
	if err != nil || !ok {
		return nil, true, nil //nolint:nilerr // upstream raises when no time is parseable
	}
	return minutes, true, nil
}

func wikiCookbookYields(ctx *Context, label string) (any, bool, error) {
	cell := wikiCookbookCell(ctx, label)
	if cell == nil {
		return nil, true, nil
	}
	yields, err := normalize.Yields(cell.Text())
	if err != nil {
		return nil, true, nil //nolint:nilerr // upstream raises when no yield is parseable
	}
	return yields, true, nil
}
