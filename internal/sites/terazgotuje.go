package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"

	"github.com/patonus-labs/recipe/internal/instruction"
	"github.com/patonus-labs/recipe/internal/normalize"
	"github.com/patonus-labs/recipe/internal/schema"
)

// Terazgotuje ports rcpr's terazgotuje.pl extractor. Some recipe articles
// publish a Recipe JSON-LD (with grouped table ingredients and "Krok N." step
// headings), while others are plain NewsArticle pages with the recipe only in
// the visible listing markup, so every tested field is read from the DOM.
var terazgotujeScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"title":        terazgotujeTitle,
		"description":  terazgotujeDescription,
		"image":        terazgotujeImage,
		"category":     terazgotujeCategories,
		"ingredients":  terazgotujeIngredients,
		"instructions": terazgotujeInstructions,
	},
}

func terazgotujeTitle(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	title := normalize.String(ctx.DOM.Text("h1"))
	if title == "" {
		return nil, false, nil
	}
	return title, true, nil
}

func terazgotujeDescription(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	for _, selector := range []string{`meta[name="description"]`, `meta[property="og:description"]`} {
		value := normalize.String(ctx.DOM.Attr(selector, "content"))
		if value != "" {
			return value, true, nil
		}
	}
	return nil, false, nil
}

func terazgotujeImage(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	value := normalize.String(ctx.DOM.Attr(`meta[property="og:image"]`, "content"))
	if value == "" {
		value = normalize.String(ctx.DOM.Attr(`meta[name="twitter:image"]`, "content"))
	}
	if value == "" {
		return nil, false, nil
	}
	return value, true, nil
}

func terazgotujeCategories(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	var categories []string
	ctx.DOM.Selections("a.ids-breadcrumb__box__link:not(.ids-breadcrumb__box__link--current)").Each(func(_ int, link *goquery.Selection) {
		value := normalize.String(link.Text())
		if value == "" {
			return
		}
		switch strings.ToLower(value) {
		case "interia", "teraz gotuję", "teraz gotuje":
			return
		}
		categories = append(categories, value)
	})
	if len(categories) == 0 {
		return nil, false, nil
	}
	return categories, true, nil
}

func terazgotujeIngredients(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	if lists := ctx.DOM.Selections("ul.ids-ingredients-list"); lists != nil && lists.Length() > 0 {
		var items []string
		lists.Each(func(_ int, list *goquery.Selection) {
			list.ChildrenFiltered("li").Each(func(_ int, item *goquery.Selection) {
				if text := terazgotujeCleanIngredient(item.Text()); text != "" {
					items = append(items, text)
				}
			})
		})
		if len(items) > 0 {
			return items, true, nil
		}
	}

	// Table-based recipe layout: an h3 "Składniki" block containing named
	// tables whose rows pair the ingredient name and its amount.
	var container *goquery.Selection
	ctx.DOM.Selections("h3").EachWithBreak(func(_ int, heading *goquery.Selection) bool {
		if normalize.String(heading.Text()) != "Składniki" {
			return true
		}
		parent := heading.Closest("div.wrapper-background-color")
		if parent.Length() == 0 {
			return true
		}
		container = parent
		return false
	})
	if container == nil {
		return nil, false, nil
	}
	var items []string
	container.Find("table tr").Each(func(_ int, row *goquery.Selection) {
		cells := row.Find("td")
		if cells.Length() < 2 {
			return
		}
		name := normalize.String(cells.Eq(0).Text())
		amount := normalize.String(cells.Eq(1).Text())
		if name == "" {
			return
		}
		if amount == "" {
			items = append(items, name)
			return
		}
		items = append(items, amount+" "+name)
	})
	if len(items) == 0 {
		return nil, false, nil
	}
	return items, true, nil
}

func terazgotujeCleanIngredient(value string) string {
	value = normalize.String(value)
	return strings.TrimSpace(strings.TrimRight(value, ",;"))
}

func terazgotujeInstructions(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	if steps := terazgotujeListSteps(ctx); len(steps) > 0 {
		return filterNoiseSteps(steps), true, nil
	}
	if steps := terazgotujeBlockSteps(ctx); len(steps) > 0 {
		return filterNoiseSteps(steps), true, nil
	}
	return nil, false, nil
}

func terazgotujeListSteps(ctx *Context) []schema.Instruction {
	var steps []schema.Instruction
	ctx.DOM.Selections("article.article-container ol.ids-list--ordered").Each(func(_ int, list *goquery.Selection) {
		if list.Closest(".contents-list").Length() > 0 {
			return
		}
		list.ChildrenFiltered("li").Each(func(_ int, item *goquery.Selection) {
			text := normalize.String(item.Text())
			if text == "" {
				return
			}
			steps = append(steps, schema.Instruction{
				Text: text,
				Kind: string(instruction.Classify(text)),
			})
		})
	})
	return steps
}

func terazgotujeBlockSteps(ctx *Context) []schema.Instruction {
	var heading *goquery.Selection
	ctx.DOM.Selections("h2").EachWithBreak(func(_ int, item *goquery.Selection) bool {
		if normalize.String(item.Text()) == "Przygotowanie" {
			heading = item
			return false
		}
		return true
	})
	if heading == nil {
		return nil
	}
	container := heading.Closest("div.wrapper-grid")
	if container == nil || container.Length() == 0 {
		return nil
	}

	var steps []schema.Instruction
	started := false
	container.Children().EachWithBreak(func(_ int, child *goquery.Selection) bool {
		name := goquery.NodeName(child)
		if name == "aside" {
			if !started {
				return true
			}
			tipHeading := child.Find("h2").First()
			if tipHeading.Length() == 0 || normalize.String(tipHeading.Text()) != "Wskazówka" {
				return true
			}
			text := normalize.String(child.Find("span.ids-typeset-body").First().Text())
			if text != "" {
				steps = append(steps, schema.Instruction{
					Text: text,
					Kind: string(instruction.Tip),
				})
			}
			return true
		}
		if childHeading := child.Find("h2").First(); childHeading.Length() > 0 {
			text := normalize.String(childHeading.Text())
			if strings.HasPrefix(text, "Krok ") {
				started = true
				return true
			}
			if text == "Przygotowanie" {
				return true
			}
			if started {
				return false
			}
			return true
		}
		if !started || name != "p" {
			return true
		}
		text := normalize.String(child.Text())
		if text == "" {
			return true
		}
		steps = append(steps, schema.Instruction{
			Text: text,
			Kind: string(instruction.Classify(text)),
		})
		return true
	})
	return steps
}
