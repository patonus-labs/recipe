package grouping

import (
	"errors"
	"html"
	"regexp"
	"strings"
)

// ErrNoTargets is returned by BestMatch when no target strings are provided.
var ErrNoTargets = errors.New("grouping: no target strings")

var (
	fractionReplacer = strings.NewReplacer(
		"½", "1/2",
		"⅓", "1/3",
		"⅔", "2/3",
		"¼", "1/4",
		"¾", "3/4",
		"⅕", "1/5",
		"⅖", "2/5",
		"⅗", "3/5",
		"⅘", "4/5",
		"⅙", "1/6",
		"⅚", "5/6",
		"⅛", "1/8",
		"⅜", "3/8",
		"⅝", "5/8",
		"⅞", "7/8",
	)

	tagPattern = regexp.MustCompile(`<[^>]*>`)
)

// normalizeFractions converts Unicode fraction characters to ASCII fractions.
// It mirrors upstream's normalize_fractions and is used only for matching.
func normalizeFractions(text string) string {
	return fractionReplacer.Replace(text)
}

// normalizeString mirrors upstream's normalize_string for text extracted from
// the DOM: unescape entities, strip tags, remove zero-width spaces, and
// collapse whitespace.
func normalizeString(value string) string {
	previous := ""
	unescaped := value
	for previous != unescaped {
		previous = unescaped
		unescaped = html.UnescapeString(unescaped)
	}

	cleaned := tagPattern.ReplaceAllString(unescaped, "")
	cleaned = strings.ReplaceAll(cleaned, "\u00a0", " ")
	cleaned = strings.ReplaceAll(cleaned, "\u200b", "")
	cleaned = strings.ReplaceAll(cleaned, "\r\n", " ")
	cleaned = strings.ReplaceAll(cleaned, "\n", " ")
	cleaned = strings.ReplaceAll(cleaned, "\t", " ")

	if strings.Contains(cleaned, "((") && strings.Contains(cleaned, "))") {
		cleaned = strings.ReplaceAll(cleaned, "((", "(")
		cleaned = strings.ReplaceAll(cleaned, "))", ")")
	}

	// strings.Fields mirrors Python's Unicode-aware \s+ collapse.
	return strings.Join(strings.Fields(cleaned), " ")
}

// ScoreSentenceSimilarity returns the Dice coefficient of the two strings'
// bigram sets. Identical strings score 1; strings shorter than two runes score
// 0 unless they are identical.
func ScoreSentenceSimilarity(first, second string) float64 {
	if first == second {
		return 1
	}

	firstRunes := []rune(first)
	secondRunes := []rune(second)
	if len(firstRunes) < 2 || len(secondRunes) < 2 {
		return 0
	}

	firstBigrams := make(map[[2]rune]struct{}, len(firstRunes)-1)
	for i := 0; i < len(firstRunes)-1; i++ {
		firstBigrams[[2]rune{firstRunes[i], firstRunes[i+1]}] = struct{}{}
	}

	secondBigrams := make(map[[2]rune]struct{}, len(secondRunes)-1)
	for i := 0; i < len(secondRunes)-1; i++ {
		secondBigrams[[2]rune{secondRunes[i], secondRunes[i+1]}] = struct{}{}
	}

	intersection := 0
	for bigram := range firstBigrams {
		if _, ok := secondBigrams[bigram]; ok {
			intersection++
		}
	}

	return 2 * float64(intersection) / float64(len(firstBigrams)+len(secondBigrams))
}

// BestMatch returns the target string most similar to test. Fractions are
// normalized for scoring only; the original target string is returned. Ties
// go to the earliest target, matching Python's max behavior.
func BestMatch(test string, targets []string) (string, error) {
	if len(targets) == 0 {
		return "", ErrNoTargets
	}

	normalizedTest := normalizeFractions(test)
	bestIndex := 0
	bestScore := -1.0
	for i, target := range targets {
		score := ScoreSentenceSimilarity(normalizedTest, normalizeFractions(target))
		if score > bestScore {
			bestScore = score
			bestIndex = i
		}
	}

	return targets[bestIndex], nil
}
