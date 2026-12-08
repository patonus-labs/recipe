package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/grouping"
	"github.com/patonus-labs/recipe/internal/normalize"
)

// NIHHealthyEating ports recipe_scrapers.NIHHealthyEating for
// healthyeating.nhlbi.nih.gov.
var nIHHealthyEatingScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"cook_time": func(ctx *Context) (any, bool, error) {
			return nihHealthyEatingTimeCell(ctx, 1)
		},
		"description": func(ctx *Context) (any, bool, error) {
			return Text(ctx, "p.recipe_detail_subtext"), true, nil
		},
		"image": func(ctx *Context) (any, bool, error) {
			src := Attr(ctx, "img.recipe_image[src]", "src")
			if src == "" {
				return nil, true, nil
			}
			return "https://healthyeating.nhlbi.nih.gov" + src, true, nil
		},
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return nihHealthyEatingIngredientGroups(ctx), true, nil
		},
		"ingredients": func(ctx *Context) (any, bool, error) {
			groups := nihHealthyEatingIngredientGroups(ctx)
			ingredients := []string{}
			for _, group := range groups {
				ingredients = append(ingredients, group.Ingredients...)
			}
			return ingredients, true, nil
		},
		"instructions": func(ctx *Context) (any, bool, error) {
			return strings.Join(Texts(ctx, "div#recipe_directions div.steptext"), "\n"), true, nil
		},
		"nutrients": func(ctx *Context) (any, bool, error) {
			return nihHealthyEatingNutrients(ctx), true, nil
		},
		"prep_time": func(ctx *Context) (any, bool, error) {
			return nihHealthyEatingTimeCell(ctx, 0)
		},
		"site_name": func(*Context) (any, bool, error) {
			return "National Heart, Lung and Blood Institute", true, nil
		},
		"title": func(ctx *Context) (any, bool, error) {
			return Text(ctx, "h1"), true, nil
		},
		"total_time": nihHealthyEatingTotalTime,
		"yields":     nihHealthyEatingYields,
	},
}

func nihHealthyEatingTimeTable(ctx *Context) *goquery.Selection {
	if ctx == nil || ctx.DOM == nil {
		return nil
	}
	return ctx.DOM.Selection("table.recipe_time_table")
}

func nihHealthyEatingTimeCell(ctx *Context, index int) (any, bool, error) {
	table := nihHealthyEatingTimeTable(ctx)
	if table == nil {
		return nil, true, nil
	}
	cells := table.Find("td")
	if index >= cells.Length() {
		return nil, true, nil
	}
	minutes, ok, err := normalize.Minutes(cells.Eq(index).Text())
	if err != nil {
		return nil, true, err
	}
	if !ok {
		return nil, true, nil
	}
	return minutes, true, nil
}

func nihHealthyEatingTotalTime(ctx *Context) (any, bool, error) {
	table := nihHealthyEatingTimeTable(ctx)
	if table == nil {
		return nil, true, nil
	}
	total := 0
	cells := table.Find("td")
	var firstErr error
	cells.EachWithBreak(func(_ int, cell *goquery.Selection) bool {
		minutes, ok, err := normalize.Minutes(cell.Text())
		if err != nil {
			firstErr = err
			return false
		}
		if ok {
			total += minutes
		}
		return true
	})
	if firstErr != nil {
		return nil, true, firstErr
	}
	return total, true, nil
}

func nihHealthyEatingYields(ctx *Context) (any, bool, error) {
	table := nihHealthyEatingTimeTable(ctx)
	if table == nil {
		return nil, true, nil
	}
	index := 0
	headers := table.Find("th")
	for ; index < headers.Length(); index++ {
		if strings.Contains(headers.Eq(index).Text(), "Yields") {
			break
		}
	}
	cells := table.Find("td")
	if index >= cells.Length() {
		return nil, true, nil
	}
	value, err := normalize.Yields(cells.Eq(index).Text())
	if err != nil {
		return nil, true, err
	}
	return value, true, nil
}

func nihHealthyEatingIngredientGroups(ctx *Context) []grouping.Group {
	if ctx == nil || ctx.DOM == nil {
		return []grouping.Group{}
	}
	container := ctx.DOM.Selection("div#ingredients")
	if container == nil {
		return []grouping.Group{}
	}

	headings := container.Find("h4")
	if headings.Length() >= 2 {
		groups := []grouping.Group{}
		container.Find("tr").Each(func(_ int, row *goquery.Selection) {
			paragraph := row.Find("p").First()
			heading := row.Find("h4").First()
			if paragraph.Length() == 0 || heading.Length() == 0 {
				return
			}
			items := strings.Split(strings.TrimSpace(paragraph.Text()), "\n")
			groups = append(groups, grouping.Group{
				Ingredients: items,
				Purpose:     normalize.String(heading.Text()),
			})
		})
		return groups
	}

	ingredients := []string{}
	container.Find("p").Each(func(_ int, paragraph *goquery.Selection) {
		// The Go HTML parser auto-closes the malformed recipe-cards <p><ul>
		// block into empty paragraphs that BeautifulSoup keeps nested. Drop the
		// empty nodes so the list matches the upstream paragraph list.
		text := normalize.String(paragraph.Text())
		if text == "" {
			return
		}
		ingredients = append(ingredients, text)
	})
	filtered := make([]string, 0, len(ingredients))
	for _, ingredient := range ingredients {
		if strings.HasPrefix(strings.ToLower(ingredient), "recipe cards") {
			continue
		}
		filtered = append(filtered, ingredient)
	}

	if headings.Length() == 1 {
		heading := headings.First()
		groups := make([]grouping.Group, 0, 2)
		paragraph := heading.NextAllFiltered("p").First()
		items := []string{}
		if paragraph.Length() > 0 {
			items = strings.Split(strings.TrimSpace(paragraph.Text()), "\n")
		}
		groups = append(groups, grouping.Group{
			Ingredients: items,
			Purpose:     normalize.String(heading.Text()),
		})
		if len(filtered) > 0 {
			filtered = filtered[:len(filtered)-1]
		}
		groups = append(groups, grouping.Group{Ingredients: filtered})
		return groups
	}

	return []grouping.Group{{Ingredients: filtered}}
}

func nihHealthyEatingNutrients(ctx *Context) map[string]string {
	nutrients := map[string]string{}
	if ctx == nil || ctx.DOM == nil {
		return nutrients
	}
	table := ctx.DOM.Selection("div#nutrition_info table")
	if table == nil {
		return nutrients
	}
	elements := []string{}
	table.Find("tr").Each(func(_ int, row *goquery.Selection) {
		row.Find("td").Each(func(_ int, cell *goquery.Selection) {
			if strings.TrimSpace(cell.Text()) == "" {
				return
			}
			elements = append(elements, normalize.String(cell.Text()))
		})
	})
	for i := 0; i+1 < len(elements); i += 2 {
		nutrients[elements[i]] = elements[i+1]
	}
	return nutrients
}
