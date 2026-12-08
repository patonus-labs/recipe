package sites

import (
	"reflect"
	"testing"
)

func TestYummlyIngredientsSelectPortionSpans(t *testing.T) {
	ctx := testContext(t, `<html><body>
<li class="IngredientLine">
	<span class="amount">4</span> <span class="unit">pieces</span> <span class="ingredient">naan</span>
</li>
<li class="IngredientLine"><span class="remainder">Salt</span> and <span class="other">pepper</span></li>
</body></html>`)
	value, handled, err := yummlyScraper.Fields["ingredients"](ctx)
	if err != nil || !handled {
		t.Fatalf("ingredients: handled=%v err=%v", handled, err)
	}
	want := []string{"4 pieces naan", "Salt"}
	if !reflect.DeepEqual(value, want) {
		t.Fatalf("ingredients = %#v, want %#v", value, want)
	}
}

func TestYummlyIngredientsAbsent(t *testing.T) {
	value, handled, err := yummlyScraper.Fields["ingredients"](testContext(t, `<html><body></body></html>`))
	if err != nil || !handled {
		t.Fatalf("ingredients: handled=%v err=%v", handled, err)
	}
	if items, ok := value.([]string); !ok || items != nil {
		t.Fatalf("ingredients = %#v, want nil", value)
	}
}

func TestYummlyInstructionsJoinSteps(t *testing.T) {
	ctx := testContext(t, `<html><body>
<li class="prep-step"> Pre heat <strong>oven</strong>. </li>
<li class="prep-step">Bake.</li>
</body></html>`)
	value, handled, err := yummlyScraper.Fields["instructions"](ctx)
	if err != nil || !handled {
		t.Fatalf("instructions: handled=%v err=%v", handled, err)
	}
	if value != "Pre heat oven.\nBake." {
		t.Fatalf("instructions = %#v", value)
	}
}

func TestYummlyInstructionsAbsent(t *testing.T) {
	value, handled, err := yummlyScraper.Fields["instructions"](testContext(t, `<html><body></body></html>`))
	if err != nil || !handled {
		t.Fatalf("instructions: handled=%v err=%v", handled, err)
	}
	if value != "" {
		t.Fatalf("instructions = %#v, want empty", value)
	}
}

func TestYummlySiteNameAndAuthor(t *testing.T) {
	ctx := testContext(t, `<html><head><title>Easy Pizzas | Yummly</title></head><body>
<a class="markdown-link" href="/author"> Sara Mellas </a>
</body></html>`)
	if got := yummlySiteName(ctx); got != "Yummly" {
		t.Fatalf("site_name = %q, want Yummly", got)
	}
	author, handled, err := yummlyScraper.Fields["author"](ctx)
	if err != nil || !handled || author != "Sara Mellas" {
		t.Fatalf("author = %#v handled=%v err=%v", author, handled, err)
	}

	ctx = testContext(t, `<html><body></body></html>`)
	if got := yummlySiteName(ctx); got != "Yummly" {
		t.Fatalf("site_name fallback = %q", got)
	}
}
