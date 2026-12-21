package sites

import (
	"os"
	"testing"

	"github.com/patonus-labs/recipe/internal/schema"
)

func TestThePerfectLoafInstructionsOnFixture(t *testing.T) {
	html, err := os.ReadFile("../../testdata/sites/theperfectloaf.com/simple-weekday-sourdough-bread.html")
	if err != nil {
		t.Fatal(err)
	}
	ctx := testContext(t, string(html))

	value, handled, err := thePerfectLoafScraper.Fields["instructions"](ctx)
	if err != nil || !handled {
		t.Fatalf("instructions: handled=%v err=%v", handled, err)
	}
	steps, ok := value.([]schema.Instruction)
	if !ok {
		t.Fatalf("instructions type = %T", value)
	}
	if len(steps) != 8 {
		t.Fatalf("instructions len = %d, want 8", len(steps))
	}
	if steps[0].Name != "Levain" || steps[7].Name != "Bake" {
		t.Fatalf("instruction names = %q ... %q", steps[0].Name, steps[7].Name)
	}
	if steps[0].Text == steps[0].Name {
		t.Fatalf("instruction text duplicated name: %+v", steps[0])
	}
}
