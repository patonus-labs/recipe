package sites

import (
	"reflect"
	"testing"

	"github.com/patonus-labs/recipe/internal/grouping"
)

func TestCookTalkAuthorAndCategory(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<div class="article-meta">
		<small class="meta-category"><a href="/one">First</a>, <a href="/two">Second</a></small>
	</div>
	<div class="article-content">
		<p>Author: <a href="https://example.com/?recipe_author=name">Jane Doe</a></p>
	</div>
	</body></html>`)
	author, handled, err := cookTalkScraper.Fields["author"](ctx)
	if err != nil || !handled {
		t.Fatalf("author: handled=%v err=%v", handled, err)
	}
	if author != "Jane Doe" {
		t.Fatalf("author = %#v, want Jane Doe", author)
	}
	category, handled, err := cookTalkScraper.Fields["category"](ctx)
	if err != nil || !handled {
		t.Fatalf("category: handled=%v err=%v", handled, err)
	}
	if category != "First" {
		t.Fatalf("category = %#v, want First", category)
	}
}

func TestCookTalkIngredientGroups(t *testing.T) {
	ctx := testContext(t, `<html><head><script type="application/ld+json">
	{"@context":"https://schema.org","@type":"Recipe","name":"Muffins",
	 "recipeIngredient":["1 cup flour","1 egg","1 cup sugar"]}
	</script></head><body>
	<ul id="zlrecipe-ingredients-list">
		<li class="ingredient">1 cup flour</li>
		<li class="ingredient">1 egg</li>
		<div class="ingredient-label">For the topping</div>
		<li class="ingredient">1 cup sugar</li>
	</ul>
	</body></html>`)
	value, handled, err := cookTalkScraper.Fields["ingredient_groups"](ctx)
	if err != nil || !handled {
		t.Fatalf("ingredient_groups: handled=%v err=%v", handled, err)
	}
	want := []grouping.Group{
		{Ingredients: []string{"1 cup flour", "1 egg"}, Purpose: ""},
		{Ingredients: []string{"1 cup sugar"}, Purpose: "For the topping"},
	}
	if !reflect.DeepEqual(value, want) {
		t.Fatalf("ingredient_groups = %+v, want %+v", value, want)
	}
}
