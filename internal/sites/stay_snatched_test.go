package sites

import "testing"

func TestStaySnatchedAuthor(t *testing.T) {
	ctx := testContext(t, `<html><body>
		<div class="wprm-recipe-block-container wprm-recipe-block-container-columns wprm-block-text-normal wprm-recipe-author-container">
			<a> Brandi Crawford </a>
		</div>
	</body></html>`)
	value, handled, err := staySnatchedScraper.Fields["author"](ctx)
	if err != nil || !handled {
		t.Fatalf("author: handled=%v err=%v", handled, err)
	}
	if got, want := value, " Brandi Crawford "; got != want {
		t.Fatalf("author = %q, want %q", got, want)
	}
}

func TestStaySnatchedAuthorMissingContainer(t *testing.T) {
	ctx := testContext(t, `<html><body>
		<div class="wprm-recipe-block-container wprm-recipe-block-container-columns wprm-block-text-normal wprm-recipe-author-container extra">
			<a>Someone else</a>
		</div>
	</body></html>`)
	value, handled, err := staySnatchedScraper.Fields["author"](ctx)
	if err != nil || !handled {
		t.Fatalf("author: handled=%v err=%v", handled, err)
	}
	if value != "Unknown" {
		t.Fatalf("author = %#v", value)
	}
}
