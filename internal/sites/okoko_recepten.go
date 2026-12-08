package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/grouping"
)

// OkokoRecepten ports recipe_scrapers.OkokoRecepten for okokorecepten.nl.
var okokoReceptenScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredient_groups": okokoReceptenIngredientGroups,
		"instructions":      okokoReceptenInstructions,
	},
}

func okokoReceptenInstructions(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	instructions := []string{}
	if heading := okokoReceptenFindHeading(ctx, "Voorbereiden"); heading != nil {
		instructions = append(instructions, okokoReceptenSectionParagraphs(ctx, heading)...)
	}
	if heading := okokoReceptenFindHeading(ctx, "Bereiden"); heading != nil {
		instructions = append(instructions, okokoReceptenSectionParagraphs(ctx, heading)...)
	}
	return strings.Join(instructions, "\n"), true, nil
}

// okokoReceptenIngredientGroups walks the ingredient section's sibling lists,
// starting a new group at every li.tussenkop marker.
func okokoReceptenIngredientGroups(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	heading := okokoReceptenFindHeading(ctx, "Ingrediënten")
	if heading == nil {
		return nil, true, nil
	}

	groups := []grouping.Group{}
	current := grouping.Group{}
	heading.NextAll().EachWithBreak(func(_ int, sibling *goquery.Selection) bool {
		switch goquery.NodeName(sibling) {
		case "h2":
			return false
		case "ul":
			items := sibling.Find("li")
			if items == nil {
				return true
			}
			items.Each(func(_ int, item *goquery.Selection) {
				if item.HasClass("tussenkop") {
					if len(current.Ingredients) > 0 {
						groups = append(groups, current)
						current = grouping.Group{Purpose: okokoReceptenStrippedText(ctx, item)}
					}
					return
				}
				current.Ingredients = append(current.Ingredients, okokoReceptenStrippedText(ctx, item))
			})
		}
		return true
	})
	if len(current.Ingredients) > 0 {
		groups = append(groups, current)
	}
	return groups, true, nil
}

// okokoReceptenFindHeading returns the first h2 whose text contains needle,
// mirroring BeautifulSoup's string= search.
func okokoReceptenFindHeading(ctx *Context, needle string) *goquery.Selection {
	headings := ctx.DOM.Selections("h2")
	if headings == nil {
		return nil
	}
	var found *goquery.Selection
	headings.EachWithBreak(func(_ int, heading *goquery.Selection) bool {
		if strings.Contains(okokoReceptenStrippedText(ctx, heading), needle) {
			found = heading
			return false
		}
		return true
	})
	return found
}

// okokoReceptenSectionParagraphs returns the paragraphs after a heading until
// the next h2.
func okokoReceptenSectionParagraphs(ctx *Context, heading *goquery.Selection) []string {
	out := []string{}
	heading.NextAll().EachWithBreak(func(_ int, sibling *goquery.Selection) bool {
		switch goquery.NodeName(sibling) {
		case "h2":
			return false
		case "p":
			out = append(out, okokoReceptenStrippedText(ctx, sibling))
		}
		return true
	})
	return out
}

// okokoReceptenStrippedText mirrors BeautifulSoup's get_text(strip=True).
func okokoReceptenStrippedText(ctx *Context, selection *goquery.Selection) string {
	var b strings.Builder
	for _, value := range ctx.DOM.TextNodes(selection) {
		b.WriteString(strings.TrimSpace(value))
	}
	return b.String()
}
