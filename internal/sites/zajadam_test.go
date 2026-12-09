package sites

import (
	"reflect"
	"testing"

	"github.com/patonus-labs/recipe/internal/schema"
)

func TestZajadamFields(t *testing.T) {
	ctx := testContext(t, `<html><head>
	<meta property="og:description" content=" A traditional soup. ">
	</head><body>
	<article>
	  <h1 class="page-title">Żurek</h1>
	  <figure class="article__banner">
	    <img src="data:image/svg+xml,x" data-lazy-src="https://www.zajadam.pl/wp-content/uploads/2014/07/zurek-przepis-300x200.jpg">
	  </figure>
	  <ul class="article__ingredients-list"><li>2 litres stock</li><li>500 ml rye sourdough</li></ul>
	  <div class="article__instruction-step">Heat the stock.</div>
	  <div class="article__instruction-step">Add the sourdough.</div>
	</article>
	<div class="article__tags">
	  <a rel="tag">przepis</a>
	  <a rel="tag">Wielkanoc</a>
	  <a rel="tag">zupa</a>
	</div>
	</body></html>`)

	if value, handled, err := zajadamScraper.Fields["title"](ctx); err != nil || !handled || value != "Żurek" {
		t.Fatalf("title = %#v handled=%v err=%v", value, handled, err)
	}
	if value, handled, err := zajadamScraper.Fields["description"](ctx); err != nil || !handled || value != "A traditional soup." {
		t.Fatalf("description = %#v handled=%v err=%v", value, handled, err)
	}
	if value, handled, err := zajadamScraper.Fields["image"](ctx); err != nil || !handled || value != "https://www.zajadam.pl/wp-content/uploads/2014/07/zurek-przepis.jpg" {
		t.Fatalf("image = %#v handled=%v err=%v", value, handled, err)
	}
	if value, handled, err := zajadamScraper.Fields["ingredients"](ctx); err != nil || !handled || !reflect.DeepEqual(value, []string{"2 litres stock", "500 ml rye sourdough"}) {
		t.Fatalf("ingredients = %#v handled=%v err=%v", value, handled, err)
	}
	value, handled, err := zajadamScraper.Fields["instructions"](ctx)
	if err != nil || !handled {
		t.Fatalf("instructions: handled=%v err=%v", handled, err)
	}
	want := []schema.Instruction{
		{Text: "Heat the stock.", Kind: "step"},
		{Text: "Add the sourdough.", Kind: "step"},
	}
	if !reflect.DeepEqual(value, want) {
		t.Fatalf("instructions = %#v, want %#v", value, want)
	}
	if value, handled, err := zajadamScraper.Fields["category"](ctx); err != nil || !handled || !reflect.DeepEqual(value, []string{"Wielkanoc", "zupa"}) {
		t.Fatalf("category = %#v handled=%v err=%v", value, handled, err)
	}
}
