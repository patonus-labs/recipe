package sites

import (
	"regexp"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/grouping"
)

// TwentyFourKitchen ports recipe_scrapers.TwentyFourKitchen for 24kitchen.nl.
var twentyFourKitchenScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredient_groups": twentyFourKitchenIngredientGroups,
		"instructions":      twentyFourKitchenInstructions,
	},
}

var twentyFourKitchenStepRegex = regexp.MustCompile(`^Stap\s*[0-9]+:?`)

// twentyFourKitchenIngredientGroups clears a lone group purpose when it is the
// recipe title.
func twentyFourKitchenIngredientGroups(ctx *Context) (any, bool, error) {
	value, handled, err := Grouped(ctx, ".ingredient-list-title", ".recipe-ingredient")
	if err != nil || !handled {
		return value, handled, err
	}
	groups, ok := value.([]grouping.Group)
	if !ok || len(groups) != 1 || strings.TrimSpace(groups[0].Purpose) == "" {
		return value, handled, nil
	}
	if ctx == nil || ctx.Schema == nil {
		return groups, handled, nil
	}
	title, titleErr := ctx.Schema.Title()
	if titleErr != nil {
		return groups, handled, nil //nolint:nilerr // keep the extracted groups
	}
	if strings.TrimSpace(groups[0].Purpose) == title {
		groups[0].Purpose = ""
	}
	return groups, handled, nil
}

// twentyFourKitchenInstructions merges the two instruction layouts present on
// the site and strips "Stap N:" prefixes from the paragraph layout.
func twentyFourKitchenInstructions(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	instructions := []string{}
	seen := map[string]bool{}
	add := func(text string) {
		text = strings.TrimSpace(text)
		if text == "" || seen[text] {
			return
		}
		seen[text] = true
		instructions = append(instructions, text)
	}
	steps := ctx.DOM.Selections(".preparation-step .field--name-field-text")
	if steps != nil {
		steps.Each(func(_ int, step *goquery.Selection) {
			text := twentyFourKitchenStrippedText(ctx, step)
			if !strings.HasPrefix(strings.ToLower(text), "stap:") {
				add(text)
			}
		})
	}
	paragraphs := ctx.DOM.Selections(".preparation-text p")
	if paragraphs != nil {
		paragraphs.Each(func(_ int, paragraph *goquery.Selection) {
			text := twentyFourKitchenStrippedText(ctx, paragraph)
			cleaned := strings.TrimSpace(twentyFourKitchenStepRegex.ReplaceAllString(text, ""))
			add(cleaned)
		})
	}
	return strings.Join(instructions, "\n"), true, nil
}

// twentyFourKitchenStrippedText mirrors BeautifulSoup's get_text(strip=True).
func twentyFourKitchenStrippedText(ctx *Context, selection *goquery.Selection) string {
	var b strings.Builder
	for _, value := range ctx.DOM.TextNodes(selection) {
		b.WriteString(strings.TrimSpace(value))
	}
	return b.String()
}
