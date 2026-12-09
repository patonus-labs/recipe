package recipe

import "time"

// Recipe is the extracted recipe. Fields that no extraction layer provided are
// listed in Missing. Zero values do not by themselves imply absence.
type Recipe struct {
	Title        string
	Description  string
	Author       string
	SiteName     string
	Language     string
	Host         string
	SourceURL    string
	CanonicalURL string
	Image        string

	Ingredients            []string
	Instructions           []string
	InstructionsStructured []Instruction
	IngredientGroups       []IngredientGroup

	Category            string
	Categories          []string
	Cuisine             string
	Yields              string
	PrepTime            time.Duration
	CookTime            time.Duration
	TotalTime           time.Duration
	RatingValue         *float64
	RatingCount         *int
	Nutrients           map[string]string
	Equipment           []string
	Keywords            []string
	DietaryRestrictions []string
	CookingMethod       string
	Notes               []string

	Missing  []Field
	Warnings []string
}

// IngredientGroup is a named group of ingredients. Purpose is empty when the
// recipe has no group heading.
type IngredientGroup struct {
	Purpose     string
	Ingredients []string
}

// InstructionKind classifies one structured instruction.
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
	Section  string
	Name     string
	Text     string
	ImageURL string
	Kind     InstructionKind
}

// Field identifies a recipe field in Missing diagnostics.
type Field string

const (
	FieldTitle            Field = "title"
	FieldDescription      Field = "description"
	FieldAuthor           Field = "author"
	FieldSiteName         Field = "site_name"
	FieldLanguage         Field = "language"
	FieldCanonicalURL     Field = "canonical_url"
	FieldImage            Field = "image"
	FieldIngredients      Field = "ingredients"
	FieldInstructions     Field = "instructions"
	FieldCategories       Field = "category"
	FieldCuisine          Field = "cuisine"
	FieldYields           Field = "yields"
	FieldPrepTime         Field = "prep_time"
	FieldCookTime         Field = "cook_time"
	FieldTotalTime        Field = "total_time"
	FieldRatings          Field = "ratings"
	FieldRatingsCount     Field = "ratings_count"
	FieldNutrients        Field = "nutrients"
	FieldEquipment        Field = "equipment"
	FieldKeywords         Field = "keywords"
	FieldDiets            Field = "dietary_restrictions"
	FieldCookingMethod    Field = "cooking_method"
	FieldNotes            Field = "notes"
	FieldIngredientGroups Field = "ingredient_groups"
)
