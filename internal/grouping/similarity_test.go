package grouping

import (
	"errors"
	"math"
	"testing"
)

func TestScoreExactMatch(t *testing.T) {
	if got := ScoreSentenceSimilarity("¼ cup maple syrup", "¼ cup maple syrup"); got != 1.0 {
		t.Fatalf("score = %v, want 1", got)
	}
}

func TestScoreNoMatch(t *testing.T) {
	if got := ScoreSentenceSimilarity("a", "4 sprig fresh thyme"); got != 0.0 {
		t.Fatalf("short string score = %v, want 0", got)
	}
	if got := ScoreSentenceSimilarity("4 sprig fresh thyme", ""); got != 0.0 {
		t.Fatalf("empty string score = %v, want 0", got)
	}
}

func TestScoreSpecialCharacters(t *testing.T) {
	if got := ScoreSentenceSimilarity("!@#$%^", "*&^%$#"); got != 0.0 {
		t.Fatalf("score = %v, want 0", got)
	}
}

func TestScoreNumericalStrings(t *testing.T) {
	if got := ScoreSentenceSimilarity("123", "1234"); got != 0.8 {
		t.Fatalf("score = %v, want 0.8", got)
	}
}

func TestScoreSimilarButNotExact(t *testing.T) {
	got := ScoreSentenceSimilarity("16oz firm tofu", "16 oz firm tofu")
	const want = 0.8888888888888888
	if math.Abs(got-want) > 0.005 {
		t.Fatalf("score = %v, want approximately %v", got, want)
	}
}

func TestBestMatchExact(t *testing.T) {
	targets := []string{
		"¼ cup vegan mayonnaise",
		"apple cider vinegar",
		"¼ tsp salt",
		"1 cup shredded red cabbage",
	}
	got, err := BestMatch("¼ cup vegan mayonnaise", targets)
	if err != nil {
		t.Fatal(err)
	}
	if got != "¼ cup vegan mayonnaise" {
		t.Fatalf("match = %q, want %q", got, "¼ cup vegan mayonnaise")
	}
}

func TestBestMatchClosest(t *testing.T) {
	targets := []string{
		"apple cider vinegar",
		"¼ tsp salt",
		"1 cup shredded red cabbage",
		"5 large soft tortilla",
	}
	got, err := BestMatch("large tortilla", targets)
	if err != nil {
		t.Fatal(err)
	}
	if got != "5 large soft tortilla" {
		t.Fatalf("match = %q, want %q", got, "5 large soft tortilla")
	}
}

func TestBestMatchSingularPlural(t *testing.T) {
	targets := []string{"2 medium tomato", "½ head butter lettuce", "1 carrot"}
	got, err := BestMatch("tomato", targets)
	if err != nil {
		t.Fatal(err)
	}
	if got != "2 medium tomato" {
		t.Fatalf("match = %q, want %q", got, "2 medium tomato")
	}
}

func TestBestMatchWithNoExactMatch(t *testing.T) {
	targets := []string{"¼ cup vegan mayonnaise", "apple cider vinegar", "¼ tsp salt"}
	got, err := BestMatch("¼ cup maple syrup", targets)
	if err != nil {
		t.Fatal(err)
	}
	if got == "¼ cup maple syrup" {
		t.Fatalf("match = %q, want a target string", got)
	}
	found := false
	for _, target := range targets {
		if target == got {
			found = true
		}
	}
	if !found {
		t.Fatalf("match = %q, not from targets", got)
	}
}

func TestBestMatchNormalizesFractionsForMatching(t *testing.T) {
	got, err := BestMatch("½ cup maple syrup", []string{"1/2 cup maple syrup"})
	if err != nil {
		t.Fatal(err)
	}
	if got != "1/2 cup maple syrup" {
		t.Fatalf("match = %q, want original target %q", got, "1/2 cup maple syrup")
	}
}

func TestScoreWithEmptyString(t *testing.T) {
	if got := ScoreSentenceSimilarity("", "anything here"); got != 0.0 {
		t.Fatalf("score = %v, want 0", got)
	}
}

func TestBestMatchRaisesErrorWithEmptyList(t *testing.T) {
	_, err := BestMatch("any string", nil)
	if !errors.Is(err, ErrNoTargets) {
		t.Fatalf("error = %v, want ErrNoTargets", err)
	}
}
