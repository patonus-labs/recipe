package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/normalize"
)

// PotatoRolls ports recipe_scrapers.PotatoRolls for potatorolls.com.
// Implemented fields: author, host, ingredient_groups, ingredients, instructions, language, yields
var potatoRollsScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"author": func(ctx *Context) (any, bool, error) {
			return "Martin's Famous Potato Rolls and Bread", true, nil
		},
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return Grouped(
				ctx,
				"div.ingredient > div > p > strong > em",
				"div.ingredient > div > p:not(:has(strong))",
			)
		},
		"ingredients": func(ctx *Context) (any, bool, error) {
			return potatoRollsIngredients(ctx), true, nil
		},
		"instructions": func(ctx *Context) (any, bool, error) {
			return strings.Join(Texts(ctx, `div[itemprop="recipeInstructions"] p`), "\n"), true, nil
		},
		"language": func(ctx *Context) (any, bool, error) {
			return "en-US", true, nil
		},
		"yields": potatoRollsYields,
	},
}

func potatoRollsIngredients(ctx *Context) []string {
	ingredients := []string{}
	if ctx == nil || ctx.DOM == nil {
		return ingredients
	}
	paragraphs := ctx.DOM.Selections(`div[itemprop="ingredients recipeIngredient"] .ingredient p`)
	if paragraphs == nil {
		return ingredients
	}
	paragraphs.Each(func(_ int, paragraph *goquery.Selection) {
		if paragraph.Find("strong").Length() > 0 {
			return
		}
		ingredients = append(ingredients, normalize.String(paragraph.Text()))
	})
	return ingredients
}

// potatoRollsYields finds the paragraph whose own text starts with "Serves:"
// and feeds the value after the colon through get_yields.
func potatoRollsYields(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, true, nil
	}
	paragraphs := ctx.DOM.Selections("p")
	if paragraphs == nil {
		return nil, true, nil
	}
	var serves string
	paragraphs.EachWithBreak(func(_ int, paragraph *goquery.Selection) bool {
		text := paragraph.Text()
		if !strings.HasPrefix(text, "Serves:") {
			return true
		}
		parts := strings.Split(text, ":")
		serves = strings.TrimSpace(parts[len(parts)-1])
		return false
	})
	if serves == "" {
		return nil, true, nil
	}
	value, err := normalize.Yields(serves)
	if err != nil {
		return nil, true, nil //nolint:nilerr // unavailable when parsing fails
	}
	return value, true, nil
}
