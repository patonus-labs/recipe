package sites

import (
	"encoding/json"
	"testing"
)

func TestRezeptweltInstructionsDropEmptyParagraphs(t *testing.T) {
	ctx := testContext(t, `<html><body>
<div id="preparationSteps">
	<h2>Zubereitung</h2>
	<p>First step</p>
	<p> </p>
	<p>Second &amp; last</p>
</div>
</body></html>`)
	value, handled, err := rezeptweltScraper.Fields["instructions"](ctx)
	if err != nil || !handled {
		t.Fatalf("instructions: handled=%v err=%v", handled, err)
	}
	want := "First step\nSecond & last"
	if value != want {
		t.Fatalf("instructions = %q, want %q", value, want)
	}
}

func TestRezeptweltDescriptionStripsThermomixSuffix(t *testing.T) {
	tests := []struct {
		name        string
		description string
		want        string
	}{
		{
			name:        "spaced trademark",
			description: "Ein Rezept. Mehr Thermomix ® Rezepte auf www.rezeptwelt.de",
			want:        "Ein Rezept.",
		},
		{
			name:        "attached trademark is left alone",
			description: "Ein Rezept. Mehr Thermomix® Rezepte auf www.rezeptwelt.de",
			want:        "Ein Rezept. Mehr Thermomix® Rezepte auf www.rezeptwelt.de",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			encoded, err := json.Marshal(test.description)
			if err != nil {
				t.Fatal(err)
			}
			ctx := testContext(t, `<html><head><script type="application/ld+json">
			{"@context":"https://schema.org","@type":"Recipe","name":"X",
			 "description":`+string(encoded)+`}
			</script></head><body></body></html>`)
			value, handled, err := rezeptweltScraper.Fields["description"](ctx)
			if err != nil || !handled {
				t.Fatalf("description: handled=%v err=%v", handled, err)
			}
			if value != test.want {
				t.Fatalf("description = %q, want %q", value, test.want)
			}
		})
	}
}
