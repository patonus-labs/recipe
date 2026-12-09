package sites

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/grouping"
	"github.com/patonus-labs/recipe/internal/normalize"
)

// Argiro ports recipe_scrapers.Argiro for argiro.gr.
var argiroScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"author": argiroAuthor,
		"category": func(ctx *Context) (any, bool, error) {
			return argiroCategory(ctx), true, nil
		},
		"cook_time": func(ctx *Context) (any, bool, error) {
			return argiroParseTime(ctx, ".item.cooking_time h2.item__title"), true, nil
		},
		"description": func(ctx *Context) (any, bool, error) {
			return Attr(ctx, `meta[name="description"]`, "content"), true, nil
		},
		"equipment": func(ctx *Context) (any, bool, error) {
			return argiroEquipment(ctx), true, nil
		},
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return argiroIngredientGroups(ctx), true, nil
		},
		"ingredients": func(ctx *Context) (any, bool, error) {
			return argiroIngredients(ctx), true, nil
		},
		"instructions": func(ctx *Context) (any, bool, error) {
			return argiroInstructions(ctx), true, nil
		},
		"prep_time": func(ctx *Context) (any, bool, error) {
			return argiroParseTime(ctx, ".item.preparation_time h2.item__title"), true, nil
		},
		"title": func(ctx *Context) (any, bool, error) {
			return argiroTitle(ctx), true, nil
		},
		"total_time": func(ctx *Context) (any, bool, error) {
			return argiroTotalTime(ctx), true, nil
		},
		"yields": argiroYields,
	},
}

var (
	argiroHoursPattern   = regexp.MustCompile(`(\d+)\s*ώρα`)
	argiroMinutesPattern = regexp.MustCompile(`(\d+)\s*λεπτά`)
	argiroPunctuation    = []string{".", ",", ";", "!", "?", ":", "·", "…", "–"}
)

func argiroAuthor(ctx *Context) (any, bool, error) {
	return "Αργυρώ Μπαρμπαρίγου", true, nil
}

func argiroTitle(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	title := ctx.DOM.Selection("h1.single_recipe__title")
	if title == nil {
		return ""
	}
	return argiroStrippedText(ctx, title)
}

// argiroCategory returns each visible tag once, preserving page order.
func argiroCategory(ctx *Context) []string {
	out := []string{}
	if ctx == nil || ctx.DOM == nil {
		return out
	}
	links := ctx.DOM.Selections(".article__tags ul li.tag_item a")
	if links == nil {
		return out
	}
	seen := map[string]bool{}
	links.Each(func(_ int, link *goquery.Selection) {
		text := argiroStrippedText(ctx, link)
		if text == "" || seen[text] {
			return
		}
		seen[text] = true
		out = append(out, text)
	})
	return out
}

// argiroParseTime ports Argiro._parse_time: read an hours word and a minutes
// word from the same element and add them.
func argiroParseTime(ctx *Context, selector string) int {
	if ctx == nil || ctx.DOM == nil {
		return 0
	}
	element := ctx.DOM.Selection(selector)
	if element == nil {
		return 0
	}
	text := argiroStrippedText(ctx, element)
	hours := 0
	if strings.Contains(text, "ώρα") {
		if match := argiroHoursPattern.FindStringSubmatch(text); match != nil {
			hours, _ = strconv.Atoi(match[1])
		}
	}
	minutes := 0
	if strings.Contains(text, "λεπτά") {
		if match := argiroMinutesPattern.FindStringSubmatch(text); match != nil {
			minutes, _ = strconv.Atoi(match[1])
		}
	}
	return hours*60 + minutes
}

// argiroTotalTime sums prep and cook, returning nil unless both are non-zero.
func argiroTotalTime(ctx *Context) any {
	prep := argiroParseTime(ctx, ".item.preparation_time h2.item__title")
	cook := argiroParseTime(ctx, ".item.cooking_time h2.item__title")
	if prep == 0 || cook == 0 {
		return nil
	}
	return prep + cook
}

func argiroEquipment(ctx *Context) []string {
	out := []string{}
	if ctx == nil || ctx.DOM == nil {
		return out
	}
	items := ctx.DOM.Selections(".equipment__item h2.equipment__item__name")
	if items == nil {
		return out
	}
	items.Each(func(_ int, item *goquery.Selection) {
		out = append(out, argiroStrippedText(ctx, item))
	})
	return out
}

func argiroYields(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, true, nil
	}
	element := ctx.DOM.Selection(".item.portions h2.item__title")
	if element == nil {
		return nil, true, nil
	}
	value, err := normalize.Yields(argiroStrippedText(ctx, element))
	if err != nil {
		return nil, true, err
	}
	return value, true, nil
}

func argiroIngredients(ctx *Context) []string {
	out := []string{}
	if ctx == nil || ctx.DOM == nil {
		return out
	}
	containers := ctx.DOM.Selections("div.single_recipe__left_column div.ingredients")
	if containers == nil {
		return out
	}
	containers.Each(func(_ int, container *goquery.Selection) {
		sections := container.Find(".ingredients__container")
		sections.Each(func(_ int, section *goquery.Selection) {
			out = append(out, argiroSectionIngredients(ctx, section)...)
		})
	})
	return out
}

// argiroIngredientGroups pairs each group title with the container at the same
// index, and falls back to untitled non-empty containers when no titles exist.
func argiroIngredientGroups(ctx *Context) []grouping.Group {
	groups := []grouping.Group{}
	if ctx == nil || ctx.DOM == nil {
		return groups
	}
	containers := ctx.DOM.Selections("div.single_recipe__left_column div.ingredients")
	if containers == nil {
		return groups
	}
	containers.Each(func(_ int, container *goquery.Selection) {
		titles := container.Find(".ingredients__title")
		sections := container.Find(".ingredients__container")
		if titles.Length() > 0 {
			for index := 0; index < titles.Length() && index < sections.Length(); index++ {
				groups = append(groups, grouping.Group{
					Ingredients: argiroSectionIngredients(ctx, sections.Eq(index)),
					Purpose:     argiroStrippedText(ctx, titles.Eq(index)),
				})
			}
			return
		}
		if sections.Length() == 0 {
			return
		}
		sections.Each(func(_ int, section *goquery.Selection) {
			ingredients := argiroSectionIngredients(ctx, section)
			if len(ingredients) > 0 {
				groups = append(groups, grouping.Group{Ingredients: ingredients})
			}
		})
	})
	return groups
}

func argiroSectionIngredients(ctx *Context, section *goquery.Selection) []string {
	out := []string{}
	labels := section.Find(".ingredients__item label.ingredient-label")
	labels.Each(func(_ int, label *goquery.Selection) {
		out = append(out, argiroIngredientText(ctx, label))
	})
	return out
}

// argiroIngredientText joins the optional quantity and name, trimmed.
func argiroIngredientText(ctx *Context, label *goquery.Selection) string {
	text := ""
	if quantity := label.Find(".ingredients__quantity").First(); quantity.Length() > 0 {
		text += argiroStrippedText(ctx, quantity) + " "
	}
	if name := label.Find("p").First(); name.Length() > 0 {
		text += argiroStrippedText(ctx, name)
	}
	return strings.TrimSpace(text)
}

func argiroInstructions(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	steps := ctx.DOM.Selections(".single_recipe__method_steps ol li")
	cleaned := []string{}
	if steps == nil {
		return ""
	}
	steps.Each(func(_ int, step *goquery.Selection) {
		text := argiroSpacedText(ctx, step)
		text = strings.ReplaceAll(text, "  ", " ")
		for _, punctuation := range argiroPunctuation {
			text = strings.ReplaceAll(text, " "+punctuation, punctuation)
		}
		cleaned = append(cleaned, text)
	})
	return strings.Join(cleaned, "\n")
}

// argiroStrippedText mirrors BeautifulSoup's get_text(strip=True): every
// descendant text node is trimmed and concatenated without a separator.
func argiroStrippedText(ctx *Context, selection *goquery.Selection) string {
	var builder strings.Builder
	for _, value := range ctx.DOM.TextNodes(selection) {
		builder.WriteString(strings.TrimSpace(value))
	}
	return builder.String()
}

// argiroSpacedText mirrors BeautifulSoup's get_text(" ", strip=True): every
// trimmed non-empty text node is joined with one space.
func argiroSpacedText(ctx *Context, selection *goquery.Selection) string {
	parts := []string{}
	for _, value := range ctx.DOM.TextNodes(selection) {
		if text := strings.TrimSpace(value); text != "" {
			parts = append(parts, text)
		}
	}
	return strings.Join(parts, " ")
}
