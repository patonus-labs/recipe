package recipe

import (
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/patonus-labs/recipe/internal/bestimage"
	"github.com/patonus-labs/recipe/internal/dom"
	"github.com/patonus-labs/recipe/internal/grouping"
	"github.com/patonus-labs/recipe/internal/host"
	"github.com/patonus-labs/recipe/internal/notes"
	"github.com/patonus-labs/recipe/internal/opengraph"
	"github.com/patonus-labs/recipe/internal/plugins"
	"github.com/patonus-labs/recipe/internal/schema"
	"github.com/patonus-labs/recipe/internal/sites"
)

func extract(htmlBytes []byte, sourceURL string, cfg config) (*Recipe, error) {
	var hostname string
	if sourceURL != "" {
		parsed, err := host.Host(sourceURL)
		if err != nil {
			return nil, fmt.Errorf("%w: %w", ErrInvalidURL, err)
		}
		hostname = parsed
	}
	if cfg.supportedOnly && hostname != "" {
		return nil, ErrUnsupportedSite
	}

	doc, err := dom.Parse(htmlBytes)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrNotFound, err)
	}
	canonical := canonicalURL(doc, sourceURL)
	language := htmlLanguage(doc)

	schemaMode := schema.DefaultMode
	if site, ok := sites.Lookup(hostname); ok {
		schemaMode = schema.Mode(site.SchemaMode)
	}
	schemaData, err := schema.ParseMode(htmlBytes, schemaMode)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrNotFound, err)
	}
	og, err := opengraph.Parse(htmlBytes, sourceURL)
	if err != nil {
		og = nil
	}

	out := &Recipe{
		SourceURL:    sourceURL,
		Host:         hostname,
		CanonicalURL: canonical,
		Language:     language,
	}
	missing := map[Field]bool{}

	switch {
	case schemaData.Available():
		fillFromSchema(out, schemaData, missing)
		fillSiteName(out, schemaData, og, missing)
		fillImage(out, schemaData, og, cfg.bestImage, missing)
		if out.Language == "" {
			if value, err := schemaData.Language(); err == nil {
				out.Language = value
			} else {
				missing[FieldLanguage] = true
			}
		}
	case cfg.simpleOpenGraph:
		fillFromOpenGraph(out, og, missing)
		if out.Title == "" && out.Description == "" && out.Image == "" {
			return nil, ErrNotFound
		}
	default:
		return nil, ErrNotFound
	}

	out.Title = plugins.NormalizeTitle(out.Title)
	out.Ingredients = plugins.StripValues(out.Ingredients)
	if out.Instructions != nil {
		out.Instructions = plugins.StripValues(splitInstructions(strings.Join(out.Instructions, "\n")))
	}
	if out.Ingredients != nil {
		groups, err := grouping.Default(out.Ingredients, htmlBytes)
		if err == nil {
			out.IngredientGroups = make([]IngredientGroup, 0, len(groups))
			for _, group := range groups {
				out.IngredientGroups = append(out.IngredientGroups, IngredientGroup{
					Purpose:     group.Purpose,
					Ingredients: append([]string(nil), group.Ingredients...),
				})
			}
		} else {
			out.IngredientGroups = []IngredientGroup{{Ingredients: append([]string(nil), out.Ingredients...)}}
		}
	}
	out.Notes = []string{}
	if extracted, err := notes.Extract(htmlBytes); err == nil {
		out.Notes = extracted
	}
	delete(missing, FieldNotes)
	out.Missing = sortedMissing(missing)
	if cfg.requireComplete && (len(out.Ingredients) == 0 || len(out.Instructions) == 0) {
		return out, &IncompleteError{Missing: out.Missing}
	}
	return out, nil
}

func fillFromSchema(out *Recipe, data *schema.Data, missing map[Field]bool) {
	setStringResult(FieldTitle, out, missing, data.Title)
	setStringResult(FieldDescription, out, missing, data.Description)
	setStringResult(FieldAuthor, out, missing, data.Author)
	setStringResult(FieldCategories, out, missing, data.Category)
	setStringResult(FieldCuisine, out, missing, data.Cuisine)
	setStringResult(FieldYields, out, missing, data.Yields)
	setStringResult(FieldCookingMethod, out, missing, data.CookingMethod)

	out.Ingredients = data.Ingredients()
	if out.Ingredients == nil {
		missing[FieldIngredients] = true
	}
	instructions := data.Instructions()
	out.Instructions = splitInstructions(instructions)
	if len(out.Instructions) == 0 {
		missing[FieldInstructions] = true
	}
	out.Nutrients = data.Nutrients()
	if len(out.Nutrients) == 0 {
		missing[FieldNutrients] = true
	}
	if keywords, err := data.Keywords(); err == nil {
		out.Keywords = keywords
	} else {
		missing[FieldKeywords] = true
	}
	if diets, err := data.DietaryRestrictions(); err == nil {
		out.DietaryRestrictions = diets
	} else {
		missing[FieldDiets] = true
	}
	if rating, err := data.Ratings(); err == nil {
		out.RatingValue = &rating
	} else {
		missing[FieldRatings] = true
	}
	if count, err := data.RatingsCount(); err == nil {
		out.RatingCount = &count
	} else {
		missing[FieldRatings] = true
	}
	if minutes, err := data.TotalTime(); err == nil {
		out.TotalTime = time.Duration(minutes) * time.Minute
	} else {
		missing[FieldTotalTime] = true
	}
	if minutes, err := data.PrepTime(); err == nil {
		out.PrepTime = time.Duration(minutes) * time.Minute
	} else {
		missing[FieldPrepTime] = true
	}
	if minutes, err := data.CookTime(); err == nil {
		out.CookTime = time.Duration(minutes) * time.Minute
	} else {
		missing[FieldCookTime] = true
	}
	out.Equipment = nil
	missing[FieldEquipment] = true
	out.Notes = nil
}

func setStringResult(field Field, out *Recipe, missing map[Field]bool, get func() (string, error)) {
	value, err := get()
	if err != nil {
		missing[field] = true
		return
	}
	switch field {
	case FieldTitle:
		out.Title = value
	case FieldDescription:
		out.Description = value
	case FieldAuthor:
		out.Author = value
	case FieldCategories:
		out.Category = value
	case FieldCuisine:
		out.Cuisine = value
	case FieldYields:
		out.Yields = value
	case FieldCookingMethod:
		out.CookingMethod = value
	}
}

func fillSiteName(out *Recipe, data *schema.Data, og *opengraph.Data, missing map[Field]bool) {
	if value, err := data.SiteName(); err == nil {
		out.SiteName = value
		return
	}
	if og != nil {
		if value, err := og.SiteName(); err == nil {
			out.SiteName = value
			return
		}
	}
	missing[FieldSiteName] = true
}

func fillImage(out *Recipe, data *schema.Data, og *opengraph.Data, best bool, missing map[Field]bool) {
	primary, err := data.Image()
	if err != nil {
		primary = ""
	}
	ogImage := ""
	if og != nil {
		if value, err := og.Image(); err == nil {
			ogImage = value
		}
	}
	if primary == "" {
		primary = ogImage
	}
	images := data.Images()
	schemaImages := make([]bestimage.Candidate, 0, len(images))
	for _, image := range images {
		schemaImages = append(schemaImages, bestimage.Candidate{URL: image.URL, Width: image.Width, Height: image.Height})
	}
	metaImages := make([]bestimage.Candidate, 0)
	if og != nil {
		for _, image := range og.Images() {
			metaImages = append(metaImages, bestimage.Candidate{
				URL: image.URL, Width: image.Width, Height: image.Height, Source: image.Source,
			})
		}
	}
	if len(metaImages) == 0 && ogImage != "" {
		metaImages = append(metaImages, bestimage.Candidate{URL: ogImage})
	}
	image := bestimage.Select(primary, schemaImages, metaImages, best, out.SourceURL)
	if image == "" {
		missing[FieldImage] = true
		return
	}
	out.Image = image
}

func fillFromOpenGraph(out *Recipe, og *opengraph.Data, missing map[Field]bool) {
	if og == nil {
		missing[FieldTitle] = true
		missing[FieldDescription] = true
		missing[FieldImage] = true
		missing[FieldSiteName] = true
		return
	}
	if value, err := og.Title(); err == nil {
		out.Title = value
	} else {
		missing[FieldTitle] = true
	}
	if value, err := og.Description(); err == nil {
		out.Description = value
	} else {
		missing[FieldDescription] = true
	}
	if value, err := og.Image(); err == nil {
		out.Image = value
	} else {
		missing[FieldImage] = true
	}
	if value, err := og.SiteName(); err == nil {
		out.SiteName = value
	} else {
		missing[FieldSiteName] = true
	}
	missing[FieldIngredients] = true
	missing[FieldInstructions] = true
}

func splitInstructions(value string) []string {
	if value == "" {
		return nil
	}
	lines := strings.Split(value, "\n")
	out := make([]string, 0, len(lines))
	for _, line := range lines {
		if line != "" {
			out = append(out, line)
		}
	}
	return out
}

func canonicalURL(doc *dom.Document, sourceURL string) string {
	href := doc.Attr("link[rel='canonical']", "href")
	if href == "" {
		return sourceURL
	}
	base, err := url.Parse(sourceURL)
	if err != nil {
		return href
	}
	relative, err := url.Parse(href)
	if err != nil {
		return href
	}
	return base.ResolveReference(relative).String()
}

func htmlLanguage(doc *dom.Document) string {
	if value := doc.Attr("html", "lang"); value != "" {
		return value
	}
	return ""
}

func sortedMissing(set map[Field]bool) []Field {
	if len(set) == 0 {
		return nil
	}
	out := make([]Field, 0, len(set))
	for _, field := range []Field{
		FieldTitle, FieldDescription, FieldAuthor, FieldSiteName, FieldLanguage,
		FieldCanonicalURL, FieldImage, FieldIngredients, FieldInstructions,
		FieldCategories, FieldCuisine, FieldYields, FieldPrepTime, FieldCookTime,
		FieldTotalTime, FieldRatings, FieldNutrients, FieldEquipment, FieldKeywords,
		FieldDiets, FieldCookingMethod, FieldNotes, FieldIngredientGroups,
	} {
		if set[field] {
			out = append(out, field)
		}
	}
	return out
}
