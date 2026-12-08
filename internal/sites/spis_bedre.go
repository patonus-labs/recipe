package sites

import (
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/patonus-labs/recipe/internal/grouping"
)

// SpisBedre ports recipe_scrapers.SpisBedre for spisbedre.dk. The site embeds
// its recipe data in the data-page attribute of #app.
var spisBedreScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"category": func(ctx *Context) (any, bool, error) {
			recipe, ok := spisBedreRecipeData(ctx)
			if !ok {
				return nil, false, nil
			}
			names := make([]string, 0, len(recipe.Tags))
			for _, tag := range recipe.Tags {
				names = append(names, tag.Name)
			}
			return strings.Join(names, ", "), true, nil
		},
		"equipment": func(ctx *Context) (any, bool, error) {
			recipe, ok := spisBedreRecipeData(ctx)
			if !ok {
				return nil, false, nil
			}
			return spisBedreEquipment(recipe), true, nil
		},
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			recipe, ok := spisBedreRecipeData(ctx)
			if !ok {
				return nil, false, nil
			}
			return spisBedreIngredientGroups(recipe), true, nil
		},
		"ingredients": func(ctx *Context) (any, bool, error) {
			recipe, ok := spisBedreRecipeData(ctx)
			if !ok {
				return nil, false, nil
			}
			out := []string{}
			for _, group := range spisBedreIngredientGroups(recipe) {
				out = append(out, group.Ingredients...)
			}
			return out, true, nil
		},
		"instructions": func(ctx *Context) (any, bool, error) {
			recipe, ok := spisBedreRecipeData(ctx)
			if !ok {
				return nil, false, nil
			}
			lines := []string{}
			for _, group := range recipe.GroupedInstructions {
				for _, instruction := range group.Instructions {
					if instruction.Instruction != "" {
						lines = append(lines, instruction.Instruction)
					}
				}
			}
			return strings.Join(lines, "\n"), true, nil
		},
		"nutrients": func(ctx *Context) (any, bool, error) {
			recipe, ok := spisBedreRecipeData(ctx)
			if !ok {
				return nil, false, nil
			}
			return spisBedreNutrients(recipe), true, nil
		},
		"total_time": func(ctx *Context) (any, bool, error) {
			if ctx == nil || ctx.Schema == nil {
				return nil, false, nil
			}
			minutes, err := ctx.Schema.TotalTime()
			if err != nil {
				return nil, false, nil
			}
			return minutes, true, nil
		},
		"yields": func(ctx *Context) (any, bool, error) {
			recipe, ok := spisBedreRecipeData(ctx)
			if !ok {
				return nil, false, nil
			}
			if recipe.ServingSize == nil {
				return nil, true, fmt.Errorf("spisbedre: missing serving_size")
			}
			servings := *recipe.ServingSize
			yieldType := "item"
			if recipe.ServingSizeUnitID != nil && *recipe.ServingSizeUnitID == 1 {
				yieldType = "serving"
			}
			plural := ""
			if servings != 1 {
				plural = "s"
			}
			return fmt.Sprintf("%d %s%s", servings, yieldType, plural), true, nil
		},
	},
}

type spisBedreNamed struct {
	NameSingular string `json:"name_singular"`
	NamePlural   string `json:"name_plural"`
}

type spisBedreUnit struct {
	NameSingular string  `json:"name_singular"`
	NamePlural   string  `json:"name_plural"`
	Abbreviation *string `json:"abbreviation"`
}

type spisBedreIngredient struct {
	IngredientInflection string          `json:"ingredient_inflection"`
	Prefix               *string         `json:"prefix"`
	Suffix               *string         `json:"suffix"`
	Amount               *float64        `json:"amount"`
	UnitID               *int            `json:"unit_id"`
	UnitInflection       string          `json:"unit_inflection"`
	Ingredient           *spisBedreNamed `json:"ingredient"`
	Unit                 *spisBedreUnit  `json:"unit"`
}

type spisBedreIngredientGroup struct {
	Title       *string               `json:"title"`
	Ingredients []spisBedreIngredient `json:"ingredients"`
}

type spisBedreInstructionGroup struct {
	Instructions []struct {
		Instruction string `json:"instruction"`
	} `json:"instructions"`
}

type spisBedreEquipmentGroup struct {
	Equipment []struct {
		Name string `json:"name"`
	} `json:"equipment"`
}

type spisBedreNutrition struct {
	Calories      *float64 `json:"calories"`
	Fat           *float64 `json:"fat"`
	Carbohydrates *float64 `json:"carbohydrates"`
	Protein       *float64 `json:"protein"`
}

type spisBedreRecipe struct {
	Tags []struct {
		Name string `json:"name"`
	} `json:"tags"`
	ServingSize         *int                        `json:"serving_size"`
	ServingSizeUnitID   *int                        `json:"serving_size_unit_id"`
	GroupedIngredients  []spisBedreIngredientGroup  `json:"grouped_ingredients"`
	GroupedInstructions []spisBedreInstructionGroup `json:"grouped_instructions"`
	GroupedEquipment    []spisBedreEquipmentGroup   `json:"grouped_equipment"`
	Nutrition           *spisBedreNutrition         `json:"nutrition"`
}

func spisBedreRecipeData(ctx *Context) (*spisBedreRecipe, bool) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false
	}
	raw := ctx.DOM.Attr("div#app", "data-page")
	if raw == "" {
		return nil, false
	}
	var page struct {
		Props struct {
			Recipe *spisBedreRecipe `json:"recipe"`
		} `json:"props"`
	}
	if err := json.Unmarshal([]byte(raw), &page); err != nil {
		return nil, false
	}
	if page.Props.Recipe == nil {
		return nil, false
	}
	return page.Props.Recipe, true
}

func spisBedreEquipment(recipe *spisBedreRecipe) []string {
	out := []string{}
	seen := map[string]bool{}
	for _, group := range recipe.GroupedEquipment {
		for _, equipment := range group.Equipment {
			if equipment.Name == "" || seen[equipment.Name] {
				continue
			}
			seen[equipment.Name] = true
			out = append(out, equipment.Name)
		}
	}
	return out
}

func spisBedreIngredientGroups(recipe *spisBedreRecipe) []grouping.Group {
	servings := 1.0
	if recipe.ServingSize != nil {
		servings = float64(*recipe.ServingSize)
	}
	groups := make([]grouping.Group, 0, len(recipe.GroupedIngredients))
	for _, group := range recipe.GroupedIngredients {
		purpose := ""
		if group.Title != nil {
			purpose = *group.Title
		}
		ingredients := []string{}
		for _, ingredient := range group.Ingredients {
			if formatted := spisBedreFormatIngredient(servings, ingredient); formatted != "" {
				ingredients = append(ingredients, formatted)
			}
		}
		groups = append(groups, grouping.Group{
			Ingredients: ingredients,
			Purpose:     purpose,
		})
	}
	return groups
}

func spisBedreFormatIngredient(servings float64, ingredient spisBedreIngredient) string {
	elements := []string{}
	totalAmount := ingredient.Amount
	if ingredient.Amount != nil && *ingredient.Amount != 0 {
		rounded := spisBedreRound(*ingredient.Amount*servings, 2)
		totalAmount = &rounded
		elements = append(elements, spisBedreFormatAmount(rounded))
	}
	// Unit id 21 is not rendered by the site, so upstream filters it as well.
	if ingredient.UnitID == nil || *ingredient.UnitID != 21 {
		unit := spisBedreUnitLabel(totalAmount, ingredient.UnitInflection, ingredient.Unit)
		if unit != "" {
			elements = append(elements, unit)
		}
	}
	label := spisBedreIngredientLabel(totalAmount, ingredient)
	if label != "" {
		elements = append(elements, label)
	}
	return strings.Join(elements, " ")
}

func spisBedreUnitLabel(amount *float64, inflection string, unit *spisBedreUnit) string {
	if amount == nil || unit == nil {
		return ""
	}
	if unit.Abbreviation != nil && *unit.Abbreviation != "" {
		return *unit.Abbreviation
	}
	switch inflection {
	case "singular":
		return unit.NameSingular
	case "plural":
		return unit.NamePlural
	}
	if *amount > 0 && *amount < 2 {
		return unit.NameSingular
	}
	return unit.NamePlural
}

func spisBedreIngredientLabel(amount *float64, ingredient spisBedreIngredient) string {
	if ingredient.Ingredient == nil {
		return ""
	}
	parts := []string{}
	if ingredient.Prefix != nil && *ingredient.Prefix != "" {
		parts = append(parts, *ingredient.Prefix)
	}
	switch ingredient.IngredientInflection {
	case "singular":
		parts = append(parts, ingredient.Ingredient.NameSingular)
	case "plural":
		parts = append(parts, ingredient.Ingredient.NamePlural)
	default:
		if amount != nil && *amount > 0 && *amount < 2 {
			parts = append(parts, ingredient.Ingredient.NameSingular)
		} else {
			parts = append(parts, ingredient.Ingredient.NamePlural)
		}
	}
	if ingredient.Suffix != nil && *ingredient.Suffix != "" {
		parts = append(parts, *ingredient.Suffix)
	}
	return strings.Join(parts, " ")
}

// spisBedreFormatAmount reproduces the site's string replacement chain.
func spisBedreFormatAmount(amount float64) string {
	text := strconv.FormatFloat(amount, 'f', -1, 64)
	text = strings.ReplaceAll(text, ".", ",")
	text = strings.ReplaceAll(text, ",0", "")
	replacements := []struct{ old, new string }{
		{"0,25", "¼"},
		{"0,5", "½"},
		{"0,75", "¾"},
		{",25", "¼"},
		{",5", "½"},
		{",75", "¾"},
	}
	for _, replacement := range replacements {
		text = strings.ReplaceAll(text, replacement.old, replacement.new)
	}
	return text
}

// spisBedreRound mirrors Python's round(value, digits) for floats.
func spisBedreRound(value float64, digits int) float64 {
	rounded, err := strconv.ParseFloat(strconv.FormatFloat(value, 'f', digits, 64), 64)
	if err != nil {
		return value
	}
	return rounded
}

func spisBedreNutrients(recipe *spisBedreRecipe) map[string]string {
	if recipe.Nutrition == nil {
		return nil
	}
	nutrition := recipe.Nutrition
	fields := []struct {
		key   string
		value *float64
		unit  string
	}{
		{"calories", nutrition.Calories, "kcal"},
		{"fatContent", nutrition.Fat, "g"},
		{"carbohydrateContent", nutrition.Carbohydrates, "g"},
		{"proteinContent", nutrition.Protein, "g"},
	}
	out := map[string]string{}
	for _, field := range fields {
		if field.value == nil {
			return nil
		}
		out[field.key] = fmt.Sprintf("%d %s", int64(math.RoundToEven(*field.value)), field.unit)
	}
	return out
}
