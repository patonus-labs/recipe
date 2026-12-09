// Package instruction classifies structured recipe instruction steps.
package instruction

import (
	"regexp"
	"strings"
)

// Kind classifies one instruction. The empty value means unclassified.
type Kind string

const (
	Step Kind = "step"
	Tip  Kind = "tip"
)

// tipLabelPattern matches an explicit tip/note label at the very start of a
// block, followed by a colon. It mirrors rcpr's classifier: the label must be
// followed by a non-empty body, and imperative uses such as "Tip the noodles"
// stay steps.
var tipLabelPattern = regexp.MustCompile(
	`(?i)^\s*(?:[-*•]+\s*)?(?:\*\*|__|\*|_)?` +
		`(?:cook['’]s\s+note|chef['’]s\s+note|pro\s+tip|dobra\s+rada|` +
		`porada(?:\s+szefa)?|porady|wskazówka|wskazówki|rada|ciekawostka|` +
		`tips|tip|notes|note|do\s+ahead|make[-\s]?ahead(?:\s+tips)?|` +
		`storage(?:\s+information)?)` +
		`\s*(?:\*\*|__|\*|_)?\s*[:：]`,
)

// Classify returns Tip only for an explicit label at the start of the text
// with a non-empty body. Everything else is Step.
func Classify(text string) Kind {
	loc := tipLabelPattern.FindStringIndex(text)
	if loc == nil {
		return Step
	}
	if strings.TrimSpace(text[loc[1]:]) == "" {
		return Step
	}
	return Tip
}

// EnsureStep keeps a recipe from consisting only of tips. Unclassified steps
// are classified first; if the result has no step, every instruction becomes a
// step.
func EnsureStep(kinds []Kind) {
	anyStep := false
	for _, kind := range kinds {
		if kind != Tip {
			anyStep = true
			break
		}
	}
	if anyStep {
		return
	}
	for i := range kinds {
		kinds[i] = Step
	}
}
