package sites

import (
	"reflect"
	"testing"

	"github.com/patonus-labs/recipe/internal/schema"
)

func TestAniagotujeFields(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<div itemprop="recipeInstructions" itemscope itemtype="https://schema.org/Recipe">
	  <div id="recipeIngredients">
	    <ul class="recipe-ing-list"><li> 2 eggs </li><li>1 cup flour</li></ul>
	  </div>
	  <div class="steps">
	    <div class="step" itemprop="recipeInstructions">
	      <span itemprop="name">Mix</span>
	      <div itemprop="text">Stir &amp; fold.</div>
	      <img itemprop="image" src="https://example.com/mix.jpg">
	    </div>
	    <div class="step" itemprop="recipeInstructions">
	      <span itemprop="name">Bake</span>
	      <div itemprop="text">Cook for 30 minutes.</div>
	    </div>
	  </div>
	</div>
	</body></html>`)

	value, handled, err := aniagotujeScraper.Fields["ingredients"](ctx)
	if err != nil || !handled {
		t.Fatalf("ingredients: handled=%v err=%v", handled, err)
	}
	if !reflect.DeepEqual(value, []string{"2 eggs", "1 cup flour"}) {
		t.Fatalf("ingredients = %#v", value)
	}

	value, handled, err = aniagotujeScraper.Fields["instructions"](ctx)
	if err != nil || !handled {
		t.Fatalf("instructions: handled=%v err=%v", handled, err)
	}
	want := []schema.Instruction{
		{Name: "Mix", Text: "Stir & fold.", ImageURL: "https://example.com/mix.jpg", Kind: "step"},
		{Name: "Bake", Text: "Cook for 30 minutes.", Kind: "step"},
	}
	if !reflect.DeepEqual(value, want) {
		t.Fatalf("instructions = %#v, want %#v", value, want)
	}
}

func TestAniagotujeUnstructuredSteps(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<div itemprop="recipeInstructions">
	  <div class="article-intro"><p>Ignored intro.</p></div>
	  <div id="recipeIngredients"><ul><li>1 egg</li></ul></div>
	  <h2>Mix</h2>
	  <p>Whisk the egg.</p>
	  <p>Porada: Do not overcook.</p>
	  <p>Smacznego!</p>
	</div>
	</body></html>`)

	value, handled, err := aniagotujeScraper.Fields["instructions"](ctx)
	if err != nil || !handled {
		t.Fatalf("instructions: handled=%v err=%v", handled, err)
	}
	want := []schema.Instruction{
		{Name: "Mix", Text: "Whisk the egg.", Kind: "step"},
		{Text: "Porada: Do not overcook.", Kind: "tip"},
	}
	if !reflect.DeepEqual(value, want) {
		t.Fatalf("instructions = %#v, want %#v", value, want)
	}
}
