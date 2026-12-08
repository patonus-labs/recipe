package sites

import "testing"

func TestThePioneerWomanInstructionsFallBackToDirections(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<div class="directions"><p>One</p><p>Two</p></div>
	</body></html>`)
	value, handled, err := thePioneerWomanInstructions(ctx)
	if err != nil || !handled {
		t.Fatalf("instructions: handled=%v err=%v", handled, err)
	}
	if value != "One\nTwo" {
		t.Fatalf("instructions = %#v, want %q", value, "One\nTwo")
	}
}

func TestThePioneerWomanPrefersSchemaInstructions(t *testing.T) {
	ctx := testContext(t, `<html><head><script type="application/ld+json">
	{"@context":"https://schema.org","@type":"Recipe","name":"Melt",
	 "recipeIngredient":[],
	 "recipeInstructions":[{"@type":"HowToStep","text":"From schema."}]}
	</script></head><body><div class="directions"><p>Ignored.</p></div></body></html>`)
	value, handled, err := thePioneerWomanInstructions(ctx)
	if err != nil || !handled {
		t.Fatalf("instructions: handled=%v err=%v", handled, err)
	}
	if value != "From schema." {
		t.Fatalf("instructions = %#v", value)
	}
}
