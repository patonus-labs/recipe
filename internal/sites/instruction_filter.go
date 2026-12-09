package sites

import (
	"strings"

	"github.com/patonus-labs/recipe/internal/schema"
)

// noiseSubstrings mirror rcpr's instruction noise filter. These are blog
// chrome and calls to action that appear inside article-shaped instruction
// containers.
var noiseSubstrings = []string{
	"leave a comment",
	"leave a review",
	"rate this recipe",
	"print recipe",
	"smacznego",
	"sprawdź też mój przepis",
	"wypróbuj też mój przepis",
	"zobacz też koniecznie przepis",
	"polecam też przepis na",
	"zapraszam po mój",
	"piszcie z czym",
	"jakie są twoje ulubione",
	"zostaw komentarz",
	"dodaj komentarz",
	"oceń przepis",
	"wydrukuj przepis",
	"drukuj przepis",
	"podziel się przepisem",
	"udostępnij przepis",
}

// filterNoiseSteps removes short instruction-shaped blocks that match the
// rcpr noise patterns. It never filters when that would leave no steps.
func filterNoiseSteps(steps []schema.Instruction) []schema.Instruction {
	filtered := make([]schema.Instruction, 0, len(steps))
	for _, step := range steps {
		if len(step.Text) < 200 {
			lower := strings.ToLower(step.Text)
			noise := false
			for _, pattern := range noiseSubstrings {
				if strings.Contains(lower, pattern) {
					noise = true
					break
				}
			}
			if noise {
				continue
			}
		}
		filtered = append(filtered, step)
	}
	if len(filtered) == 0 {
		return steps
	}
	return filtered
}
