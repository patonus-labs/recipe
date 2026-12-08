package sites

import "strings"

// BongEats ports recipe_scrapers.BongEats for bongeats.com.
var bongEatsScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"site_name": func(*Context) (any, bool, error) {
			return "Bong Eats", true, nil
		},
		"ingredients": func(ctx *Context) (any, bool, error) {
			return Texts(ctx, ".recipe-ingredients ul li"), true, nil
		},
		"instructions": func(ctx *Context) (any, bool, error) {
			return strings.Join(Texts(ctx, ".recipe-process ol li"), "\n"), true, nil
		},
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return Grouped(ctx, ".recipe-ingredients h3", ".recipe-ingredients ul li")
		},
	},
}
