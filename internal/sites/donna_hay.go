package sites

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/grouping"
	"github.com/patonus-labs/recipe/internal/normalize"
)

var donnaHayServesPattern = regexp.MustCompile(`Serves ([0-9]+)`)

// DonnaHay ports recipe_scrapers.DonnaHay for donnahay.com.au.
var donnaHayScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"author": func(*Context) (any, bool, error) {
			return "Donna Hay", true, nil
		},
		"image": func(ctx *Context) (any, bool, error) {
			if ctx == nil || ctx.DOM == nil {
				return nil, true, nil
			}
			frame := ctx.DOM.Selection("div.image-frame.recipes")
			if frame == nil {
				return nil, true, nil
			}
			image := frame.Find("img").First()
			if image.Length() == 0 {
				return nil, true, nil
			}
			src, _ := image.Attr("src")
			return src, true, nil
		},
		"ingredient_groups": donnaHayIngredientGroups,
		"ingredients": func(ctx *Context) (any, bool, error) {
			return donnaHayIngredients(ctx), true, nil
		},
		"instructions": func(ctx *Context) (any, bool, error) {
			return donnaHayInstructions(ctx), true, nil
		},
		"keywords": func(ctx *Context) (any, bool, error) {
			return donnaHayKeywords(ctx), true, nil
		},
		"site_name": func(*Context) (any, bool, error) {
			return "Donna Hay", true, nil
		},
		"title": func(ctx *Context) (any, bool, error) {
			if ctx == nil || ctx.DOM == nil {
				return nil, true, nil
			}
			title := ctx.DOM.Text("title")
			if title == "" {
				return nil, true, nil
			}
			return strings.TrimSpace(strings.Split(title, "|")[0]), true, nil
		},
		"total_time": func(*Context) (any, bool, error) {
			return nil, true, nil
		},
		"yields": func(ctx *Context) (any, bool, error) {
			return donnaHayYields(ctx), true, nil
		},
	},
}

func donnaHayMethod(ctx *Context) *goquery.Selection {
	if ctx == nil || ctx.DOM == nil {
		return nil
	}
	return ctx.DOM.Selection("div.col-sm-6.method")
}

func donnaHayIngredients(ctx *Context) []string {
	ingredients := []string{}
	if ctx == nil || ctx.DOM == nil {
		return ingredients
	}
	container := ctx.DOM.Selection("div.ingredients")
	if container == nil {
		return ingredients
	}
	container.Find("li").Each(func(_ int, item *goquery.Selection) {
		ingredients = append(ingredients, normalize.String(item.Text()))
	})
	return ingredients
}

func donnaHayIngredientGroups(ctx *Context) (any, bool, error) {
	groups := []grouping.Group{}
	if ctx == nil || ctx.DOM == nil {
		return groups, true, nil
	}
	container := ctx.DOM.Selection("div.ingredients")
	if container == nil {
		return groups, true, nil
	}
	lists := container.Find("ul")
	names := container.Find("p")
	lists.Each(func(index int, list *goquery.Selection) {
		items := []string{}
		list.Contents().Each(func(_ int, child *goquery.Selection) {
			items = append(items, normalize.String(child.Text()))
		})
		purpose := ""
		if len(groups) != 0 && index-1 >= 0 && index-1 < names.Length() {
			purpose = normalize.String(names.Eq(index - 1).Text())
		}
		groups = append(groups, grouping.Group{
			Ingredients: items,
			Purpose:     purpose,
		})
	})
	return groups, true, nil
}

func donnaHayInstructions(ctx *Context) any {
	method := donnaHayMethod(ctx)
	if method == nil {
		return nil
	}
	instructions := []string{}
	method.Find("li").Each(func(_ int, item *goquery.Selection) {
		text := normalize.String(donnaHayStrippedText(item))
		if strings.Contains(text, "Serves") {
			if index := strings.Index(text, "Serves"); index >= 0 {
				text = strings.TrimSpace(text[:index])
			}
		}
		instructions = append(instructions, text)
	})
	return strings.Join(instructions, "\n")
}

// donnaHayStrippedText mirrors BeautifulSoup's
// get_text(separator=" ", strip=True).
func donnaHayStrippedText(selection *goquery.Selection) string {
	parts := []string{}
	var walk func(*goquery.Selection)
	walk = func(current *goquery.Selection) {
		current.Contents().Each(func(_ int, child *goquery.Selection) {
			switch goquery.NodeName(child) {
			case "#text":
				text := strings.TrimSpace(child.Text())
				if text != "" {
					parts = append(parts, text)
				}
			case "#comment", "script", "style", "template":
				return
			default:
				walk(child)
			}
		})
	}
	if selection != nil {
		walk(selection)
	}
	return strings.Join(parts, " ")
}

func donnaHayKeywords(ctx *Context) []string {
	keywords := []string{}
	if ctx == nil || ctx.DOM == nil {
		return keywords
	}
	container := ctx.DOM.Selection("div.section.text-left")
	if container == nil {
		return keywords
	}
	container.Find("a").Each(func(_ int, tag *goquery.Selection) {
		keywords = append(keywords, tag.Text())
	})
	return keywords
}

func donnaHayYields(ctx *Context) any {
	method := donnaHayMethod(ctx)
	if method == nil {
		return nil
	}
	items := method.Find("li")
	if items.Length() == 0 {
		return nil
	}
	last := items.Last()
	text := ""
	if bold := last.Find("b"); bold.Length() > 0 {
		text = bold.First().Text()
	} else {
		for _, sentence := range strings.Split(last.Text(), ".") {
			if strings.Contains(sentence, "Serves") {
				text = sentence
				break
			}
		}
	}
	match := donnaHayServesPattern.FindStringSubmatch(text)
	if match == nil {
		return nil
	}
	return fmt.Sprintf("%s servings", match[1])
}
