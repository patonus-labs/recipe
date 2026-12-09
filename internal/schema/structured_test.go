package schema

import (
	"reflect"
	"testing"
)

func TestStructuredInstructions(t *testing.T) {
	t.Parallel()
	html := `<html><head>
<script type="application/ld+json">
{"@context":"https://schema.org","@type":"Recipe","name":"Cake",
"recipeCategory":["Dessert","Baking"],
"recipeInstructions":[
 {"@type":"HowToSection","name":"Batter","itemListElement":[
   {"@type":"HowToStep","name":"Mix","text":"Stir the batter.","image":"https://example.com/mix.jpg"},
   {"@type":"HowToTip","text":"Tip: do not overmix."}
 ]},
 {"@type":"HowToStep","text":"Bake for 30 minutes."}
]}
</script></head><body></body></html>`

	data, err := Parse([]byte(html))
	if err != nil {
		t.Fatal(err)
	}
	got := data.StructuredInstructions()
	want := []Instruction{
		{Section: "Batter", Name: "Mix", Text: "Stir the batter.", ImageURL: "https://example.com/mix.jpg", Kind: "step"},
		{Section: "Batter", Text: "Tip: do not overmix.", Kind: "tip"},
		{Text: "Bake for 30 minutes.", Kind: "step"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("StructuredInstructions = %#v, want %#v", got, want)
	}
	if categories := data.Categories(); !reflect.DeepEqual(categories, []string{"Dessert", "Baking"}) {
		t.Fatalf("Categories = %#v", categories)
	}
}

func TestStructuredInstructionsSplitsString(t *testing.T) {
	t.Parallel()
	html := `<html><head>
<script type="application/ld+json">
{"@context":"https://schema.org","@type":"Recipe","name":"Toast",
"recipeInstructions":"Toast the bread.\nSpread the butter."}
</script></head><body></body></html>`

	data, err := Parse([]byte(html))
	if err != nil {
		t.Fatal(err)
	}
	got := data.StructuredInstructions()
	if len(got) != 2 || got[0].Text != "Toast the bread." || got[1].Text != "Spread the butter." {
		t.Fatalf("StructuredInstructions = %#v", got)
	}
}

func TestNeedsStructuredInstructions(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name         string
		instructions string
		want         bool
	}{
		{"plain string", `"Toast the bread."`, false},
		{"plain steps", `[{"@type":"HowToStep","text":"Toast."},{"@type":"HowToStep","text":"Butter."}]`, false},
		{"step name", `[{"@type":"HowToStep","name":"Toast","text":"Toast the bread."}]`, true},
		{"section", `[{"@type":"HowToSection","name":"Toast","itemListElement":[]}]`, true},
		{"tip", `[{"@type":"HowToTip","text":"Keep it warm."}]`, true},
		{"step image", `[{"@type":"HowToStep","text":"Toast.","image":"https://example.com/x.jpg"}]`, true},
	}
	for _, test := range cases {
		test := test
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			html := `<html><head><script type="application/ld+json">` +
				`{"@context":"https://schema.org","@type":"Recipe","name":"X","recipeInstructions":` + test.instructions +
				`}</script></head><body></body></html>`
			data, err := Parse([]byte(html))
			if err != nil {
				t.Fatal(err)
			}
			if got := data.NeedsStructuredInstructions(); got != test.want {
				t.Fatalf("NeedsStructuredInstructions = %v, want %v", got, test.want)
			}
		})
	}
}

func TestStructuredInstructionsPreservesExplicitTip(t *testing.T) {
	t.Parallel()
	html := `<html><head><script type="application/ld+json">
{"@context":"https://schema.org","@type":"Recipe","name":"X",
"recipeInstructions":[{"@type":"HowToStep","text":"Mix."},{"@type":"HowToTip","text":"Use a large bowl."}]}
</script></head><body></body></html>`
	data, err := Parse([]byte(html))
	if err != nil {
		t.Fatal(err)
	}
	got := data.StructuredInstructions()
	if len(got) != 2 || got[1].Kind != "tip" {
		t.Fatalf("StructuredInstructions = %#v", got)
	}
}

func TestStructuredInstructionsAllTipsBecomeSteps(t *testing.T) {
	t.Parallel()
	html := `<html><head>
<script type="application/ld+json">
{"@context":"https://schema.org","@type":"Recipe","name":"Tip only",
"recipeInstructions":[{"@type":"HowToTip","text":"Tip: keep the pan hot."}]}
</script></head><body></body></html>`

	data, err := Parse([]byte(html))
	if err != nil {
		t.Fatal(err)
	}
	got := data.StructuredInstructions()
	if len(got) != 1 || got[0].Kind != "step" {
		t.Fatalf("StructuredInstructions = %#v", got)
	}
}
