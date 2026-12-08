package sites

import (
	"reflect"
	"testing"
)

func TestMellosChouricoInformationBlocks(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<div class="sqs-html-content">
		<h2>INGREDIENTS:</h2>
		<ul><li><p>1 cup flour</p></li><li>2 eggs</li></ul>
	</div>
	<div class="sqs-html-content">
		<h2>INSTRUCTIONS:</h2>
		<ol><li> Mix   well </li><li>Bake</li></ol>
	</div>
	</body></html>`)

	value, handled, err := mellosChouricoScraper.Fields["ingredients"](ctx)
	if err != nil || !handled {
		t.Fatalf("ingredients: handled=%v err=%v", handled, err)
	}
	wantIngredients := []string{"1 cup flour", "2 eggs"}
	if !reflect.DeepEqual(value, wantIngredients) {
		t.Fatalf("ingredients = %#v, want %#v", value, wantIngredients)
	}

	value, handled, err = mellosChouricoScraper.Fields["instructions"](ctx)
	if err != nil || !handled {
		t.Fatalf("instructions: handled=%v err=%v", handled, err)
	}
	if value != "Mix well\nBake" {
		t.Fatalf("instructions = %#v", value)
	}
}

func TestMellosChouricoInformationBlocksMissingKeyword(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<div class="sqs-html-content"><h2>OTHER</h2><ul><li>nothing</li></ul></div>
	</body></html>`)

	value, handled, err := mellosChouricoScraper.Fields["ingredients"](ctx)
	if err != nil || !handled {
		t.Fatalf("ingredients: handled=%v err=%v", handled, err)
	}
	empty, ok := value.([]string)
	if !ok || len(empty) != 0 {
		t.Fatalf("ingredients = %#v, want empty list", value)
	}
}
