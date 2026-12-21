package sites

import (
	"reflect"
	"testing"

	"github.com/patonus-labs/recipe/internal/schema"
)

func TestMojeWypiekiFields(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<div class="article__content">
	  <p style="text-align:center"><img src="https://example.com/hero.jpg"></p>
	  <blockquote><p>Recipe introduction.</p></blockquote>
	  <p>Składniki na 15 sztuk.</p>
	  <p>Składniki na ciasto:</p>
	  <ul><li> 1 duże jajko </li><li>2 szklanki mąki</li></ul>
	  <p>Wszystkie składniki powinny być w temperaturze pokojowej.</p>
	  <h2>Dodatkowo:</h2>
	  <ul><li>cukier do obtoczenia</li></ul>
	  <p>Wykonanie:</p>
	  <p>Wykonanie</p>
	  <p>Wymieszać składniki.</p>
	  <p>Porada: nie mieszać zbyt długo.</p>
	  <p>Smacznego!</p>
	  <p>Źródło przepisu – example.com.</p>
	</div>
	</body></html>`)

	value, handled, err := mojewypiekiScraper.Fields["ingredients"](ctx)
	if err != nil || !handled {
		t.Fatalf("ingredients: handled=%v err=%v", handled, err)
	}
	wantIngredients := []string{"1 duże jajko", "2 szklanki mąki", "cukier do obtoczenia"}
	if !reflect.DeepEqual(value, wantIngredients) {
		t.Fatalf("ingredients = %#v, want %#v", value, wantIngredients)
	}

	value, handled, err = mojewypiekiScraper.Fields["instructions"](ctx)
	if err != nil || !handled {
		t.Fatalf("instructions: handled=%v err=%v", handled, err)
	}
	wantSteps := []schema.Instruction{
		{Text: "Wszystkie składniki powinny być w temperaturze pokojowej.", Kind: "step"},
		{Text: "Wymieszać składniki.", Kind: "step"},
		{Text: "Porada: nie mieszać zbyt długo.", Kind: "tip"},
	}
	if !reflect.DeepEqual(value, wantSteps) {
		t.Fatalf("instructions = %#v, want %#v", value, wantSteps)
	}
}

func TestMojeWypiekiMalformedParagraphs(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<div class="article__content">
	  <p style="text-align: justify;">
	  <p style="text-align: justify;"><span>Intro paragraph before ingredients.</span></p>
	  <p style="text-align: justify;"><u>Składniki na około 20 sztuk:</u></p>
	  <ul><li>100 ml wody</li><li>max 250 g mąki</li></ul>
	  <p><u>Ponadto:</u></p>
	  <ul><li>olej do smażenia</li></ul>
	  <p>Smażyć w głębokim oleju.</p>
	  <p style="text-align: justify;"><u>Lukier porzeczkowy:</u></p>
	  <ul><li>1 szklanka cukru pudru</li></ul>
	  <p>Cukier puder utrzeć z sokiem.</p>
	  <p>Smacznego :-).</p>
	</div>
	</body></html>`)

	value, handled, err := mojewypiekiScraper.Fields["ingredients"](ctx)
	if err != nil || !handled {
		t.Fatalf("ingredients: handled=%v err=%v", handled, err)
	}
	wantIngredients := []string{"100 ml wody", "max 250 g mąki", "olej do smażenia", "1 szklanka cukru pudru"}
	if !reflect.DeepEqual(value, wantIngredients) {
		t.Fatalf("ingredients = %#v, want %#v", value, wantIngredients)
	}

	value, handled, err = mojewypiekiScraper.Fields["instructions"](ctx)
	if err != nil || !handled {
		t.Fatalf("instructions: handled=%v err=%v", handled, err)
	}
	wantSteps := []schema.Instruction{
		{Text: "Smażyć w głębokim oleju.", Kind: "step"},
		{Text: "Cukier puder utrzeć z sokiem.", Kind: "step"},
	}
	if !reflect.DeepEqual(value, wantSteps) {
		t.Fatalf("instructions = %#v, want %#v", value, wantSteps)
	}
}

func TestMojeWypiekiEnglish(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<div class="article__content">
	  <p>Makes 15.</p>
	  <p>Ingredients for almond and apricot biscotti:</p>
	  <ul><li>1 large egg</li><li>1 cup plain flour</li></ul>
	  <p>All the ingredients should be at room temperature.</p>
	  <p>Bake for 25 minutes.</p>
	  <p>Enjoy!</p>
	  <p>Source: example.com.</p>
	</div>
	</body></html>`)

	value, handled, err := mojewypiekiScraper.Fields["ingredients"](ctx)
	if err != nil || !handled {
		t.Fatalf("ingredients: handled=%v err=%v", handled, err)
	}
	wantIngredients := []string{"1 large egg", "1 cup plain flour"}
	if !reflect.DeepEqual(value, wantIngredients) {
		t.Fatalf("ingredients = %#v, want %#v", value, wantIngredients)
	}

	value, handled, err = mojewypiekiScraper.Fields["instructions"](ctx)
	if err != nil || !handled {
		t.Fatalf("instructions: handled=%v err=%v", handled, err)
	}
	wantSteps := []schema.Instruction{
		{Text: "All the ingredients should be at room temperature.", Kind: "step"},
		{Text: "Bake for 25 minutes.", Kind: "step"},
	}
	if !reflect.DeepEqual(value, wantSteps) {
		t.Fatalf("instructions = %#v, want %#v", value, wantSteps)
	}
}
