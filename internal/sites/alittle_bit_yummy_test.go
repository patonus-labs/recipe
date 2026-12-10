package sites

import (
	"strings"
	"testing"
)

func TestALittleBitYummyTokenStepsBounded(t *testing.T) {
	t.Parallel()

	var page strings.Builder
	page.WriteString(`<html><body><div id="method"><ol>`)
	for range 2000 {
		page.WriteString(`<li>step text`)
	}
	page.WriteString(`</ol></div></body></html>`)

	steps := alittleBitYummyTokenSteps([]byte(page.String()))
	if len(steps) > 512 {
		t.Fatalf("steps = %d, want at most 512", len(steps))
	}
	for i, step := range steps {
		if len(step) > 1<<20 {
			t.Fatalf("step %d is %d bytes, want at most 1 MiB", i, len(step))
		}
	}
}
