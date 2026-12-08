package sites

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/patonus-labs/recipe/internal/normalize"
)

// TineNo ports recipe_scrapers.TineNo for tine.no.
// Implemented fields: host, image, ingredient_groups, instructions
var tineNoScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"image": func(ctx *Context) (any, bool, error) {
			return tineNoImage(ctx), true, nil
		},
		"instructions": func(ctx *Context) (any, bool, error) {
			return tineNoInstructions(ctx), true, nil
		},
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return Grouped(
				ctx,
				"#ingredient-groups-container h4",
				`#ingredient-groups-container [itemprop="ingredients"]`,
			)
		},
	},
}

var tineNoResolution = regexp.MustCompile(`(\d+)w`)

func tineNoImage(ctx *Context) any {
	if ctx == nil || ctx.DOM == nil {
		return nil
	}
	image := ctx.DOM.Selection("img#HeaderMediaContent")
	if image == nil {
		return ""
	}
	srcset, ok := image.Attr("data-srcset")
	if !ok || srcset == "" {
		src, _ := image.Attr("src")
		return src
	}

	var maxResolution *int
	maxSource := ""
	for _, candidate := range strings.Split(srcset, ",") {
		fields := strings.Split(strings.TrimSpace(candidate), " ")
		if len(fields) == 0 || fields[0] == "" {
			continue
		}
		descriptor := ""
		if len(fields) > 1 {
			descriptor = fields[1]
		}
		var resolution *int
		if match := tineNoResolution.FindStringSubmatch(descriptor); match != nil {
			if value, err := strconv.Atoi(match[1]); err == nil {
				resolution = &value
			}
		}
		if maxResolution == nil || (resolution != nil && *resolution > *maxResolution) {
			maxResolution = resolution
			maxSource = fields[0]
		}
	}
	return maxSource
}

func tineNoInstructions(ctx *Context) string {
	if ctx == nil || ctx.Schema == nil {
		return ""
	}
	raw := ctx.Schema.Raw()
	if raw == nil {
		return ""
	}
	value, ok := raw["recipeInstructions"]
	if !ok || value == nil {
		value = raw["RecipeInstructions"]
	}
	if value == nil {
		return ""
	}
	if text, ok := value.(string); ok {
		return tineNoFilterOppskrift(text)
	}
	parts := tineNoInstructionTexts(value)
	for index, part := range parts {
		parts[index] = normalize.String(part)
	}
	return tineNoFilterOppskrift(strings.Join(parts, "\n"))
}

func tineNoFilterOppskrift(instructions string) string {
	lines := strings.Split(instructions, "\n")
	filtered := make([]string, 0, len(lines))
	for _, line := range lines {
		if line != "Oppskrift" {
			filtered = append(filtered, line)
		}
	}
	return strings.Join(filtered, "\n")
}

func tineNoInstructionTexts(item any) []string {
	switch value := item.(type) {
	case string:
		return []string{value}
	case []any:
		var out []string
		for _, entry := range value {
			out = append(out, tineNoInstructionTexts(entry)...)
		}
		return out
	case map[string]any:
		typ := fmt.Sprint(value["@type"])
		switch {
		case strings.Contains(typ, "HowToStep"):
			var out []string
			if name, ok := value["name"]; ok && name != nil && fmt.Sprint(name) != "" {
				text := fmt.Sprint(value["text"])
				if !strings.HasPrefix(text, strings.TrimRight(fmt.Sprint(name), ".")) {
					out = append(out, fmt.Sprint(name))
				}
			}
			if nested, ok := value["itemListElement"].(map[string]any); ok {
				value = nested
			} else if nested, ok := value["ItemListElement"].(map[string]any); ok {
				value = nested
			}
			if text, ok := value["text"]; ok && text != nil && fmt.Sprint(text) != "" {
				out = append(out, fmt.Sprint(text))
			}
			return out
		case strings.Contains(typ, "HowToSection"):
			var out []string
			name := value["name"]
			if name == nil {
				name = value["Name"]
			}
			if name != nil {
				out = append(out, fmt.Sprint(name))
			}
			elements := value["itemListElement"]
			if elements == nil {
				elements = value["ItemListElement"]
			}
			if elements != nil {
				out = append(out, tineNoInstructionTexts(elements)...)
			}
			return out
		}
	}
	return nil
}
