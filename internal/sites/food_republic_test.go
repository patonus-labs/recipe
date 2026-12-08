package sites

import "testing"

func TestShard5FoodRepublicYields(t *testing.T) {
	ctx := testContext(t, `<html><body>
		<div class="recipe-card-servings"><div class="recipe-card-amount">Serves 4</div></div>
	</body></html>`)
	value, handled, err := foodRepublicYields(ctx)
	if err != nil || !handled {
		t.Fatalf("yields: handled=%v err=%v", handled, err)
	}
	if value != "4 servings" {
		t.Fatalf("yields = %#v, want %q", value, "4 servings")
	}

	ctx = testContext(t, `<html><body></body></html>`)
	value, handled, err = foodRepublicYields(ctx)
	if err != nil || !handled {
		t.Fatalf("fallback yields: handled=%v err=%v", handled, err)
	}
	if value != "0 servings" {
		t.Fatalf("fallback yields = %#v, want %q", value, "0 servings")
	}
}
