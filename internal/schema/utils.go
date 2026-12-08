package schema

import "github.com/patonus-labs/recipe/internal/normalize"

func getMinutes(value any) (int, bool) {
	minutes, ok, err := normalize.Minutes(value)
	if err != nil || !ok {
		return 0, false
	}
	return minutes, true
}

func getYields(value any) (string, error) {
	return normalize.Yields(value)
}

func formatDietName(value any) string {
	name, ok := normalize.DietName(value)
	if !ok {
		return ""
	}
	return name
}

func csvToTags(text string) []string {
	return normalize.CSVTags(text, false)
}

func normalizeString(value string) string {
	return normalize.String(value)
}
