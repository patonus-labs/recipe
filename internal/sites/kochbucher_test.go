package sites

import (
	"reflect"
	"testing"
)

func TestKochbucherParagraphSections(t *testing.T) {
	ctx := testContext(t, `<html><body>
<p>Intro</p>
<p>Zutaten</p>
<p>500 g Putenfleisch<br />
1 Zwiebel<br />
<strong></strong>2 EL Öl</p>
<p>Zubereitung</p>
<p>&#8211; First step<br />
&#8211; Second step<br />
<br />
Third step</p>
</body></html>`)
	ingredients, handled, err := kochbucherScraper.Fields["ingredients"](ctx)
	if err != nil || !handled {
		t.Fatalf("ingredients: handled=%v err=%v", handled, err)
	}
	wantIngredients := []string{"500 g Putenfleisch", "1 Zwiebel", "2 EL Öl"}
	if !reflect.DeepEqual(ingredients, wantIngredients) {
		t.Fatalf("ingredients = %#v, want %#v", ingredients, wantIngredients)
	}
	instructions, handled, err := kochbucherScraper.Fields["instructions"](ctx)
	if err != nil || !handled {
		t.Fatalf("instructions: handled=%v err=%v", handled, err)
	}
	wantInstructions := "First step\nSecond step\nThird step"
	if instructions != wantInstructions {
		t.Fatalf("instructions = %q, want %q", instructions, wantInstructions)
	}
}

func TestKochbucherParagraphSectionsRequireBareHeading(t *testing.T) {
	ctx := testContext(t, `<html><body>
<p><span>Zutaten</span></p>
<p>500 g flour</p>
</body></html>`)
	value, handled, err := kochbucherScraper.Fields["ingredients"](ctx)
	if err != nil || !handled {
		t.Fatalf("ingredients: handled=%v err=%v", handled, err)
	}
	if !reflect.DeepEqual(value, []string(nil)) {
		t.Fatalf("ingredients = %#v, want nil", value)
	}
}
