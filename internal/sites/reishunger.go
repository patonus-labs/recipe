package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/normalize"
)

// Reishunger ports recipe_scrapers.Reishunger.
var reishungerScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": func(ctx *Context) (any, bool, error) {
			_, equipment := reishungerFilterIngredients(ctx)
			return equipment, true, nil
		},
		"ingredients": func(ctx *Context) (any, bool, error) {
			ingredients, _ := reishungerFilterIngredients(ctx)
			return ingredients, true, nil
		},
		"instructions": func(ctx *Context) (any, bool, error) {
			return reishungerInstructions(ctx), true, nil
		},
	},
}

// reishungerFilterIngredients ports Reishunger._filter_ingredients: walk the
// divs under the Zutaten container, split the leaf descriptions, and treat
// everything after the "Hilfreich für die Zubereitung" marker as equipment.
func reishungerFilterIngredients(ctx *Context) ([]string, []string) {
	ingredients := []string{}
	equipment := []string{}
	if ctx == nil || ctx.DOM == nil {
		return ingredients, equipment
	}
	heading := ctx.DOM.Selection("h2#zutaten")
	if heading == nil {
		return ingredients, equipment
	}
	portions := heading.NextAllFiltered("div").First()
	if portions.Length() == 0 {
		return ingredients, equipment
	}
	container := portions.NextAllFiltered("div").First()
	if container.Length() == 0 {
		return ingredients, equipment
	}

	inEquipment := false
	container.Find("div").Each(func(_ int, element *goquery.Selection) {
		if strings.Contains(element.Text(), "Hilfreich für die Zubereitung") {
			inEquipment = true
		}
		description := element.Find("div").First()
		if description.Length() == 0 || description.Find("div").Length() > 0 {
			return
		}
		value := normalize.String(description.Text())
		if inEquipment {
			equipment = append(equipment, value)
			return
		}
		ingredients = append(ingredients, value)
	})
	return ingredients, equipment
}

func reishungerInstructions(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	heading := ctx.DOM.Selection("h2#zubereitung")
	if heading == nil {
		return ""
	}
	container := heading.NextAllFiltered("div").First()
	if container.Length() == 0 {
		return ""
	}
	first := container.Find("div").First()
	if first.Length() == 0 {
		return ""
	}

	results := []string{}
	choseMethod := false
	first.NextAllFiltered("div").Each(func(_ int, step *goquery.Selection) {
		if reishungerSpanStartsWith(step, "Ausgewählte") {
			if choseMethod {
				return
			}
			section := step.Find("section").First()
			if section.Length() == 0 {
				return
			}
			var method *goquery.Selection
			section.Find("div[id]").EachWithBreak(func(_ int, candidate *goquery.Selection) bool {
				method = candidate
				return false
			})
			if method == nil {
				return
			}
			if title := method.Find("p").First(); title.Length() > 0 {
				results = append(results, normalize.String(title.Text()))
			}
			method.Find("li").Each(func(_ int, substep *goquery.Selection) {
				if text := normalize.String(substep.Text()); text != "" {
					results = append(results, text)
				}
			})
			choseMethod = true
			return
		}
		if step.HasClass("leading-normal") {
			return
		}
		for line := range strings.SplitSeq(reishungerStepText(step), "\n") {
			if instruction := normalize.String(line); instruction != "" {
				results = append(results, instruction)
			}
		}
	})
	return strings.Join(results, "\n")
}

// reishungerSpanStartsWith mirrors BeautifulSoup's find("span", string=...):
// the span must contain exactly one text node whose contents start with prefix.
func reishungerSpanStartsWith(selection *goquery.Selection, prefix string) bool {
	found := false
	selection.Find("span").EachWithBreak(func(_ int, span *goquery.Selection) bool {
		contents := span.Contents()
		if contents.Length() != 1 {
			return true
		}
		child := contents.First()
		if goquery.NodeName(child) != "#text" || !strings.HasPrefix(child.Text(), prefix) {
			return true
		}
		found = true
		return false
	})
	return found
}

// reishungerStepText mirrors replacing every <br> with a newline and reading
// the element text afterwards.
func reishungerStepText(step *goquery.Selection) string {
	var b strings.Builder
	var walk func(*goquery.Selection)
	walk = func(selection *goquery.Selection) {
		selection.Contents().Each(func(_ int, child *goquery.Selection) {
			switch goquery.NodeName(child) {
			case "#text":
				b.WriteString(child.Text())
			case "br":
				b.WriteString("\n")
			default:
				walk(child)
			}
		})
	}
	walk(step)
	return b.String()
}
