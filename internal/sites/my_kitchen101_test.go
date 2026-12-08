package sites

import (
	"reflect"
	"testing"
)

func TestMyKitchen101FollowingWalksPastNestedContainers(t *testing.T) {
	ctx := testContext(t, `<html><body>
<div class="post-content">
	<p>做法：</p>
	<p>1 First <strong>step</strong>.</p>
	<div><p>2 Second step.</p></div>
	<p>Not a step.</p>
	<p>3 Third step.</p>
</div>
<p>4 Outside paragraph.</p>
</body></html>`)
	value, handled, err := myKitchen101Instructions(ctx)
	if err != nil || !handled {
		t.Fatalf("instructions: handled=%v err=%v", handled, err)
	}
	want := "1 First step.\n2 Second step.\n3 Third step.\n4 Outside paragraph."
	if value != want {
		t.Fatalf("instructions = %q, want %q", value, want)
	}
}

func TestMyKitchen101IngredientsUsesNextList(t *testing.T) {
	ctx := testContext(t, `<html><body>
<p>材料：</p>
<p>Some note.</p>
<ul>
	<li>A <strong>1</strong></li>
	<li>B<ul><li>B1</li></ul></li>
</ul>
</body></html>`)
	value, handled, err := myKitchen101Ingredients(ctx)
	if err != nil || !handled {
		t.Fatalf("ingredients: handled=%v err=%v", handled, err)
	}
	want := []string{"A 1", "BB1", "B1"}
	if !reflect.DeepEqual(value, want) {
		t.Fatalf("ingredients = %#v, want %#v", value, want)
	}
}

func TestMyKitchen101Yields(t *testing.T) {
	ctx := testContext(t, `<html><body><p>分量：30 个</p></body></html>`)
	value, handled, err := myKitchen101Yields(ctx)
	if err != nil || !handled {
		t.Fatalf("yields: handled=%v err=%v", handled, err)
	}
	if value != "30 servings" {
		t.Fatalf("yields = %#v, want 30 servings", value)
	}
}

func TestMyKitchen101AuthorAndTitle(t *testing.T) {
	ctx := testContext(t, `<html><body>
<h1 class="entry-title"> Cake </h1>
<a rel="author nofollow" href="/a">  Baker Team </a>
<a rel="me" href="/b">Other</a>
</body></html>`)
	title, _, _ := myKitchen101Title(ctx)
	if title != "Cake" {
		t.Fatalf("title = %#v, want Cake", title)
	}
	author, _, _ := myKitchen101Author(ctx)
	if author != "Baker Team" {
		t.Fatalf("author = %#v, want Baker Team", author)
	}
}
