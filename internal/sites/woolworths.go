package sites

import (
	"encoding/json"
	"strings"

	"github.com/patonus-labs/recipe/internal/normalize"
)

// Woolworths registers woolworths.com.au as a supported site. The Recipe
// schema uses a templated "Recipe | Woolworths" title and a generic SEO
// description; the real recipe title and description live in the page's
// __NEXT_DATA__ payload.
var woolworthsScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"title":       woolworthsTitle,
		"description": woolworthsDescription,
	},
}

func woolworthsTitle(ctx *Context) (any, bool, error) {
	title := ""
	if ctx != nil && ctx.Schema != nil {
		if value, err := ctx.Schema.Title(); err == nil {
			title = value
		}
	}
	if title == "" && ctx != nil && ctx.DOM != nil {
		title = normalize.String(Attr(ctx, `meta[name="title"]`, "content"))
	}
	if title == "" {
		return nil, false, nil
	}
	title = strings.TrimSpace(strings.TrimSuffix(title, " | Woolworths"))
	title = strings.TrimSpace(strings.TrimSuffix(title, " Recipe"))
	if title == "" {
		return nil, false, nil
	}
	return title, true, nil
}

func woolworthsDescription(ctx *Context) (any, bool, error) {
	data := woolworthsNextData(ctx)
	if data == nil {
		return nil, false, nil
	}
	description, found := woolworthsRecipeDescription(data)
	if !found {
		return nil, false, nil
	}
	return normalize.String(description), true, nil
}

func woolworthsNextData(ctx *Context) map[string]any {
	if ctx == nil || ctx.DOM == nil {
		return nil
	}
	raw := ctx.DOM.Text("script#__NEXT_DATA__")
	if raw == "" {
		return nil
	}
	var data map[string]any
	if err := json.Unmarshal([]byte(raw), &data); err != nil {
		return nil
	}
	return data
}

func woolworthsRecipeDescription(data map[string]any) (string, bool) {
	description := ""
	found := false
	var walk func(any)
	walk = func(node any) {
		if found {
			return
		}
		switch value := node.(type) {
		case map[string]any:
			if isRecipeDescription, _ := value["isRecipeDescription"].(bool); isRecipeDescription {
				description, _ = value["description"].(string)
				found = true
				return
			}
			for _, child := range value {
				walk(child)
			}
		case []any:
			for _, child := range value {
				walk(child)
			}
		}
	}
	walk(data)
	return description, found
}
