package sites

import (
	"strings"

	"github.com/patonus-labs/recipe/internal/grouping"
	"github.com/patonus-labs/recipe/internal/normalize"
)

// Texts returns normalized text from every selector match.
func Texts(ctx *Context, selector string) []string {
	if ctx == nil || ctx.DOM == nil {
		return nil
	}
	values := ctx.DOM.Texts(selector)
	for i, value := range values {
		values[i] = normalize.String(value)
	}
	return values
}

// Text returns normalized text from the first selector match.
func Text(ctx *Context, selector string) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	return normalize.String(ctx.DOM.Text(selector))
}

// Attr returns an attribute from the first selector match.
func Attr(ctx *Context, selector, attribute string) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	return ctx.DOM.Attr(selector, attribute)
}

// Attrs returns an attribute from every selector match.
func Attrs(ctx *Context, selector, attribute string) []string {
	if ctx == nil || ctx.DOM == nil {
		return nil
	}
	return ctx.DOM.Attrs(selector, attribute)
}

// Equipment implements the upstream WPRMMixin equipment method.
func Equipment(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	values := ctx.DOM.Texts("div.wprm-recipe-equipment-name")
	out := make([]string, 0, len(values))
	seen := map[string]bool{}
	for _, value := range values {
		value = normalize.String(strings.TrimRight(value, "*"))
		if value == "" || seen[value] {
			continue
		}
		seen[value] = true
		out = append(out, value)
	}
	return out, true, nil
}

// Grouped groups the schema ingredients with custom selectors.
func Grouped(ctx *Context, headingSelector, elementSelector string) (any, bool, error) {
	if ctx == nil || ctx.Schema == nil {
		return nil, false, nil
	}
	ingredients := ctx.Ingredients
	if ingredients == nil && ctx.Schema != nil {
		ingredients = ctx.Schema.Ingredients()
	}
	groups, err := grouping.WithSelectorsDocument(ingredients, ctx.DOM, headingSelector, elementSelector)
	if err != nil {
		return nil, true, err
	}
	return groups, true, nil
}

// Minutes parses the first match as minutes.
func Minutes(ctx *Context, selector string) (any, bool, error) {
	text := Text(ctx, selector)
	if text == "" {
		return nil, false, nil
	}
	value, ok, err := normalize.Minutes(text)
	if err != nil || !ok {
		return nil, true, err
	}
	return value, true, nil
}

// Yields parses the first match as a yield string.
func Yields(ctx *Context, selector string) (any, bool, error) {
	text := Text(ctx, selector)
	if text == "" {
		return nil, false, nil
	}
	value, err := normalize.Yields(text)
	if err != nil {
		return nil, true, err
	}
	return value, true, nil
}
