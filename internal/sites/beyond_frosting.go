package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
)

// BeyondFrosting ports recipe_scrapers.beyondfrosting for beyondfrosting.com.
var beyondFrostingScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": func(ctx *Context) (any, bool, error) {
			return beyondFrostingEquipment(ctx), true, nil
		},
	},
}

// beyondFrostingEquipment ports BeyondFrosting.equipment: read the paragraph
// that follows each tasty-link anchor, skip affiliate-link disclaimers, and
// deduplicate in document order.
func beyondFrostingEquipment(ctx *Context) []string {
	out := []string{}
	if ctx == nil || ctx.DOM == nil {
		return out
	}
	items := ctx.DOM.Selections(".tasty-recipes-equipment .tasty-link-card a.tasty-link")
	if items == nil {
		return out
	}
	seen := map[string]bool{}
	items.Each(func(_ int, item *goquery.Selection) {
		paragraph := beyondFrostingNextParagraph(item)
		if paragraph == nil {
			return
		}
		value := beyondFrostingStrippedText(ctx, paragraph)
		if strings.Contains(strings.ToLower(value), "affiliate link") {
			return
		}
		if seen[value] {
			return
		}
		seen[value] = true
		out = append(out, value)
	})
	return out
}

// beyondFrostingNextParagraph mirrors BeautifulSoup's find_next(name="p"):
// the first paragraph in document order after the anchor, including the
// anchor's own descendants.
func beyondFrostingNextParagraph(anchor *goquery.Selection) *goquery.Selection {
	if paragraph := anchor.Find("p").First(); paragraph.Length() > 0 {
		return paragraph
	}
	for current := anchor; current != nil && current.Length() > 0; current = current.Parent() {
		var found *goquery.Selection
		current.NextAll().EachWithBreak(func(_ int, sibling *goquery.Selection) bool {
			if goquery.NodeName(sibling) == "p" {
				found = sibling
				return false
			}
			if paragraph := sibling.Find("p").First(); paragraph.Length() > 0 {
				found = paragraph
				return false
			}
			return true
		})
		if found != nil {
			return found
		}
	}
	return nil
}

// beyondFrostingStrippedText mirrors BeautifulSoup's get_text(strip=True):
// every descendant text node is trimmed and then concatenated.
func beyondFrostingStrippedText(ctx *Context, selection *goquery.Selection) string {
	var b strings.Builder
	for _, value := range ctx.DOM.TextNodes(selection) {
		b.WriteString(strings.TrimSpace(value))
	}
	return b.String()
}
