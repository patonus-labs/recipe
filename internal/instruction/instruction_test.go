package instruction

import "testing"

func TestClassify(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		text string
		want Kind
	}{
		{"plain step", "Mix the flour and water.", Step},
		{"polish tip", "Porada: Użyj dużego garnka.", Tip},
		{"polish tip spaced colon", "Porada : Nie wyrzucaj skórek.", Tip},
		{"polish plural", "Porady: Można dodać cynamon.", Tip},
		{"polish chef", "Porada Szefa: Warto dodać cytrynę.", Tip},
		{"english tip", "Tip: Use a dry white wine.", Tip},
		{"english note", "Note: The dough can be chilled overnight.", Tip},
		{"markdown tip", "**Porada**: Użyj blendera.", Tip},
		{"imperative tip", "Tip the noodles into the bowl.", Step},
		{"imperative tip colon", "Tip the noodles: serve at once.", Step},
		{"empty label body", "Tip:", Step},
	}
	for _, test := range cases {
		test := test
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			if got := Classify(test.text); got != test.want {
				t.Fatalf("Classify(%q) = %q, want %q", test.text, got, test.want)
			}
		})
	}
}

func TestEnsureStep(t *testing.T) {
	t.Parallel()
	kinds := []Kind{Tip, Tip}
	EnsureStep(kinds)
	for i, kind := range kinds {
		if kind != Step {
			t.Fatalf("kind %d = %q, want step", i, kind)
		}
	}

	kinds = []Kind{Step, Tip}
	EnsureStep(kinds)
	if kinds[0] != Step || kinds[1] != Tip {
		t.Fatalf("mixed kinds changed: %v", kinds)
	}
}
