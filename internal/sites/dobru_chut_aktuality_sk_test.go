package sites

import "testing"

func TestShard5DobruChutAktualitySKInstructions(t *testing.T) {
	ctx := testContext(t, `<html><body><div class="procedure-list">
		<p> First step </p>
		<p>   </p>
		<p>Second <b>step</b></p>
	</div></body></html>`)
	if got, want := dobruChutAktualitySKInstructions(ctx), "First step\nSecond step"; got != want {
		t.Fatalf("instructions = %q, want %q", got, want)
	}
}

func TestShard5DobruChutAktualitySKKeywords(t *testing.T) {
	ctx := testContext(t, `<html><body></body></html>`)
	value, handled, err := dobruChutAktualitySKScraper.Fields["keywords"](ctx)
	if err != nil || !handled {
		t.Fatalf("keywords: handled=%v err=%v", handled, err)
	}
	if value != nil {
		t.Fatalf("keywords = %#v, want nil", value)
	}
}
