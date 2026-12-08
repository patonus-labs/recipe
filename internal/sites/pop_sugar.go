package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
	"golang.org/x/net/html"

	"github.com/patonus-labs/recipe/internal/normalize"
)

// PopSugar ports recipe_scrapers.PopSugar for popsugar.com.
var popSugarScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"title":        popSugarTitle,
		"total_time":   popSugarTotalTime,
		"yields":       popSugarYields,
		"image":        popSugarImage,
		"ingredients":  popSugarIngredients,
		"instructions": popSugarInstructions,
	},
}

func popSugarCard(ctx *Context) *goquery.Selection {
	if ctx == nil || ctx.DOM == nil {
		return nil
	}
	return ctx.DOM.Selection("div.recipe-card")
}

func popSugarTitle(ctx *Context) (any, bool, error) {
	card := popSugarCard(ctx)
	if card == nil {
		return nil, true, nil
	}
	return normalize.String(card.Find("h2.recipe-title").First().Text()), true, nil
}

func popSugarTotalTime(ctx *Context) (any, bool, error) {
	card := popSugarCard(ctx)
	if card == nil {
		return nil, true, nil
	}
	anchor := popSugarTextAnchor(card, "Total Time")
	if anchor == nil {
		return nil, true, nil
	}
	value := popSugarNextTag(ctx, anchor, "dd")
	if value == nil {
		return nil, true, nil
	}
	minutes, ok, err := normalize.Minutes(value.Text())
	if err != nil || !ok {
		return nil, true, nil //nolint:nilerr // unavailable when parsing fails
	}
	return minutes, true, nil
}

func popSugarYields(ctx *Context) (any, bool, error) {
	card := popSugarCard(ctx)
	if card == nil {
		return nil, true, nil
	}
	anchor := popSugarTextAnchor(card, "Yield")
	if anchor == nil {
		return nil, true, nil
	}
	value := popSugarNextTag(ctx, anchor, "dd")
	if value == nil {
		return nil, true, nil
	}
	yields, err := normalize.Yields(value.Text())
	if err != nil {
		return nil, true, nil //nolint:nilerr // unavailable when parsing fails
	}
	return yields, true, nil
}

func popSugarImage(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, true, nil
	}
	article := ctx.DOM.Selection("article")
	if article == nil {
		return nil, true, nil
	}
	image, ok := article.Attr("data-share-image")
	if !ok {
		return nil, true, nil
	}
	return image, true, nil
}

func popSugarIngredients(ctx *Context) (any, bool, error) {
	card := popSugarCard(ctx)
	if card == nil {
		return []string{}, true, nil
	}
	heading := popSugarHeading(card, "Ingredients")
	if heading == nil || heading.Parent().Length() == 0 {
		return []string{}, true, nil
	}
	container := heading.Parent()
	out := []string{}
	skipNext := false
	container.Find("li").Each(func(_ int, entry *goquery.Selection) {
		entry.Contents().Each(func(_ int, item *goquery.Selection) {
			if skipNext {
				skipNext = false
				return
			}
			name := goquery.NodeName(item)
			if name != "#text" {
				skipNext = name == "b"
				return
			}
			out = append(out, normalize.String(item.Text()))
		})
	})
	return out, true, nil
}

func popSugarInstructions(ctx *Context) (any, bool, error) {
	card := popSugarCard(ctx)
	if card == nil {
		return "", true, nil
	}
	heading := popSugarHeading(card, "Directions")
	if heading == nil || heading.Parent().Length() == 0 {
		return "", true, nil
	}
	lines := []string{}
	heading.Parent().Find("li").Each(func(_ int, entry *goquery.Selection) {
		lines = append(lines, entry.Text())
	})
	return strings.Join(lines, "\n"), true, nil
}

// popSugarHeading finds the first heading whose text equals label.
func popSugarHeading(scope *goquery.Selection, label string) *goquery.Selection {
	if scope == nil {
		return nil
	}
	var heading *goquery.Selection
	scope.Find("h3").EachWithBreak(func(_ int, candidate *goquery.Selection) bool {
		if candidate.Text() == label {
			heading = candidate
			return false
		}
		return true
	})
	return heading
}

// popSugarTextAnchor finds the first element with a direct text node equal to
// text, mirroring BeautifulSoup's find(string=...).parent.
func popSugarTextAnchor(scope *goquery.Selection, text string) *goquery.Selection {
	if scope == nil {
		return nil
	}
	var anchor *goquery.Selection
	scope.Find("*").EachWithBreak(func(_ int, candidate *goquery.Selection) bool {
		if candidate.Length() == 0 || candidate.Nodes[0].Type != html.ElementNode {
			return true
		}
		for child := candidate.Nodes[0].FirstChild; child != nil; child = child.NextSibling {
			if child.Type == html.TextNode && child.Data == text {
				anchor = candidate
				return false
			}
		}
		return true
	})
	return anchor
}

// popSugarNextTag returns the first element named tag after start in document
// order, matching BeautifulSoup's find_next behavior.
func popSugarNextTag(ctx *Context, start *goquery.Selection, tag string) *goquery.Selection {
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
