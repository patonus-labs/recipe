package sites

import (
	"encoding/json"
	"strings"

	"github.com/patonus-labs/recipe/internal/grouping"
)

// LinasMatkasse ports recipe_scrapers.LinasMatkasse for linasmatkasse.se.
var linasMatkasseScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"author": linasMatkasseAuthor,
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return linasMatkasseIngredientGroups(ctx), true, nil
		},
	},
}

func linasMatkasseAuthor(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.Schema == nil {
		return "", true, nil
	}
	if author, err := ctx.Schema.Author(); err == nil && author != "" {
		return author, true, nil
	}
	if siteName, err := ctx.Schema.SiteName(); err == nil && siteName != "" {
		return siteName, true, nil
	}
	if ctx.OpenGraph != nil {
		if siteName, err := ctx.OpenGraph.SiteName(); err == nil && siteName != "" {
			return siteName, true, nil
		}
	}
	return "", true, nil
}

func linasMatkasseIngredientGroups(ctx *Context) []grouping.Group {
	ingredients := []string{}
	if ctx != nil && ctx.Schema != nil {
		ingredients = ctx.Schema.Ingredients()
	}
	fallback := []grouping.Group{{Ingredients: ingredients}}

	sections := linasMatkasseIngredientSections(ctx)
	if len(sections) == 0 {
		return fallback
	}
	total := 0
	for _, section := range sections {
		total += len(section.Ingredients)
	}
	if total != len(ingredients) {
		return fallback
	}

	groups := make([]grouping.Group, 0, len(sections))
	start := 0
	for _, section := range sections {
		end := start + len(section.Ingredients)
		groups = append(groups, grouping.Group{
			Ingredients: ingredients[start:end],
			Purpose:     section.SectionTitle,
		})
		start = end
	}
	return groups
}

type linasMatkasseSection struct {
	SectionTitle string            `json:"sectionTitle"`
	Ingredients  []json.RawMessage `json:"ingredients"`
}

type linasMatkassePortion struct {
	Size               string                 `json:"size"`
	IngredientSections []linasMatkasseSection `json:"ingredientSections"`
}

type linasMatkasseRecipe struct {
	Instructions struct {
		Portions []linasMatkassePortion `json:"portions"`
	} `json:"instructions"`
}

type linasMatkasseNextData struct {
	Props struct {
		PageProps struct {
			InitialState struct {
				API struct {
					Queries map[string]struct {
						Data map[string]json.RawMessage `json:"data"`
					} `json:"queries"`
				} `json:"api"`
			} `json:"initialState"`
		} `json:"pageProps"`
	} `json:"props"`
}

func linasMatkasseIngredientSections(ctx *Context) []linasMatkasseSection {
	if ctx == nil || ctx.DOM == nil {
		return nil
	}
	script := ctx.DOM.Selection("script#__NEXT_DATA__")
	if script == nil {
		return nil
	}
	var nextData linasMatkasseNextData
	if err := json.Unmarshal([]byte(script.Text()), &nextData); err != nil {
		return nil
	}

	recipe := linasMatkasseRecipe{}
	found := false
	for key, query := range nextData.Props.PageProps.InitialState.API.Queries {
		if !strings.HasPrefix(key, "recipeAndSteps") {
			continue
		}
		raw, ok := query.Data["recipeAndSteps"]
		if !ok || len(raw) == 0 || string(raw) == "null" {
			break
		}
		if err := json.Unmarshal(raw, &recipe); err != nil {
			break
		}
		found = true
		break
	}
	if !found || len(recipe.Instructions.Portions) == 0 {
		return nil
	}

	size := ""
	if ctx.Schema != nil {
		if yields, err := ctx.Schema.Yields(); err == nil {
			size = strings.Split(yields, " ")[0]
		}
	}
	for _, portion := range recipe.Instructions.Portions {
		if portion.Size == size {
			return portion.IngredientSections
		}
	}
	return nil
}
