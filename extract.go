package recipe

import (
	"fmt"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/patonus-labs/recipe/internal/bestimage"
	"github.com/patonus-labs/recipe/internal/dom"
	"github.com/patonus-labs/recipe/internal/grouping"
	"github.com/patonus-labs/recipe/internal/host"
	"github.com/patonus-labs/recipe/internal/instruction"
	"github.com/patonus-labs/recipe/internal/notes"
	"github.com/patonus-labs/recipe/internal/opengraph"
	"github.com/patonus-labs/recipe/internal/plugins"
	"github.com/patonus-labs/recipe/internal/schema"
	"github.com/patonus-labs/recipe/internal/sites"
)

func validateSourceURL(sourceURL string) error {
	if sourceURL == "" {
		return nil
	}
	if _, err := host.Host(sourceURL); err != nil {
		return fmt.Errorf("%w: %s", ErrInvalidURL, err.Error())
	}
	return validateSourceScheme(sourceURL)
}

func validateSourceScheme(sourceURL string) error {
	parsed, err := url.Parse(sourceURL)
	if err != nil {
		return fmt.Errorf("%w: %s", ErrInvalidURL, err.Error())
	}
	if parsed.Scheme == "" {
		return nil
	}
	if strings.EqualFold(parsed.Scheme, "http") || strings.EqualFold(parsed.Scheme, "https") {
		return nil
	}
	return fmt.Errorf("%w: unsupported scheme %q", ErrInvalidURL, parsed.Scheme)
}

func extract(htmlBytes []byte, sourceURL string, cfg config) (*Recipe, error) {
	var hostname string
	if sourceURL != "" {
		parsed, err := host.Host(sourceURL)
		if err != nil {
			return nil, fmt.Errorf("%w: %s", ErrInvalidURL, err.Error())
		}
		if err := validateSourceScheme(sourceURL); err != nil {
			return nil, err
		}
		hostname = parsed
	}
	siteInfo, hasSite := sites.Lookup(hostname)
	if cfg.supportedOnly && hostname != "" && !hasSite {
		return nil, ErrUnsupportedSite
	}

	doc, err := dom.ParseFiltered(htmlBytes)
	if err != nil {
		return nil, fmt.Errorf("%w: %s", ErrNotFound, err.Error())
	}
	canonical := canonicalURL(doc, sourceURL)
	language := htmlLanguage(doc)

	schemaMode := schema.DefaultMode
	if site, ok := sites.Lookup(hostname); ok {
		schemaMode = schema.Mode(site.SchemaMode)
	}
	schemaData, err := schema.ParseModeDocument(htmlBytes, doc, schemaMode)
	if err != nil {
		return nil, fmt.Errorf("%w: %s", ErrNotFound, err.Error())
	}
	og, err := opengraph.ParseDocument(doc, sourceURL)
	var warnings []string
	if err != nil {
		og = nil
		warnings = append(warnings, "opengraph: "+err.Error())
	}

	reportedHost := hostname
	if site, ok := sites.Lookup(hostname); ok && site.CanonicalHost != "" {
		reportedHost = site.CanonicalHost
	}
	out := &Recipe{
		SourceURL:    sourceURL,
		Host:         reportedHost,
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
	case hasSite && siteInfo.Scraper != nil:
		// A supported site scraper may return fields even when the page has no
		// schema.org recipe data. Initialize string fields as unavailable so
		// site overrides and OpenGraph fallbacks control what is reported.
		for _, field := range []Field{
			FieldTitle, FieldDescription, FieldAuthor, FieldSiteName, FieldImage,
			FieldCategories, FieldCuisine, FieldYields, FieldCookingMethod,
		} {
			missing[field] = true
		}
		if out.Language == "" {
			missing[FieldLanguage] = true
		}
		if og != nil {
			if value, err := og.SiteName(); err == nil {
				out.SiteName = value
				delete(missing, FieldSiteName)
			}
			out.Image = chooseBestImage("", nil, og, cfg.bestImage, sourceURL)
			if out.Image != "" {
				delete(missing, FieldImage)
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

	applySite(out, hostname, htmlBytes, sourceURL, doc, schemaData, og, missing)
	warnings = append(warnings, out.Warnings...)
	if cfg.bestImage && hasSite && !siteInfo.SkipBestImage && siteImplements(siteInfo, "image") && !missing[FieldImage] {
		// Upstream decorates the site image method with BestImagePlugin, so the
		// site value competes with schema and OpenGraph candidates rather than
		// replacing the selected image.
		out.Image = chooseBestImage(out.Image, schemaData, og, true, sourceURL)
		if out.Image == "" {
			missing[FieldImage] = true
		}
	}
	out.Title = plugins.NormalizeTitle(out.Title)
	out.Ingredients = plugins.StripValues(out.Ingredients)
	if out.Instructions != nil {
		out.Instructions = plugins.StripValues(splitInstructions(strings.Join(out.Instructions, "\n")))
	}
	if len(out.InstructionsStructured) == 0 {
		out.InstructionsStructured = structuredInstructionsFromFlat(out.Instructions)
	}
	if out.Ingredients != nil && (!hasSite || !siteImplements(siteInfo, "ingredient_groups")) {
		groups, err := grouping.DefaultDocument(out.Ingredients, doc)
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
			warnings = append(warnings, "grouping: "+err.Error())
		}
	}
	if !hasSite || !siteImplements(siteInfo, "notes") {
		out.Notes = []string{}
		if extracted, err := notes.ExtractDocument(doc); err == nil {
			out.Notes = extracted
		} else {
			warnings = append(warnings, "notes: "+err.Error())
		}
	}
	out.Image = sanitizeURL(out.Image)
	out.CanonicalURL = sanitizeURL(out.CanonicalURL)
	out.Warnings = warnings
	out.Missing = finalizeMissing(out)
	if cfg.requireComplete && (len(out.Ingredients) == 0 || len(out.Instructions) == 0) {
		return out, &IncompleteError{Missing: append([]Field(nil), out.Missing...)}
	}
	return out, nil
}

func applySite(out *Recipe, hostname string, htmlBytes []byte, sourceURL string, doc *dom.Document, schemaData *schema.Data, og *opengraph.Data, missing map[Field]bool) {
	site, ok := sites.Lookup(hostname)
	if !ok || site.Scraper == nil {
		return
	}
	out.Warnings = nil
	ctx := &sites.Context{
		HTML:        htmlBytes,
		URL:         sourceURL,
		DOM:         doc,
		Schema:      schemaData,
		OpenGraph:   og,
		Ingredients: out.Ingredients,
		Cache:       map[string]any{},
	}
	apply := func(field string) {
		if field == "host" {
			return
		}
		fn := site.Scraper.Fields[field]
		if fn == nil {
			return
		}
		value, handled, err := fn(ctx)
		if !handled {
			return
		}
		if err != nil {
			out.Warnings = append(out.Warnings, field+": "+err.Error())
			clearSiteField(out, field)
			missing[Field(field)] = true
			return
		}
		if setSiteField(out, field, value) {
			delete(missing, Field(field))
			if field == "ingredients" {
				ctx.Ingredients = out.Ingredients
			}
		} else {
			out.Warnings = append(out.Warnings, field+": unsupported value type")
		}
	}
	for _, field := range site.Implemented {
		if field != "ingredient_groups" {
			apply(field)
		}
	}
	apply("ingredient_groups")
}

func siteImplements(site sites.Site, field string) bool {
	return slices.Contains(site.Implemented, field)
}

func setSiteField(out *Recipe, field string, value any) bool {
	switch field {
	case "title":
		out.Title = asString(value)
	case "description":
		out.Description = asString(value)
	case "author":
		out.Author = asString(value)
	case "site_name":
		out.SiteName = asString(value)
	case "language":
		out.Language = asString(value)
	case "canonical_url":
		out.CanonicalURL = asString(value)
	case "image":
		out.Image = asString(value)
	case "category":
		switch v := value.(type) {
		case []string:
			out.Categories = append([]string(nil), v...)
			out.Category = strings.Join(v, ", ")
		default:
			out.Category = asString(value)
			if out.Category == "" {
				out.Categories = nil
			} else {
				out.Categories = []string{out.Category}
			}
		}
	case "cuisine":
		out.Cuisine = asString(value)
	case "yields":
		out.Yields = asString(value)
	case "cooking_method":
		out.CookingMethod = asString(value)
	case "ingredients":
		out.Ingredients = asStrings(value)
	case "instructions":
		switch v := value.(type) {
		case []schema.Instruction:
			out.InstructionsStructured = structuredFromSchema(v)
			out.Instructions = structuredTexts(out.InstructionsStructured)
		case string:
			out.Instructions = splitInstructions(v)
			out.InstructionsStructured = nil
		case []string:
			out.Instructions = v
			out.InstructionsStructured = nil
		case []any:
			out.Instructions = asStrings(v)
			out.InstructionsStructured = nil
		}
	case "instructions_list":
		out.Instructions = asStrings(value)
		out.InstructionsStructured = nil
	case "equipment":
		out.Equipment = asStrings(value)
	case "keywords":
		out.Keywords = asStrings(value)
	case "dietary_restrictions":
		out.DietaryRestrictions = asStrings(value)
	case "notes":
		out.Notes = asStrings(value)
	case "prep_time":
		out.PrepTime = minutesDuration(value)
	case "cook_time":
		out.CookTime = minutesDuration(value)
	case "total_time":
		out.TotalTime = minutesDuration(value)
	case "ratings":
		if number, ok := asFloat(value); ok {
			out.RatingValue = &number
		}
	case "ratings_count":
		if number, ok := asInt(value); ok {
			out.RatingCount = &number
		}
	case "nutrients":
		if value == nil {
			out.Nutrients = nil
		} else if nutrients, ok := value.(map[string]string); ok {
			out.Nutrients = nutrients
		} else if nutrients, ok := value.(map[string]any); ok {
			out.Nutrients = map[string]string{}
			for key, item := range nutrients {
				out.Nutrients[key] = asString(item)
			}
		}
	case "ingredient_groups":
		switch groups := value.(type) {
		case []grouping.Group:
			out.IngredientGroups = make([]IngredientGroup, 0, len(groups))
			for _, group := range groups {
				out.IngredientGroups = append(out.IngredientGroups, IngredientGroup{Purpose: group.Purpose, Ingredients: append([]string(nil), group.Ingredients...)})
			}
		case []IngredientGroup:
			out.IngredientGroups = groups
		}
	default:
		return false
	}
	return true
}

func clearSiteField(out *Recipe, field string) {
	switch field {
	case "title":
		out.Title = ""
	case "description":
		out.Description = ""
	case "author":
		out.Author = ""
	case "site_name":
		out.SiteName = ""
	case "language":
		out.Language = ""
	case "canonical_url":
		out.CanonicalURL = ""
	case "image":
		out.Image = ""
	case "category":
		out.Category = ""
		out.Categories = nil
	case "cuisine":
		out.Cuisine = ""
	case "yields":
		out.Yields = ""
	case "cooking_method":
		out.CookingMethod = ""
	case "ingredients":
		out.Ingredients = nil
	case "instructions", "instructions_list":
		out.Instructions = nil
		out.InstructionsStructured = nil
	case "equipment":
		out.Equipment = nil
	case "keywords":
		out.Keywords = nil
	case "dietary_restrictions":
		out.DietaryRestrictions = nil
	case "notes":
		out.Notes = nil
	case "prep_time":
		out.PrepTime = 0
	case "cook_time":
		out.CookTime = 0
	case "total_time":
		out.TotalTime = 0
	case "ratings":
		out.RatingValue = nil
	case "ratings_count":
		out.RatingCount = nil
	case "nutrients":
		out.Nutrients = nil
	case "ingredient_groups":
		out.IngredientGroups = nil
	}
}

func asString(value any) string {
	if value == nil {
		return ""
	}
	if text, ok := value.(string); ok {
		return text
	}
	return fmt.Sprint(value)
}

func asStrings(value any) []string {
	switch v := value.(type) {
	case []string:
		return v
	case []any:
		out := make([]string, 0, len(v))
		for _, item := range v {
			out = append(out, asString(item))
		}
		return out
	case string:
		return []string{v}
	default:
		return nil
	}
}

func asFloat(value any) (float64, bool) {
	switch v := value.(type) {
	case float64:
		return v, true
	case int:
		return float64(v), true
	default:
		return 0, false
	}
}

func asInt(value any) (int, bool) {
	switch v := value.(type) {
	case int:
		return v, true
	case float64:
		return int(v), true
	default:
		return 0, false
	}
}

func minutesDuration(value any) time.Duration {
	if minutes, ok := asInt(value); ok {
		return time.Duration(minutes) * time.Minute
	}
	return 0
}

func fillFromSchema(out *Recipe, data *schema.Data, missing map[Field]bool) {
	setStringResult(FieldTitle, out, missing, data.Title)
	setStringResult(FieldDescription, out, missing, data.Description)
	setStringResult(FieldAuthor, out, missing, data.Author)
	setStringResult(FieldCategories, out, missing, data.Category)
	out.Categories = data.Categories()
	setStringResult(FieldCuisine, out, missing, data.Cuisine)
	setStringResult(FieldYields, out, missing, data.Yields)
	setStringResult(FieldCookingMethod, out, missing, data.CookingMethod)

	out.Ingredients = data.Ingredients()
	if out.Ingredients == nil {
		missing[FieldIngredients] = true
	}
	instructions := data.Instructions()
	out.Instructions = splitInstructions(instructions)
	if data.NeedsStructuredInstructions() {
		out.InstructionsStructured = structuredFromSchema(data.StructuredInstructions())
	}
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
	image := chooseBestImage(primary, data, og, best, out.SourceURL)
	if image == "" {
		missing[FieldImage] = true
		return
	}
	out.Image = image
}

// chooseBestImage applies the upstream BestImagePlugin semantics to primary,
// schema images, and OpenGraph image metadata.
func chooseBestImage(primary string, data *schema.Data, og *opengraph.Data, best bool, baseURL string) string {
	if !best {
		return primary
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
	var schemaImages []bestimage.Candidate
	if data != nil {
		images := data.Images()
		schemaImages = make([]bestimage.Candidate, 0, len(images))
		for _, image := range images {
			schemaImages = append(schemaImages, bestimage.Candidate{URL: image.URL, Width: image.Width, Height: image.Height})
		}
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
	return bestimage.Select(primary, schemaImages, metaImages, best, baseURL)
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
	href := doc.CanonicalHref()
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
	if base.Scheme == "" {
		return href
	}
	return base.ResolveReference(relative).String()
}

func htmlLanguage(doc *dom.Document) string {
	if root := doc.RootElement(); root != nil {
		return dom.NodeAttr(root, "lang")
	}
	return ""
}

func structuredFromSchema(values []schema.Instruction) []Instruction {
	if len(values) == 0 {
		return nil
	}
	out := make([]Instruction, 0, len(values))
	for _, value := range values {
		kind := InstructionKind(value.Kind)
		if kind == "" {
			kind = InstructionKindStep
		}
		out = append(out, Instruction{
			Section:  value.Section,
			Name:     value.Name,
			Text:     value.Text,
			ImageURL: value.ImageURL,
			Kind:     kind,
		})
	}
	return out
}

func structuredTexts(values []Instruction) []string {
	if len(values) == 0 {
		return nil
	}
	out := make([]string, 0, len(values))
	for _, value := range values {
		if value.Text != "" {
			out = append(out, value.Text)
		}
	}
	return out
}

func structuredInstructionsFromFlat(values []string) []Instruction {
	if len(values) == 0 {
		return nil
	}
	out := make([]Instruction, 0, len(values))
	kinds := make([]instruction.Kind, 0, len(values))
	for _, value := range values {
		if value == "" {
			continue
		}
		kind := instruction.Classify(value)
		out = append(out, Instruction{Text: value, Kind: InstructionKind(kind)})
		kinds = append(kinds, kind)
	}
	if len(out) == 0 {
		return nil
	}
	instruction.EnsureStep(kinds)
	for i := range out {
		out[i].Kind = InstructionKind(kinds[i])
	}
	return out
}

// sanitizeURL rejects active/non-web schemes in output URL fields. Relative
// URLs are preserved because callers may resolve them against SourceURL.
func sanitizeURL(raw string) string {
	if raw == "" {
		return ""
	}
	parsed, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	switch strings.ToLower(parsed.Scheme) {
	case "", "http", "https":
		return raw
	default:
		return ""
	}
}

// finalizeMissing derives Missing from the actual result rather than from
// path-specific markers. Zero values are defined as absent here; Notes is also
// derived from its extracted list. This keeps Missing authoritative for both
// callers and IncompleteError.
func finalizeMissing(out *Recipe) []Field {
	missing := map[Field]bool{}
	if out.Title == "" {
		missing[FieldTitle] = true
	}
	if out.Description == "" {
		missing[FieldDescription] = true
	}
	if out.Author == "" {
		missing[FieldAuthor] = true
	}
	if out.SiteName == "" {
		missing[FieldSiteName] = true
	}
	if out.Language == "" {
		missing[FieldLanguage] = true
	}
	if out.CanonicalURL == "" {
		missing[FieldCanonicalURL] = true
	}
	if out.Image == "" {
		missing[FieldImage] = true
	}
	if len(out.Ingredients) == 0 {
		missing[FieldIngredients] = true
	}
	if len(out.Instructions) == 0 {
		missing[FieldInstructions] = true
	}
	if out.Category == "" {
		missing[FieldCategories] = true
	}
	if out.Cuisine == "" {
		missing[FieldCuisine] = true
	}
	if out.Yields == "" {
		missing[FieldYields] = true
	}
	if out.PrepTime == 0 {
		missing[FieldPrepTime] = true
	}
	if out.CookTime == 0 {
		missing[FieldCookTime] = true
	}
	if out.TotalTime == 0 {
		missing[FieldTotalTime] = true
	}
	if out.RatingValue == nil {
		missing[FieldRatings] = true
	}
	if out.RatingCount == nil {
		missing[FieldRatingsCount] = true
	}
	if len(out.Nutrients) == 0 {
		missing[FieldNutrients] = true
	}
	if len(out.Equipment) == 0 {
		missing[FieldEquipment] = true
	}
	if len(out.Keywords) == 0 {
		missing[FieldKeywords] = true
	}
	if len(out.DietaryRestrictions) == 0 {
		missing[FieldDiets] = true
	}
	if out.CookingMethod == "" {
		missing[FieldCookingMethod] = true
	}
	if len(out.Notes) == 0 {
		missing[FieldNotes] = true
	}
	if len(out.IngredientGroups) == 0 {
		missing[FieldIngredientGroups] = true
	}
	return sortedMissing(missing)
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
		FieldTotalTime, FieldRatings, FieldRatingsCount, FieldNutrients, FieldEquipment, FieldKeywords,
		FieldDiets, FieldCookingMethod, FieldNotes, FieldIngredientGroups,
	} {
		if set[field] {
			out = append(out, field)
		}
	}
	return out
}
