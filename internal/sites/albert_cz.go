//nolint:nilerr // schema/parse errors map to unavailable values
package sites

import (
	"strings"
	"unicode"
)

// AlbertCz ports recipe_scrapers.AlbertCz for albert.cz.
var albertCzScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"author": func(*Context) (any, bool, error) {
			return "Albert", true, nil
		},
		"category":     albertCzCategory,
		"cuisine":      albertCzCuisine,
		"description":  albertCzDescription,
		"image":        albertCzImage,
		"ingredients":  albertCzIngredients,
		"instructions": albertCzInstructionsField,
		"ratings":      albertCzRatings,
		"site_name": func(*Context) (any, bool, error) {
			return "Albert", true, nil
		},
		"title":      albertCzTitle,
		"total_time": albertCzTotalTime,
		"yields":     albertCzYields,
	},
}

func albertCzCategory(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.Schema == nil {
		return nil, false, nil
	}
	value, err := ctx.Schema.Category()
	if err != nil {
		// Absent category stays absent so schema fallback and Missing remain
		// accurate.
		return nil, false, nil
	}
	return value, true, nil
}

func albertCzCuisine(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.Schema == nil {
		return nil, true, nil
	}
	value, err := ctx.Schema.Cuisine()
	if err != nil {
		return nil, true, err
	}
	return value, true, nil
}

func albertCzDescription(ctx *Context) (any, bool, error) {
	if ctx != nil && ctx.DOM != nil {
		if meta := ctx.DOM.Selection(`meta[name="description"]`); meta != nil {
			content, _ := meta.Attr("content")
			return content, true, nil
		}
	}
	if ctx == nil || ctx.Schema == nil {
		return nil, true, nil
	}
	value, err := ctx.Schema.Description()
	if err != nil {
		return nil, true, err
	}
	return value, true, nil
}

func albertCzImage(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.Schema == nil {
		return nil, true, nil
	}
	value, err := ctx.Schema.Image()
	if err != nil {
		return nil, true, err
	}
	return value, true, nil
}

func albertCzIngredients(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.Schema == nil {
		return []string{}, true, nil
	}
	return ctx.Schema.Ingredients(), true, nil
}

func albertCzInstructionsField(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.Schema == nil {
		return "", true, nil
	}
	return albertCzInstructions(ctx.Schema.Instructions()), true, nil
}

// albertCzInstructions drops numbered step markers such as "1." while keeping
// every other line, mirroring the upstream list comprehension.
func albertCzInstructions(instructions string) string {
	lines := strings.Split(instructions, "\n")
	filtered := make([]string, 0, len(lines))
	for _, line := range lines {
		if albertCzIsNumberedStep(line) {
			continue
		}
		filtered = append(filtered, line)
	}
	return strings.Join(filtered, "\n")
}

func albertCzIsNumberedStep(line string) bool {
	stripped := strings.TrimSpace(line)
	if !strings.HasSuffix(stripped, ".") {
		return false
	}
	prefix := strings.TrimSuffix(stripped, ".")
	if prefix == "" {
		return false
	}
	for _, r := range prefix {
		if !unicode.IsDigit(r) {
			return false
		}
	}
	return true
}

func albertCzRatings(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.Schema == nil {
		return nil, true, nil
	}
	value, err := ctx.Schema.Ratings()
	if err != nil {
		return nil, true, err
	}
	return value, true, nil
}

func albertCzTitle(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.Schema == nil {
		return nil, true, nil
	}
	value, err := ctx.Schema.Title()
	if err != nil {
		return nil, true, err
	}
	return value, true, nil
}

func albertCzTotalTime(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.Schema == nil {
		return nil, true, nil
	}
	value, err := ctx.Schema.TotalTime()
	if err != nil {
		return nil, true, err
	}
	return value, true, nil
}

func albertCzYields(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.Schema == nil {
		return nil, true, nil
	}
	value, err := ctx.Schema.Yields()
	if err != nil {
		return nil, true, err
	}
	return value, true, nil
}
