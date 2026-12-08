//nolint:nilerr // schema/parse errors map to unavailable values
package sites

import (
	"bytes"
	"encoding/json"
	"errors"
	"regexp"
	"strconv"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/normalize"
)

// Picnic ports recipe_scrapers.Picnic for picnic.app.
var picnicScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"author": func(*Context) (any, bool, error) {
			return "Picnic", true, nil
		},
		"description":  picnicDescription,
		"ingredients":  picnicIngredients,
		"instructions": picnicInstructions,
		"language":     picnicLanguage,
		"prep_time":    picnicPrepTime,
		"site_name": func(*Context) (any, bool, error) {
			return "Picnic", true, nil
		},
		"title":      picnicTitle,
		"total_time": picnicTotalTime,
		"yields": func(*Context) (any, bool, error) {
			// Upstream raises FieldNotProvidedByWebsiteException(return_value=None).
			return nil, true, nil
		},
	},
}

var (
	picnicRecipeScriptPattern = regexp.MustCompile(`\{\\"recipe\\":\{\\"id\\"`)
	picnicRecipeGroupPattern  = regexp.MustCompile(`({\\"recipe\\":{.*locale.*?})`)
)

type picnicRecipeData struct {
	Recipe map[string]any `json:"recipe"`
	Locale string         `json:"locale"`
}

// picnicLoadRecipe ports the Picnic __init__ script extraction. It returns
// nil when the page has no matching recipe payload.
func picnicLoadRecipe(ctx *Context) map[string]any {
	if ctx == nil || ctx.DOM == nil {
		return nil
	}
	var script string
	ctx.DOM.Selections("script").EachWithBreak(func(_ int, candidate *goquery.Selection) bool {
		if candidate.Contents().Length() != 1 {
			return true
		}
		child := candidate.Contents().First()
		if goquery.NodeName(child) != "#text" || !picnicRecipeScriptPattern.MatchString(child.Text()) {
			return true
		}
		script = child.Text()
		return false
	})
	if script == "" {
		return nil
	}
	match := picnicRecipeGroupPattern.FindStringSubmatch(script)
	if match == nil {
		return nil
	}
	payload := strings.ReplaceAll(match[1], `\"`, `"`)
	decoder := json.NewDecoder(bytes.NewReader([]byte(payload)))
	decoder.UseNumber()
	var data picnicRecipeData
	if err := decoder.Decode(&data); err != nil {
		return nil
	}
	if data.Recipe == nil {
		return nil
	}
	return data.Recipe
}

func picnicInstructions(ctx *Context) (any, bool, error) {
	recipe := picnicLoadRecipe(ctx)
	if recipe == nil {
		return nil, true, nil
	}
	raw, ok := recipe["preparationInstructions"].([]any)
	if !ok {
		return nil, true, errors.New("picnic: preparationInstructions is not a list")
	}
	steps := make([]string, 0, len(raw))
	for _, item := range raw {
		instruction, ok := item.(map[string]any)
		if !ok {
			return nil, true, errors.New("picnic: preparation instruction is not an object")
		}
		body, ok := instruction["body"].(string)
		if !ok {
			return nil, true, errors.New("picnic: preparation instruction has no body")
		}
		steps = append(steps, normalize.String(body))
	}
	return strings.Join(steps, "\n"), true, nil
}

func picnicIngredients(ctx *Context) (any, bool, error) {
	recipe := picnicLoadRecipe(ctx)
	if recipe == nil {
		return nil, true, nil
	}
	raw, ok := recipe["ingredients"].([]any)
	if !ok {
		return nil, true, errors.New("picnic: ingredients is not a list")
	}
	out := make([]string, 0, len(raw))
	for _, item := range raw {
		ingredient, ok := item.(map[string]any)
		if !ok {
			return nil, true, errors.New("picnic: ingredient is not an object")
		}
		quantity := ""
		if value := ingredient["displayIngredientQuantity"]; value != nil {
			quantity = picnicNumberString(value) + " "
		}
		unit := ""
		if value := ingredient["displayUnitOfMeasurement"]; value != nil {
			unit = picnicText(value) + " "
		}
		name := picnicText(ingredient["name"])
		out = append(out, normalize.String(quantity+unit+name))
	}
	return out, true, nil
}

func picnicTitle(ctx *Context) (any, bool, error) {
	return picnicStringField(ctx, "name")
}

func picnicDescription(ctx *Context) (any, bool, error) {
	return picnicStringField(ctx, "description")
}

func picnicStringField(ctx *Context, key string) (any, bool, error) {
	recipe := picnicLoadRecipe(ctx)
	if len(recipe) == 0 {
		return nil, true, nil
	}
	value, ok := recipe[key]
	if !ok || value == nil {
		return nil, true, nil
	}
	text, ok := value.(string)
	if !ok {
		return nil, true, nil
	}
	return text, true, nil
}

func picnicTotalTime(ctx *Context) (any, bool, error) {
	return picnicMinutesField(ctx, "preparationTimeInMinutes")
}

func picnicPrepTime(ctx *Context) (any, bool, error) {
	return picnicMinutesField(ctx, "activePreparationTimeInMinutes")
}

func picnicMinutesField(ctx *Context, key string) (any, bool, error) {
	recipe := picnicLoadRecipe(ctx)
	if len(recipe) == 0 {
		return nil, true, nil
	}
	value, ok := recipe[key]
	if !ok || value == nil {
		return nil, true, nil
	}
	minutes, ok := picnicInt(value)
	if !ok {
		return nil, true, nil
	}
	return minutes, true, nil
}

func picnicLanguage(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, true, nil
	}
	var script string
	ctx.DOM.Selections("script").EachWithBreak(func(_ int, candidate *goquery.Selection) bool {
		if candidate.Contents().Length() != 1 {
			return true
		}
		child := candidate.Contents().First()
		if goquery.NodeName(child) != "#text" || !picnicRecipeScriptPattern.MatchString(child.Text()) {
			return true
		}
		script = child.Text()
		return false
	})
	if script == "" {
		return nil, true, nil
	}
	match := picnicRecipeGroupPattern.FindStringSubmatch(script)
	if match == nil {
		return nil, true, nil
	}
	payload := strings.ReplaceAll(match[1], `\"`, `"`)
	decoder := json.NewDecoder(bytes.NewReader([]byte(payload)))
	decoder.UseNumber()
	var data picnicRecipeData
	if err := decoder.Decode(&data); err != nil {
		return nil, true, nil
	}
	if data.Locale == "" {
		return nil, true, nil
	}
	return data.Locale, true, nil
}

func picnicText(value any) string {
	if value == nil {
		return "None"
	}
	if text, ok := value.(string); ok {
		return text
	}
	return ""
}

// picnicNumberString formats a decoded JSON number like Python's str(): ints
// stay integral and floats use the shortest round-trip representation.
func picnicNumberString(value any) string {
	switch number := value.(type) {
	case json.Number:
		raw := number.String()
		if !strings.ContainsAny(raw, ".eE") {
			return raw
		}
		parsed, err := strconv.ParseFloat(raw, 64)
		if err != nil {
			return raw
		}
		return picnicFloatString(parsed)
	case float64:
		return picnicFloatString(number)
	case int:
		return strconv.Itoa(number)
	case string:
		return number
	default:
		return ""
	}
}

func picnicFloatString(value float64) string {
	text := strconv.FormatFloat(value, 'g', -1, 64)
	if !strings.ContainsAny(text, ".eE") {
		text += ".0"
	}
	return text
}

func picnicInt(value any) (int, bool) {
	switch number := value.(type) {
	case json.Number:
		if integer, err := number.Int64(); err == nil {
			return int(integer), true
		}
		parsed, err := number.Float64()
		if err != nil {
			return 0, false
		}
		return int(parsed), true
	case float64:
		return int(number), true
	case int:
		return number, true
	default:
		return 0, false
	}
}
