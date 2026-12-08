package sites

import "strings"

// ComidinhasDoChef ports recipe_scrapers.ComidinhasDoChef for
// comidinhasdochef.com.
var comidinhasDoChefScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return Grouped(ctx, ".content-text-shadow h2.subtitle", ".content-text-shadow ul li")
		},
		"instructions": func(ctx *Context) (any, bool, error) {
			return comidinhasDoChefInstructions(ctx), true, nil
		},
	},
}

func comidinhasDoChefInstructions(ctx *Context) string {
	if ctx == nil || ctx.Schema == nil {
		return ""
	}
	lines := strings.Split(ctx.Schema.Instructions(), "\n")
	filtered := make([]string, 0, len(lines))
	for _, line := range lines {
		if strings.HasPrefix(strings.ToLower(line), "passo") {
			continue
		}
		filtered = append(filtered, line)
	}
	return strings.Join(filtered, "\n")
}
