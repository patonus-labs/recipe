package recipe

import "time"

// Recipe is the extracted recipe.
//
// The zero value is a valid empty recipe; reading a Recipe concurrently is safe
// as long as no caller mutates it. A Recipe is a data value: copying it copies
// slice headers, map references, and rating pointers, so clone those values
// before independent mutation. Callers should use keyed literals because new
// fields may be added.
//
// Missing is authoritative for absence: it is sorted, deduplicated, and derived
// from the final field values. Warnings contains non-fatal extraction
// diagnostics and is empty when extraction was clean.
type Recipe struct {
	// Title is the normalized recipe title. Empty means absent.
	Title string
	// Description is the normalized recipe description. Empty means absent.
	Description string
	// Author is the recipe author, if the page exposes one.
	Author string
	// SiteName is the site or publication name.
	SiteName string
	// Language is the language declared by the page or schema.
	Language string
	// Host is the canonical registry host. It may differ from the host in
	// SourceURL when the scraper declares a canonical host.
	Host string
	// SourceURL is the caller-supplied source URL.
	SourceURL string
	// CanonicalURL is the resolved canonical URL, or empty when absent.
	CanonicalURL string
	// Image is the selected HTTP(S) or relative image URL. Active schemes
	// such as javascript: and data: are removed. Empty means absent.
	Image string

	// Ingredients is the flat, caller-owned ingredient list. Nil or empty
	// means absent; see Missing.
	Ingredients []string
	// Instructions is the flat upstream-compatible instruction list.
	Instructions []string
	// InstructionsStructured preserves sections, step names, tips, and step
	// images. It is caller-owned.
	InstructionsStructured []Instruction
	// IngredientGroups is the grouped ingredient view. It is caller-owned.
	IngredientGroups []IngredientGroup

	// Category is the upstream comma-joined category string.
	Category string
	// Categories is the category list. It is caller-owned.
	Categories []string
	// Cuisine is the recipe cuisine.
	Cuisine string
	// Yields is the recipe yield text.
	Yields string
	// PrepTime is the preparation duration. Zero means absent.
	PrepTime time.Duration
	// CookTime is the cooking duration. Zero means absent.
	CookTime time.Duration
	// TotalTime is the total duration. Zero means absent.
	TotalTime time.Duration
	// RatingValue is nil when no positive rating was provided.
	RatingValue *float64
	// RatingCount is nil when no rating count was provided.
	RatingCount *int
	// Nutrients maps normalized nutrient names to values. It is caller-owned;
	// nil or empty means absent.
	Nutrients map[string]string
	// Equipment is the site-specific equipment list. It is caller-owned.
	Equipment []string
	// Keywords is the keyword/tag list. It is caller-owned.
	Keywords []string
	// DietaryRestrictions is the dietary restriction list. It is caller-owned.
	DietaryRestrictions []string
	// CookingMethod is the recipe cooking method.
	CookingMethod string
	// Notes is the extracted notes list. It is caller-owned.
	Notes []string

	// Missing is the sorted, deduplicated set of fields that remain absent.
	// Callers should use slices.Contains rather than comparing order unless
	// they rely on the documented sorted order.
	Missing []Field
	// Warnings contains non-fatal diagnostics such as a site scraper error.
	// The format is human-readable and not a stable wire format.
	Warnings []string
}

// IngredientGroup is a named group of ingredients. Purpose is empty when the
// recipe has no group heading. Ingredients is caller-owned.
type IngredientGroup struct {
	// Purpose is the group heading, or empty for the ungrouped list.
	Purpose string
	// Ingredients is the group's caller-owned ingredient list.
	Ingredients []string
}

// InstructionKind classifies one structured instruction. The empty value is
// unclassified; extraction produces only Step or Tip.
type InstructionKind string

const (
	// InstructionKindStep is a normal recipe step.
	InstructionKindStep InstructionKind = "step"
	// InstructionKindTip is an advisory note or tip.
	InstructionKindTip InstructionKind = "tip"
)

// Instruction is the structured view of one recipe step. Instructions remains
// the flat upstream-compatible list; InstructionsStructured preserves the
// names, sections, tips, and step images that the flat list loses.
type Instruction struct {
	// Section is the enclosing section name, or empty.
	Section string
	// Name is the step name, or empty.
	Name string
	// Text is the step text.
	Text string
	// ImageURL is the step image URL, or empty.
	ImageURL string
	// Kind classifies the instruction as a step or tip.
	Kind InstructionKind
}

// Field identifies a recipe field in Missing diagnostics. The empty Field is
// invalid; values are stable diagnostic strings, not JSON keys.
type Field string

const (
	// FieldTitle identifies Recipe.Title.
	FieldTitle Field = "title"
	// FieldDescription identifies Recipe.Description.
	FieldDescription Field = "description"
	// FieldAuthor identifies Recipe.Author.
	FieldAuthor Field = "author"
	// FieldSiteName identifies Recipe.SiteName.
	FieldSiteName Field = "site_name"
	// FieldLanguage identifies Recipe.Language.
	FieldLanguage Field = "language"
	// FieldCanonicalURL identifies Recipe.CanonicalURL.
	FieldCanonicalURL Field = "canonical_url"
	// FieldImage identifies Recipe.Image.
	FieldImage Field = "image"
	// FieldIngredients identifies Recipe.Ingredients.
	FieldIngredients Field = "ingredients"
	// FieldInstructions identifies Recipe.Instructions.
	FieldInstructions Field = "instructions"
	// FieldCategories identifies Recipe.Category and Recipe.Categories.
	FieldCategories Field = "category"
	// FieldCuisine identifies Recipe.Cuisine.
	FieldCuisine Field = "cuisine"
	// FieldYields identifies Recipe.Yields.
	FieldYields Field = "yields"
	// FieldPrepTime identifies Recipe.PrepTime.
	FieldPrepTime Field = "prep_time"
	// FieldCookTime identifies Recipe.CookTime.
	FieldCookTime Field = "cook_time"
	// FieldTotalTime identifies Recipe.TotalTime.
	FieldTotalTime Field = "total_time"
	// FieldRatings identifies Recipe.RatingValue.
	FieldRatings Field = "ratings"
	// FieldRatingsCount identifies Recipe.RatingCount.
	FieldRatingsCount Field = "ratings_count"
	// FieldNutrients identifies Recipe.Nutrients.
	FieldNutrients Field = "nutrients"
	// FieldEquipment identifies Recipe.Equipment.
	FieldEquipment Field = "equipment"
	// FieldKeywords identifies Recipe.Keywords.
	FieldKeywords Field = "keywords"
	// FieldDiets identifies Recipe.DietaryRestrictions.
	FieldDiets Field = "dietary_restrictions"
	// FieldCookingMethod identifies Recipe.CookingMethod.
	FieldCookingMethod Field = "cooking_method"
	// FieldNotes identifies Recipe.Notes.
	FieldNotes Field = "notes"
	// FieldIngredientGroups identifies Recipe.IngredientGroups.
	FieldIngredientGroups Field = "ingredient_groups"
)
