package sites

import "strings"

// CountryLiving ports recipe_scrapers.CountryLiving for countryliving.com.
var countryLivingScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"author": countryLivingAuthor,
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return Grouped(ctx, ".ingredients-body h3", ".ingredients-body li")
		},
		"keywords": countryLivingKeywords,
	},
}

func countryLivingAuthor(ctx *Context) (any, bool, error) {
	if ctx != nil && ctx.Schema != nil {
		if author, err := ctx.Schema.Author(); err == nil && author != "" {
			return author, true, nil
		}
	}
	return "Country Living", true, nil
}

// countryLivingKeywords drops schema keywords that contain a metadata
// separator, matching the upstream ": " filter.
func countryLivingKeywords(ctx *Context) (any, bool, error) {
	out := []string{}
	if ctx == nil || ctx.Schema == nil {
		return out, true, nil
	}
	keywords, err := ctx.Schema.Keywords()
	if err != nil {
		return out, true, nil //nolint:nilerr // fall back to empty keywords
	}
	for _, keyword := range keywords {
		if !strings.Contains(keyword, ": ") {
			out = append(out, keyword)
		}
	}
	return out, true, nil
}
