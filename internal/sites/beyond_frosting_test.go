package sites

import (
	"reflect"
	"testing"

	"github.com/patonus-labs/recipe/internal/dom"
)

func TestBeyondFrostingEquipment(t *testing.T) {
	doc, err := dom.Parse([]byte(`<html><body>
		<div class="tasty-recipes-equipment">
			<article class="tasty-link-card">
				<a class="tasty-link" href="/one"><img alt="scoop"></a>
				<p><a class="tasty-link" href="/one">Large Cookie Scoop</a></p>
				<span><a class="tasty-link" href="/one">Buy Now</a></span>
			</article>
			<article class="tasty-link-card">
				<a class="tasty-link" href="/two"><img alt="spatula"></a>
				<p><a class="tasty-link" href="/two">Angled Spatula</a></p>
				<span><a class="tasty-link" href="/two">Buy Now</a></span>
			</article>
			<div class="tasty-links-general-disclaimer"><p>(affiliate link)</p></div>
		</div>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	value, handled, err := beyondFrostingScraper.Fields["equipment"](&Context{DOM: doc})
	if err != nil {
		t.Fatal(err)
	}
	if !handled {
		t.Fatal("equipment not handled")
	}
	got, ok := value.([]string)
	if !ok {
		t.Fatalf("value type = %T", value)
	}
	want := []string{"Large Cookie Scoop", "Angled Spatula"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("equipment = %#v, want %#v", got, want)
	}
}
