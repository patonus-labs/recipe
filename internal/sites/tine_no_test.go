package sites

import "testing"

func TestShard5TineNoImage(t *testing.T) {
	ctx := testContext(t, `<html><body>
		<img id="HeaderMediaContent" src="small.jpg"
			data-srcset="small.jpg 320w, large.jpg 1280w, medium.jpg 640w">
	</body></html>`)
	if got := tineNoImage(ctx); got != "large.jpg" {
		t.Fatalf("image = %#v, want %q", got, "large.jpg")
	}

	ctx = testContext(t, `<html><body><img id="HeaderMediaContent" src="fallback.jpg"></body></html>`)
	if got := tineNoImage(ctx); got != "fallback.jpg" {
		t.Fatalf("fallback image = %#v, want %q", got, "fallback.jpg")
	}

	ctx = testContext(t, `<html><body></body></html>`)
	if got := tineNoImage(ctx); got != "" {
		t.Fatalf("missing image = %#v, want empty", got)
	}
}

func TestShard5TineNoInstructionsFixesItemListElement(t *testing.T) {
	ctx := testContext(t, `<html><head><script type="application/ld+json">
	{"@context":"https://schema.org","@type":"Recipe","name":"x",
	 "recipeIngredient":["a"],
	 "recipeInstructions":[
		{"@type":"HowToSection","name":"Oppskrift","ItemListElement":[
			{"@type":"HowToStep","text":"Ignore me."}]},
		{"@type":"HowToSection","name":"Tikka masala:","ItemListElement":[
			{"@type":"HowToStep","text":"Cook it."}]}
	 ]}
	</script></head><body></body></html>`)
	want := "Ignore me.\nTikka masala:\nCook it."
	if got := tineNoInstructions(ctx); got != want {
		t.Fatalf("instructions = %q, want %q", got, want)
	}
}
