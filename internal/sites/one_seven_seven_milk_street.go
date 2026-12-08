package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/normalize"
)

// OneSevenSevenMilkStreet ports recipe_scrapers.OneSevenSevenMilkStreet for
// 177milkstreet.com.
var oneSevenSevenMilkStreetScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"author": oneSevenSevenMilkStreetAuthor,
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return Grouped(
				ctx,
				"li[class*=ingredientSectionHeadingItemContainer] span[class*=LineHeading_title]",
				"ul[class*=ItemLabelList_list] li:has(p)",
			)
		},
		"ingredients": func(ctx *Context) (any, bool, error) {
			return oneSevenSevenMilkStreetIngredients(ctx), true, nil
		},
		"instructions": func(ctx *Context) (any, bool, error) {
			return oneSevenSevenMilkStreetInstructions(ctx), true, nil
		},
		"prep_time": func(ctx *Context) (any, bool, error) {
			return oneSevenSevenMilkStreetMinutes(ctx, "active time", "Active time plus cooling")
		},
		"title": func(ctx *Context) (any, bool, error) {
			if ctx == nil || ctx.DOM == nil {
				return nil, true, nil
			}
			title := ctx.DOM.Selection("h1.RecipeHeader_title__omDuT")
			if title == nil {
				return nil, true, nil
			}
			return oneSevenSevenMilkStreetStrippedText(title), true, nil
		},
		"total_time": func(ctx *Context) (any, bool, error) {
			return oneSevenSevenMilkStreetMinutes(ctx, "cook time", "Cook Time")
		},
		"yields": oneSevenSevenMilkStreetYields,
	},
}

func oneSevenSevenMilkStreetAuthor(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, true, nil
	}
	author := ctx.DOM.Selection("span[data-authors-text]")
	if author == nil {
		return nil, true, nil
	}
	link := author.Find("a").First()
	if link.Length() == 0 {
		return nil, true, nil
	}
	return oneSevenSevenMilkStreetStrippedText(link), true, nil
}

func oneSevenSevenMilkStreetIngredients(ctx *Context) []string {
	out := []string{}
	if ctx == nil || ctx.DOM == nil {
		return out
	}
	section := ctx.DOM.Selection(`div[class*="sidebarContent"]`)
	if section == nil {
		return out
	}
	section.Find("ul li").Each(func(_ int, item *goquery.Selection) {
		if item.Find("span").Length() > 0 &&
			strings.Contains(strings.ToLower(oneSevenSevenMilkStreetAttr(item, "class")), "lineheading") {
			return
		}
		if item.Find("p").Length() == 0 {
			return
		}
		text := oneSevenSevenMilkStreetSpacedText(item)
		lower := strings.ToLower(text)
		if text == "" ||
			strings.HasPrefix(lower, "story") ||
			strings.HasPrefix(lower, "radio episode") ||
			strings.HasPrefix(lower, "tv episode") {
			return
		}
		out = append(out, text)
	})
	return out
}

func oneSevenSevenMilkStreetInstructions(ctx *Context) any {
	if ctx == nil || ctx.DOM == nil {
		return nil
	}
	container := ctx.DOM.Selection(`div[class*="instructions"]`)
	if container == nil {
		return nil
	}
	lines := []string{}
	seen := map[string]bool{}
	container.Find("div").Each(func(_ int, step *goquery.Selection) {
		paragraph := step.Find("p").First()
		if paragraph.Length() == 0 {
			return
		}
		text := oneSevenSevenMilkStreetStrippedText(paragraph)
		if text == "" || seen[text] {
			return
		}
		seen[text] = true
		lines = append(lines, text)
	})
	return strings.Join(lines, "\n")
}

func oneSevenSevenMilkStreetYields(ctx *Context) (any, bool, error) {
	text, ok := oneSevenSevenMilkStreetFindLiByText(ctx, "makes", "Makes")
	if !ok {
		return nil, true, nil
	}
	yields, err := normalize.Yields(text)
	if err != nil {
		return nil, true, err
	}
	return yields, true, nil
}

func oneSevenSevenMilkStreetMinutes(ctx *Context, search, split string) (any, bool, error) {
	text, ok := oneSevenSevenMilkStreetFindLiByText(ctx, search, split)
	if !ok {
		return nil, true, nil
	}
	minutes, parsed, err := normalize.Minutes(text)
	if err != nil {
		return nil, true, err
	}
	if !parsed {
		return nil, true, nil
	}
	return minutes, true, nil
}

// oneSevenSevenMilkStreetFindLiByText mirrors _find_li_by_text: the first li
// whose stripped text contains search, lowercased, split on the original text.
func oneSevenSevenMilkStreetFindLiByText(ctx *Context, search, split string) (string, bool) {
	if ctx == nil || ctx.DOM == nil {
		return "", false
	}
	result := ""
	found := false
	ctx.DOM.Selections("li").EachWithBreak(func(_ int, item *goquery.Selection) bool {
		text := oneSevenSevenMilkStreetStrippedText(item)
		if !strings.Contains(strings.ToLower(text), search) {
			return true
		}
		parts := strings.Split(text, split)
		result = strings.TrimSpace(parts[len(parts)-1])
		found = true
		return false
	})
	return result, found
}

func oneSevenSevenMilkStreetAttr(selection *goquery.Selection, name string) string {
	if selection == nil {
		return ""
	}
	value, _ := selection.Attr(name)
	return value
}

// oneSevenSevenMilkStreetStrippedText mirrors BeautifulSoup's
// get_text(strip=True): text nodes are stripped and concatenated without a
// separator.
func oneSevenSevenMilkStreetStrippedText(selection *goquery.Selection) string {
	var b strings.Builder
	if selection == nil {
		return ""
	}
	selection.Contents().Each(func(_ int, child *goquery.Selection) {
		if goquery.NodeName(child) == "#text" {
			b.WriteString(strings.TrimSpace(child.Text()))
			return
		}
		b.WriteString(oneSevenSevenMilkStreetStrippedText(child))
	})
	return b.String()
}

// oneSevenSevenMilkStreetSpacedText mirrors BeautifulSoup's
// get_text(separator=" ", strip=True).
func oneSevenSevenMilkStreetSpacedText(selection *goquery.Selection) string {
	parts := []string{}
	for _, node := range oneSevenSevenMilkStreetTextNodes(selection) {
		node = strings.TrimSpace(node)
		if node != "" {
			parts = append(parts, node)
		}
	}
	return strings.Join(parts, " ")
}

func oneSevenSevenMilkStreetTextNodes(selection *goquery.Selection) []string {
	out := []string{}
	if selection == nil {
		return out
	}
	selection.Contents().Each(func(_ int, child *goquery.Selection) {
		if goquery.NodeName(child) == "#text" {
			out = append(out, child.Text())
			return
		}
		out = append(out, oneSevenSevenMilkStreetTextNodes(child)...)
	})
	return out
}
