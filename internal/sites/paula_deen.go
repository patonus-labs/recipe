package sites

import (
	"errors"
	"regexp"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/normalize"
	"github.com/patonus-labs/recipe/internal/schema"
)

// PaulaDeen ports recipe_scrapers.PaulaDeen for pauladeen.com.
var paulaDeenScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"cuisine": func(ctx *Context) (any, bool, error) {
			value, err := paulaDeenCuisine(ctx)
			if err != nil {
				return nil, true, err
			}
			return value, true, nil
		},
		"description": func(ctx *Context) (any, bool, error) {
			return paulaDeenDescription(ctx), true, nil
		},
		"instructions": func(ctx *Context) (any, bool, error) {
			return paulaDeenInstructions(ctx), true, nil
		},
		"ratings": func(ctx *Context) (any, bool, error) {
			return paulaDeenRatings(ctx), true, nil
		},
	},
}

var paulaDeenTrailingSemicolon = regexp.MustCompile(`};\s*</script>`)

// paulaDeenSchema returns the schema data after applying the upstream custom
// schema repair: a trailing semicolon before </script> makes the JSON-LD
// invalid, so it is removed before parsing.
func paulaDeenSchema(ctx *Context) *schema.Data {
	if ctx == nil {
		return nil
	}
	if ctx.Schema != nil && ctx.Schema.Available() {
		return ctx.Schema
	}
	repaired := paulaDeenTrailingSemicolon.ReplaceAll(ctx.HTML, []byte("}</script>"))
	data, err := schema.Parse(repaired)
	if err != nil {
		return nil
	}
	ctx.Schema = data
	return data
}

func paulaDeenInstructions(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	steps := make([]string, 0)
	ctx.DOM.Selections("section.directions .directions__content p").Each(func(_ int, paragraph *goquery.Selection) {
		text := paragraph.Text()
		if strings.TrimSpace(text) == "" {
			return
		}
		steps = append(steps, normalize.String(text))
	})
	return strings.Join(steps, "\n")
}

func paulaDeenRatings(ctx *Context) any {
	data := paulaDeenSchema(ctx)
	if data == nil {
		return nil
	}
	rating, err := data.Ratings()
	if err != nil {
		return nil
	}
	return rating
}

func paulaDeenCuisine(ctx *Context) (string, error) {
	data := paulaDeenSchema(ctx)
	if data == nil {
		return "", errors.New("pauladeen: schema unavailable")
	}
	return data.Cuisine()
}

func paulaDeenDescription(ctx *Context) string {
	if ctx == nil {
		return ""
	}
	if ctx.DOM != nil {
		if element := ctx.DOM.Selection("div.full-description"); element != nil {
			return normalize.String(element.Text())
		}
	}
	if data := paulaDeenSchema(ctx); data != nil {
		if description, err := data.Description(); err == nil {
			return description
		}
	}
	return ""
}
