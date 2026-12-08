package sites

import (
	"regexp"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/normalize"
)

// FarmhouseDelivery ports recipe_scrapers.FarmhouseDelivery for
// recipes.farmhousedelivery.com.
var farmhouseDeliveryScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"image": func(ctx *Context) (any, bool, error) {
			return farmhouseDeliveryImage(ctx), true, nil
		},
		"ingredients": func(ctx *Context) (any, bool, error) {
			return farmhouseDeliveryIngredients(ctx), true, nil
		},
		"instructions": func(ctx *Context) (any, bool, error) {
			return farmhouseDeliveryInstructions(ctx), true, nil
		},
		"title": func(ctx *Context) (any, bool, error) {
			return Text(ctx, "h1.entry-title"), true, nil
		},
		"total_time": func(ctx *Context) (any, bool, error) {
			return nil, true, nil
		},
	},
}

var (
	farmhouseDeliveryIngredientsColon   = regexp.MustCompile(`Ingredients:`)
	farmhouseDeliveryIngredientsMarker  = regexp.MustCompile(`Ingredients`)
	farmhouseDeliveryInstructionsColon  = regexp.MustCompile(`Instructions:`)
	farmhouseDeliveryInstructionsMarker = regexp.MustCompile(`Instructions`)
)

func farmhouseDeliveryImage(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	container := ctx.DOM.Selection("div.entry-content")
	if container == nil {
		return ""
	}
	image := container.Find("img[src]").First()
	if image.Length() == 0 {
		return ""
	}
	src, _ := image.Attr("src")
	return src
}

func farmhouseDeliveryIngredients(ctx *Context) []string {
	if ctx == nil || ctx.DOM == nil {
		return nil
	}

	// Style 1: a paragraph whose string is "Ingredients:" followed by a ul.
	if marker := farmhouseDeliveryFindParagraph(ctx, farmhouseDeliveryIngredientsColon); marker != nil {
		var out []string
		found := false
		marker.NextAll().EachWithBreak(func(_ int, sibling *goquery.Selection) bool {
			if goquery.NodeName(sibling) != "ul" {
				return true
			}
			items := sibling.Find("li")
			out = make([]string, 0, items.Length())
			items.Each(func(_ int, item *goquery.Selection) {
				out = append(out, normalize.String(item.Text()))
			})
			found = true
			return false
		})
		if found {
			return out
		}
	}

	// Style 2: a paragraph whose string is "Ingredients" followed by one
	// paragraph per ingredient, stopping at the "Instructions" heading.
	if marker := farmhouseDeliveryFindParagraph(ctx, farmhouseDeliveryIngredientsMarker); marker != nil {
		out := []string{}
		marker.NextAll().EachWithBreak(func(_ int, sibling *goquery.Selection) bool {
			if goquery.NodeName(sibling) != "p" {
				return true
			}
			if sibling.Text() == "Instructions" {
				return false
			}
			out = append(out, normalize.String(sibling.Text()))
			return true
		})
		return out
	}

	return nil
}

func farmhouseDeliveryInstructions(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	steps := farmhouseDeliveryInstructionsList(ctx)
	if len(steps) == 0 {
		return ""
	}
	return strings.Join(steps, "\n")
}

func farmhouseDeliveryInstructionsList(ctx *Context) []string {
	// Style 1: the first non-empty paragraph after "Instructions:" holds the
	// steps in span elements.
	if marker := farmhouseDeliveryFindParagraph(ctx, farmhouseDeliveryInstructionsColon); marker != nil {
		var out []string
		found := false
		marker.NextAll().EachWithBreak(func(_ int, sibling *goquery.Selection) bool {
			if goquery.NodeName(sibling) != "p" || strings.TrimSpace(sibling.Text()) == "" {
				return true
			}
			spans := sibling.Find("span")
			out = make([]string, 0, spans.Length())
			spans.Each(func(_ int, span *goquery.Selection) {
				out = append(out, normalize.String(span.Text()))
			})
			found = true
			return false
		})
		if found {
			return out
		}
	}

	// Style 2: every non-empty paragraph after "Instructions" is a step.
	if marker := farmhouseDeliveryFindParagraph(ctx, farmhouseDeliveryInstructionsMarker); marker != nil {
		out := []string{}
		marker.NextAll().Each(func(_ int, sibling *goquery.Selection) {
			if goquery.NodeName(sibling) != "p" || strings.TrimSpace(sibling.Text()) == "" {
				return
			}
			out = append(out, normalize.String(sibling.Text()))
		})
		return out
	}

	return nil
}

// farmhouseDeliveryFindParagraph finds the first paragraph whose BeautifulSoup
// .string (single child, recursing through one wrapper tag) matches pattern.
func farmhouseDeliveryFindParagraph(ctx *Context, pattern *regexp.Regexp) *goquery.Selection {
	if ctx == nil || ctx.DOM == nil {
		return nil
	}
	paragraphs := ctx.DOM.Selections("p")
	if paragraphs == nil {
		return nil
	}
	var found *goquery.Selection
	paragraphs.EachWithBreak(func(_ int, paragraph *goquery.Selection) bool {
		text, ok := farmhouseDeliveryString(paragraph)
		if ok && pattern.MatchString(text) {
			found = paragraph
			return false
		}
		return true
	})
	return found
}

// farmhouseDeliveryString mirrors BeautifulSoup's Tag.string property for the
// single-child shapes used by this site's ingredient markers.
func farmhouseDeliveryString(selection *goquery.Selection) (string, bool) {
	if selection == nil || selection.Length() == 0 {
		return "", false
	}
	children := selection.Contents()
	if children.Length() != 1 {
		return "", false
	}
	child := children.First()
	switch goquery.NodeName(child) {
	case "#text":
		return child.Text(), true
	case "#comment":
		return "", false
	default:
		return farmhouseDeliveryString(child)
	}
}
