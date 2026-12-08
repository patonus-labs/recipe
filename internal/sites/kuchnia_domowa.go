package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/bestimage"
)

// KuchniaDomowa ports recipe_scrapers.KuchniaDomowa for kuchnia-domowa.pl.
var kuchniaDomowaScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"image": func(ctx *Context) (any, bool, error) {
			return kuchniaDomowaImage(ctx), true, nil
		},
		"instructions": func(ctx *Context) (any, bool, error) {
			return kuchniaDomowaInstructions(ctx), true, nil
		},
		"title": func(ctx *Context) (any, bool, error) {
			return kuchniaDomowaTitle(ctx), true, nil
		},
	},
}

func kuchniaDomowaTitle(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	return strings.TrimSpace(ctx.DOM.Text("h2"))
}

func kuchniaDomowaInstructions(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	items := ctx.DOM.Selections("div#recipe-instructions li")
	if items == nil {
		return ""
	}
	parts := make([]string, 0, items.Length())
	items.Each(func(_ int, item *goquery.Selection) {
		parts = append(parts, item.Text())
	})
	return strings.Join(parts, "\n")
}

func kuchniaDomowaImage(ctx *Context) string {
	if ctx == nil {
		return ""
	}
	raw := ""
	if ctx.DOM != nil {
		srcs := ctx.DOM.Attrs("img.article-img#article-img-1", "src")
		if len(srcs) > 1 && srcs[1] != "" {
			raw = "https:" + srcs[1]
		}
	}
	if raw == "" {
		raw = Attr(ctx, "meta[property='og:image']", "content")
	}
	if raw == "" {
		return ""
	}

	// recipe-scrapers' BestImagePlugin is enabled by default. Apply it here
	// because the site-specific image override runs after the generic image
	// selection in this library.
	var schemaImages []bestimage.Candidate
	if ctx.Schema != nil {
		for _, image := range ctx.Schema.Images() {
			schemaImages = append(schemaImages, bestimage.Candidate{
				URL: image.URL, Width: image.Width, Height: image.Height,
			})
		}
	}
	var metaImages []bestimage.Candidate
	if ctx.OpenGraph != nil {
		for _, image := range ctx.OpenGraph.Images() {
			metaImages = append(metaImages, bestimage.Candidate{
				URL: image.URL, Width: image.Width, Height: image.Height, Source: image.Source,
			})
		}
	}
	return bestimage.Select(raw, schemaImages, metaImages, true, ctx.URL)
}
