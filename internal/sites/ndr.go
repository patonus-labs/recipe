package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/grouping"
)

// Ndr ports recipe_scrapers.Ndr for ndr.de.
var ndrScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"author":            ndrAuthor,
		"ingredient_groups": ndrIngredientGroups,
		"instructions":      ndrInstructions,
	},
}

func ndrAuthor(ctx *Context) (any, bool, error) {
	return "NDR", true, nil
}

// ndrIngredientGroups drops the generic "Zutaten:" heading from grouped
// ingredients.
func ndrIngredientGroups(ctx *Context) (any, bool, error) {
	value, handled, err := Grouped(ctx, "h2", ".ingredient")
	if err != nil || !handled {
		return value, handled, err
	}
	groups, ok := value.([]grouping.Group)
	if !ok {
		return value, handled, nil
	}
	for i := range groups {
		if strings.TrimSpace(strings.ToLower(groups[i].Purpose)) == "zutaten:" {
			groups[i].Purpose = ""
		}
	}
	return groups, handled, nil
}

// ndrInstructions collects paragraphs in document order and stops at the
// nutrition heading. Paragraph text nodes are joined with newlines, matching
// BeautifulSoup's get_text(separator="\n", strip=True).
func ndrInstructions(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	parts := []string{}
	elements := ctx.DOM.Selections("p, h2")
	if elements != nil {
		elements.EachWithBreak(func(_ int, element *goquery.Selection) bool {
			if goquery.NodeName(element) == "h2" && strings.Contains(ndrStrippedText(ctx, element), "Nährwerte pro Portion") {
				return false
			}
			if goquery.NodeName(element) == "p" {
				parts = append(parts, ndrNewlineText(ctx, element))
			}
			return true
		})
	}
	return strings.Join(parts, "\n"), true, nil
}

// ndrStrippedText mirrors BeautifulSoup's get_text(strip=True).
func ndrStrippedText(ctx *Context, selection *goquery.Selection) string {
	var b strings.Builder
	for _, value := range ctx.DOM.TextNodes(selection) {
		b.WriteString(strings.TrimSpace(value))
	}
	return b.String()
}

// ndrNewlineText mirrors BeautifulSoup's get_text("\n", strip=True).
func ndrNewlineText(ctx *Context, selection *goquery.Selection) string {
	parts := []string{}
	for _, value := range ctx.DOM.TextNodes(selection) {
		if text := strings.TrimSpace(value); text != "" {
			parts = append(parts, text)
		}
	}
	return strings.Join(parts, "\n")
}
