package sites

import (
	"reflect"
	"testing"

	"github.com/patonus-labs/recipe/internal/schema"
)

func TestKuchnialidlaFields(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<div class="lead"><div class="article">  A short description. </div></div>
	<div class="skladniki">
	  <ul><li>cebula - 1 cebula</li><li>masło - 40 g</li></ul>
	</div>
	<div id="opis">
	  <div class="fb-share-button">Share</div>
	  <h2>Prepare</h2>
	  <p>Chop the onion.</p>
	  <ul><li>Melt butter</li><li>Add onion</li></ul>
	  <div class="product_subtext_banner">Ad</div>
	</div>
	</body></html>`)

	value, handled, err := kuchnialidlaScraper.Fields["description"](ctx)
	if err != nil || !handled {
		t.Fatalf("description: handled=%v err=%v", handled, err)
	}
	if value != "A short description." {
		t.Fatalf("description = %#v", value)
	}

	value, handled, err = kuchnialidlaScraper.Fields["ingredients"](ctx)
	if err != nil || !handled {
		t.Fatalf("ingredients: handled=%v err=%v", handled, err)
	}
	if !reflect.DeepEqual(value, []string{"cebula - 1 cebula", "masło - 40 g"}) {
		t.Fatalf("ingredients = %#v", value)
	}

	value, handled, err = kuchnialidlaScraper.Fields["instructions"](ctx)
	if err != nil || !handled {
		t.Fatalf("instructions: handled=%v err=%v", handled, err)
	}
	want := []schema.Instruction{
		{Name: "Prepare", Text: "Chop the onion.", Kind: "step"},
		{Text: "Melt butter; Add onion", Kind: "step"},
	}
	if !reflect.DeepEqual(value, want) {
		t.Fatalf("instructions = %#v, want %#v", value, want)
	}
}

func TestKuchnialidlaDeduplicate(t *testing.T) {
	t.Parallel()
	if got := kuchnialidlaDeduplicate("oliwki czarne - 30 oliwki czarne"); got != "oliwki czarne - 30" {
		t.Fatalf("duplicate = %q", got)
	}
	if got := kuchnialidlaDeduplicate("masło - 40 g"); got != "masło - 40 g" {
		t.Fatalf("unchanged = %q", got)
	}
}
