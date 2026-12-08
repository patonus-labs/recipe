//nolint:misspell // fixture vocabulary
package sites

import "testing"

func TestHogarmaniaDurationsFromDurationObjects(t *testing.T) {
	ctx := testContext(t, `<html><head><script type="application/ld+json">
	{"@context":"https://schema.org","@type":"Recipe","name":"X",
	 "totalTime":{"@type":"Duration","@value":"P0DT1H10M0S"},
	 "prepTime":{"@type":"Duration","@value":"P0DT0H35M0S"},
	 "cookTime":{"@type":"Duration","maxValue":"PT40M"}}
	</script></head><body></body></html>`)
	want := map[string]any{"total_time": 70, "prep_time": 35, "cook_time": 40}
	for field, expected := range want {
		value, handled, err := hogarmaniaScraper.Fields[field](ctx)
		if err != nil || !handled {
			t.Fatalf("%s: handled=%v err=%v", field, handled, err)
		}
		if value != expected {
			t.Fatalf("%s = %#v, want %#v", field, value, expected)
		}
	}
}

func TestHogarmaniaTotalTimeFallsBackToPrepAndCook(t *testing.T) {
	ctx := testContext(t, `<html><head><script type="application/ld+json">
	{"@context":"https://schema.org","@type":"Recipe","name":"X",
	 "prepTime":{"@type":"Duration","@value":"PT10M"},
	 "cookTime":{"@type":"Duration","@value":"PT25M"}}
	</script></head><body></body></html>`)
	value, handled, err := hogarmaniaScraper.Fields["total_time"](ctx)
	if err != nil || !handled {
		t.Fatalf("total_time: handled=%v err=%v", handled, err)
	}
	if value != 35 {
		t.Fatalf("total_time = %#v, want 35", value)
	}
}

func TestHogarmaniaInstructionsFallbackUntilNextH2(t *testing.T) {
	ctx := testContext(t, `<html><body><main>
	<h2>Ingredientes</h2>
	<p>ignored</p>
	<h2>Elaboración paso a paso</h2>
	<p>First step</p>
	<p> </p>
	<h3>Tip</h3>
	<p>Second <strong>step</strong></p>
	<h2>Consejos</h2>
	<p>ignored too</p>
	</main></body></html>`)
	value, handled, err := hogarmaniaScraper.Fields["instructions"](ctx)
	if err != nil || !handled {
		t.Fatalf("instructions: handled=%v err=%v", handled, err)
	}
	want := "First step\nTip\nSecond step"
	if value != want {
		t.Fatalf("instructions = %q, want %q", value, want)
	}
}
