package sites

import (
	"reflect"
	"testing"
)

func TestCookiesAndCupsAuthorAndEquipment(t *testing.T) {
	ctx := testContext(t, `<html><body>
		<div class="post-author-detail post-author-by"><span class="entry-author-name"><a> Shelly </a></span></div>
		<div class="tasty-recipes-instructions-body"><ol>
			<li><a class="tasty-link"> cast iron skillet </a></li>
			<li><a class="tasty-link">Springform pan</a></li>
			<li><a class="tasty-link">cast iron skillet</a></li>
		</ol></div>
	</body></html>`)

	value, handled, err := cookiesAndCupsScraper.Fields["author"](ctx)
	if err != nil || !handled || value != "Shelly" {
		t.Fatalf("author = %#v handled=%v err=%v", value, handled, err)
	}
	value, handled, err = cookiesAndCupsScraper.Fields["equipment"](ctx)
	if err != nil || !handled {
		t.Fatalf("equipment: handled=%v err=%v", handled, err)
	}
	got, ok := value.([]string)
	if !ok {
		t.Fatalf("equipment type = %T", value)
	}
	want := []string{"cast iron skillet", "Springform pan"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("equipment = %#v, want %#v", got, want)
	}
}
