// Package model defines the eval JSON model and field vocabulary.
package model

import "time"

const (
	FieldTitle               = "title"
	FieldDescription         = "description"
	FieldAuthor              = "author"
	FieldSiteName            = "site_name"
	FieldLanguage            = "language"
	FieldCanonicalURL        = "canonical_url"
	FieldHost                = "host"
	FieldImage               = "image"
	FieldIngredients         = "ingredients"
	FieldInstructions        = "instructions"
	FieldInstructionsList    = "instructions_list"
	FieldIngredientGroups    = "ingredient_groups"
	FieldCategory            = "category"
	FieldCuisine             = "cuisine"
	FieldYields              = "yields"
	FieldPrepTime            = "prep_time"
	FieldCookTime            = "cook_time"
	FieldTotalTime           = "total_time"
	FieldRatings             = "ratings"
	FieldRatingsCount        = "ratings_count"
	FieldNutrients           = "nutrients"
	FieldEquipment           = "equipment"
	FieldKeywords            = "keywords"
	FieldDietaryRestrictions = "dietary_restrictions"
	FieldCookingMethod       = "cooking_method"
	FieldNotes               = "notes"
)

var Fields = []string{
	FieldTitle,
	FieldDescription,
	FieldAuthor,
	FieldSiteName,
	FieldLanguage,
	FieldCanonicalURL,
	FieldHost,
	FieldImage,
	FieldIngredients,
	FieldInstructions,
	FieldInstructionsList,
	FieldIngredientGroups,
	FieldCategory,
	FieldCuisine,
	FieldYields,
	FieldPrepTime,
	FieldCookTime,
	FieldTotalTime,
	FieldRatings,
	FieldRatingsCount,
	FieldNutrients,
	FieldEquipment,
	FieldKeywords,
	FieldDietaryRestrictions,
	FieldCookingMethod,
	FieldNotes,
}

var CoreFields = map[string]bool{
	FieldTitle:            true,
	FieldIngredients:      true,
	FieldInstructionsList: true,
	FieldImage:            true,
}

type Case struct {
	ID           string `json:"id"`
	Host         string `json:"host"`
	URL          string `json:"url"`
	HTMLPath     string `json:"html_path"`
	ExpectedPath string `json:"expected_path"`
	HTMLSHA256   string `json:"html_sha256,omitempty"`
}

type Settings struct {
	BestImageSelection bool     `json:"best_image_selection"`
	SuppressExceptions bool     `json:"suppress_exceptions"`
	Plugins            []string `json:"plugins"`
}

type Error struct {
	Type    string `json:"type"`
	Message string `json:"message"`
}

type Warning struct {
	Method   string `json:"method,omitempty"`
	Category string `json:"category"`
	Message  string `json:"message"`
}

type FieldResult struct {
	Implemented           bool    `json:"implemented"`
	ImplementedBy         *string `json:"implemented_by,omitempty"`
	Value                 any     `json:"value"`
	Error                 *Error  `json:"error"`
	DurationMS            float64 `json:"duration_ms"`
	RuntimeNotImplemented bool    `json:"runtime_not_implemented,omitempty"`
	ExpectedMatch         *bool   `json:"expected_match,omitempty"`
}

type BaselineCase struct {
	CaseID             string                 `json:"case_id"`
	Host               string                 `json:"host"`
	URL                string                 `json:"url"`
	HTMLPath           string                 `json:"html_path"`
	ExpectedPath       string                 `json:"expected_path"`
	HTMLSHA256         string                 `json:"html_sha256"`
	Expected           map[string]any         `json:"expected"`
	Settings           Settings               `json:"settings"`
	PythonClass        string                 `json:"python_class"`
	SupportedOnly      bool                   `json:"supported_only"`
	SchemaPresent      bool                   `json:"schema_present"`
	SchemaFormat       *string                `json:"schema_format"`
	OpenGraphPresent   bool                   `json:"opengraph_present"`
	BestImageSelection bool                   `json:"best_image_selection"`
	Fields             map[string]FieldResult `json:"fields"`
	Warnings           []Warning              `json:"warnings,omitempty"`
	Error              *Error                 `json:"error,omitempty"`
}

type PredictionField struct {
	Value      any     `json:"value"`
	Error      *Error  `json:"error"`
	DurationMS float64 `json:"duration_ms,omitempty"`
}

type Prediction struct {
	CaseID      string                     `json:"case_id,omitempty"`
	Host        string                     `json:"host,omitempty"`
	Fields      map[string]PredictionField `json:"fields"`
	Error       *Error                     `json:"error,omitempty"`
	DurationMS  float64                    `json:"duration_ms,omitempty"`
	Allocations int64                      `json:"allocations,omitempty"`
	Bytes       int64                      `json:"bytes,omitempty"`
}

type FixtureFile struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
	Bytes  int64  `json:"bytes"`
}

type FixtureLock struct {
	Repo     string        `json:"repo"`
	Commit   string        `json:"commit"`
	Root     string        `json:"root"`
	Files    []FixtureFile `json:"files"`
	Combined string        `json:"combined_sha256"`
}

type UpstreamLock struct {
	Repo            string `json:"repo"`
	Version         string `json:"version"`
	Commit          string `json:"commit"`
	FixtureRevision string `json:"fixture_revision"`
	FixtureRoot     string `json:"fixture_root"`
	Python          struct {
		Version     string `json:"version"`
		Environment string `json:"environment"`
	} `json:"python"`
	Settings Settings `json:"settings"`
}

type CaptureManifest struct {
	CapturedAt      time.Time    `json:"captured_at"`
	Upstream        UpstreamLock `json:"upstream"`
	PythonVersion   string       `json:"python_version"`
	LibraryVersion  string       `json:"library_version"`
	Cases           int          `json:"cases"`
	Fields          int          `json:"fields"`
	BaselineSHA256  string       `json:"baseline_sha256"`
	CasesSHA256     string       `json:"cases_sha256"`
	FixturesSHA256  string       `json:"fixtures_sha256"`
	DurationSeconds float64      `json:"duration_seconds"`
	BaselineFile    string       `json:"baseline_file"`
	PythonLock      string       `json:"python_lock"`
	Settings        Settings     `json:"settings"`
}

type SiteManifest struct {
	Upstream struct {
		Repo    string `json:"repo"`
		Commit  string `json:"commit"`
		Version string `json:"version"`
	} `json:"upstream"`
	Sites []Site `json:"sites"`
}

type Site struct {
	Hosts             []string `json:"hosts"`
	PythonClass       string   `json:"python_class"`
	PythonModule      string   `json:"python_module"`
	Fixtures          []string `json:"fixtures"`
	GoFile            string   `json:"go_file,omitempty"`
	Status            string   `json:"status"`
	ImplementedFields []string `json:"implemented_fields"`
	KnownBugs         []string `json:"known_bugs,omitempty"`
	Exceptions        []string `json:"exceptions,omitempty"`
	Owner             string   `json:"owner,omitempty"`
	PortedAt          string   `json:"ported_at,omitempty"`
	VerifiedAt        string   `json:"verified_at,omitempty"`
	Reason            string   `json:"reason,omitempty"`
	Review            string   `json:"review,omitempty"`
}

type BugFix struct {
	CaseID        string `json:"case_id"`
	Field         string `json:"field"`
	ExpectedValue any    `json:"expected_value"`
}

type Bug struct {
	ID             string   `json:"id"`
	Site           string   `json:"site"`
	PythonClass    string   `json:"python_class"`
	Fixture        string   `json:"fixture"`
	URL            string   `json:"url"`
	Field          string   `json:"field"`
	PythonValue    any      `json:"python_value"`
	ExpectedValue  any      `json:"expected_value"`
	Kind           string   `json:"kind"`
	Severity       string   `json:"severity"`
	Evidence       string   `json:"evidence"`
	DiscoveredBy   string   `json:"discovered_by"`
	DiscoveredAt   string   `json:"discovered_at"`
	UpstreamIssue  string   `json:"upstream_issue,omitempty"`
	BaselineCommit string   `json:"baseline_commit"`
	PortStatus     string   `json:"port_status"`
	PostPortAction string   `json:"post_port_action"`
	Cases          []string `json:"cases,omitempty"`
	Review         string   `json:"review,omitempty"`
	Fixes          []BugFix `json:"fixes,omitempty"`
}
