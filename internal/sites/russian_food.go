package sites

import (
	"regexp"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/grouping"
)

var russianFoodRowClass = regexp.MustCompile(`ingr_tr_\d+`)

// RussianFood ports recipe_scrapers.RussianFood for russianfood.com.
// Implemented fields: author, host, image, ingredient_groups, ingredients,
// instructions, title
var russianFoodScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"author": func(ctx *Context) (any, bool, error) {
			return russianFoodAuthor(ctx), true, nil
		},
		"image": func(ctx *Context) (any, bool, error) {
			return russianFoodImage(ctx), true, nil
		},
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return russianFoodIngredientGroups(ctx), true, nil
		},
		"ingredients": func(ctx *Context) (any, bool, error) {
			return russianFoodIngredients(ctx), true, nil
		},
		"instructions": func(ctx *Context) (any, bool, error) {
			return russianFoodInstructions(ctx), true, nil
		},
		"title": func(ctx *Context) (any, bool, error) {
			return russianFoodTitle(ctx), true, nil
		},
	},
}

func russianFoodAuthor(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return "RussianFood"
	}
	author := ctx.DOM.Selection(".sub_info .user_date a")
	if author == nil {
		return "RussianFood"
	}
	return russianFoodSpacedText(author)
}

func russianFoodTitle(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	return strings.TrimSpace(russianFoodRawText(ctx.DOM.Selection("h1")))
}

func russianFoodIngredients(ctx *Context) []string {
	out := []string{}
	for _, text := range russianFoodRows(ctx) {
		if text == "" || text == "*" || strings.HasSuffix(text, ":") {
			continue
		}
		out = append(out, text)
	}
	return out
}

func russianFoodIngredientGroups(ctx *Context) []grouping.Group {
	groups := []grouping.Group{}
	ingredients := []string{}
	purpose := ""
	flush := func() {
		if len(ingredients) == 0 {
			return
		}
		groups = append(groups, grouping.Group{
			Ingredients: append([]string(nil), ingredients...),
			Purpose:     purpose,
		})
		ingredients = nil
	}
	for _, text := range russianFoodRows(ctx) {
		if text == "" || text == "*" {
			continue
		}
		if strings.HasSuffix(text, ":") {
			flush()
			purpose = strings.TrimRight(text, ":")
			continue
		}
		ingredients = append(ingredients, text)
	}
	flush()
	return groups
}

func russianFoodInstructions(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	out := []string{}
	ctx.DOM.Selections("div.step_n").Each(func(_ int, step *goquery.Selection) {
		paragraph := step.Find("p").First()
		if paragraph.Length() == 0 {
			return
		}
		if text := russianFoodStrippedText(paragraph); text != "" {
			out = append(out, text)
		}
	})
	return strings.Join(out, "\n")
}

func russianFoodImage(ctx *Context) any {
	if ctx == nil || ctx.DOM == nil {
		return nil
	}
	image := ctx.DOM.Selection(`meta[property="og:image"]`)
	if image == nil {
		return nil
	}
	content, ok := image.Attr("content")
	if !ok {
		return nil
	}
	return content
}

// russianFoodRows returns the text of every ingredient row, including group
// headings, in document order.
func russianFoodRows(ctx *Context) []string {
	if ctx == nil || ctx.DOM == nil {
		return nil
	}
	table := ctx.DOM.Selection("table.ingr")
	if table == nil {
		return nil
	}
	var rows []string
	table.Find("tr").Each(func(_ int, row *goquery.Selection) {
		class, _ := row.Attr("class")
		if !russianFoodRowClass.MatchString(class) {
			return
		}
		rows = append(rows, russianFoodSpacedText(row))
	})
	return rows
}

// russianFoodSpacedText mirrors BeautifulSoup's get_text(" ", strip=True).
func russianFoodSpacedText(selection *goquery.Selection) string {
	var parts []string
	russianFoodWalkText(selection, func(text string) {
		if text = strings.TrimSpace(text); text != "" {
			parts = append(parts, text)
		}
	})
	return strings.Join(parts, " ")
}

// russianFoodStrippedText mirrors BeautifulSoup's get_text(strip=True).
func russianFoodStrippedText(selection *goquery.Selection) string {
	var b strings.Builder
	russianFoodWalkText(selection, func(text string) {
		b.WriteString(strings.TrimSpace(text))
	})
	return b.String()
}

func russianFoodRawText(selection *goquery.Selection) string {
	var b strings.Builder
	russianFoodWalkText(selection, func(text string) {
		b.WriteString(text)
	})
	return b.String()
}

func russianFoodWalkText(selection *goquery.Selection, visit func(string)) {
	if selection == nil {
		return
	}
	selection.Contents().Each(func(_ int, child *goquery.Selection) {
		switch goquery.NodeName(child) {
		case "#text":
			visit(child.Text())
		case "#comment", "script", "style", "template":
			return
		default:
			russianFoodWalkText(child, visit)
		}
	})
}
