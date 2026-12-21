package sites

import (
	"os"
	"reflect"
	"testing"
)

func homesickTexanTestFixture(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestHomesickTexanFieldsFixtures(t *testing.T) {
	tests := []struct {
		name            string
		html            string
		wantCategory    []string
		wantDescription string
	}{
		{
			name:            "jalapeno-jelly.html",
			html:            "../../testdata/sites/homesicktexan.com/jalapeno-jelly.html",
			wantCategory:    []string{"Condiments"},
			wantDescription: "In 1968, Amarillo food columnist Bette Thompson mentioned a new dish a friend from Houston had highly recommended: hot pepper jelly. In her article…",
		},
		{
			name:            "pumpkin-snickerdoodle-bars.html",
			html:            "../../testdata/sites/homesicktexan.com/pumpkin-snickerdoodle-bars.html",
			wantCategory:    []string{"Dessert recipes"},
			wantDescription: "My pantry system insures I have on hand the basic tools needed to prepare a simple meal. Common staples such as beans, rice, flour, peppers, eggs…",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			ctx := testContext(t, homesickTexanTestFixture(t, test.html))

			value, handled, err := homesickTexanScraper.Fields["category"](ctx)
			if err != nil || !handled {
				t.Fatalf("category: handled=%v err=%v", handled, err)
			}
			if !reflect.DeepEqual(value, test.wantCategory) {
				t.Fatalf("category = %#v, want %#v", value, test.wantCategory)
			}

			value, handled, err = homesickTexanScraper.Fields["description"](ctx)
			if err != nil || !handled {
				t.Fatalf("description: handled=%v err=%v", handled, err)
			}
			if value != test.wantDescription {
				t.Fatalf("description = %#v, want %q", value, test.wantDescription)
			}
		})
	}
}

func TestHomesickTexanCategoryScopedToMainArticle(t *testing.T) {
	ctx := testContext(t, `<html><head><meta name="description" content="A &amp; B"></head><body>
	<article class="entry single-entry">
		<div class="entry-taxonomies">
			<span class="category-links term-links">
				<a href="/category/dessert/">Dessert</a>
				<a href="/category/dessert/">Dessert</a>
			</span>
		</div>
	</article>
	<article class="entry loop-entry">
		<div class="entry-taxonomies">
			<span class="category-links term-links">
				<a href="/category/related/">Related</a>
			</span>
		</div>
	</article>
	</body></html>`)

	value, handled, err := homesickTexanScraper.Fields["category"](ctx)
	if err != nil || !handled {
		t.Fatalf("category: handled=%v err=%v", handled, err)
	}
	wantCategory := []string{"Dessert"}
	if !reflect.DeepEqual(value, wantCategory) {
		t.Fatalf("category = %#v, want %#v", value, wantCategory)
	}

	value, handled, err = homesickTexanScraper.Fields["description"](ctx)
	if err != nil || !handled {
		t.Fatalf("description: handled=%v err=%v", handled, err)
	}
	if value != "A & B" {
		t.Fatalf("description = %#v", value)
	}
}

func TestHomesickTexanFieldsAbsent(t *testing.T) {
	ctx := testContext(t, `<html><body><article class="single-entry"></article></body></html>`)

	for _, field := range []string{"category", "description"} {
		value, handled, err := homesickTexanScraper.Fields[field](ctx)
		if err != nil || handled || value != nil {
			t.Fatalf("%s = %#v handled=%v err=%v, want absent", field, value, handled, err)
		}
	}
}
