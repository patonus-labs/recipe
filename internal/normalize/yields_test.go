package normalize

import (
	"errors"
	"testing"
)

func TestYieldsFixtures(t *testing.T) {
	tests := []struct {
		input any
		want  string
	}{
		// Ported from upstream test_get_yields.
		{"5", "5 servings"},

		// Ported from test_get_yields_leading_zeros.
		{"02 servings", "2 servings"},
		{"02 dozen", "2 dozen"},
		{"02 items", "2 items"},

		// Ported from test_get_yields_metric_weight_abbreviations.
		{"750g", "750 grams"},
		{"750 g di crema pasticcera", "750 grams"},
		{"1 kg dough", "1 kilogram"},
		{"2kg dough", "2 kilograms"},

		// Ported from test_get_yields_unit_abbreviations.
		{"1 kilogram", "1 kilogram"},
		{"2 kilograms", "2 kilograms"},
		{"16 oz", "16 ounces"},
		{"16oz dough", "16 ounces"},
		{"2 lb", "2 pounds"},
		{"1 lb dough", "1 pound"},
		{"2lbs", "2 pounds"},
		{"500ml", "500 milliliters"},
		{"250 ml sauce", "250 milliliters"},
		{"1 milliliter", "1 milliliter"},

		// Unit types and singular/plural formatting.
		{"1", "1 serving"},
		{"1.5", "1.5 servings"},
		{"1.25 cups", "1.25 cups"},
		{"0 servings", "0 servings"},
		{"2 batch", "2 batches"},
		{"2 loaf", "2 loaves"},
		{"2 grams", "2 grams"},
		{"3 gram", "3 grams"},
		{"1 hamburger bun", "1 hamburger bun"},
		{"2 hamburger buns", "2 hamburger buns"},
		{"1 cupcake", "1 cupcake"},
		{"2 cupcakes", "2 cupcakes"},
		{"1 gallon", "1 gallon"},
		{"1 g", "1 gram"},
		{"1/2 dozen", "1 dozen"},
		{"one dozen", "0 dozen"},

		// Longest type name wins; upstream's "dozen" and "batch" results
		// therefore lose to cookie/brownie.
		{"2 dozen cookies", "2 cookies"},
		{"2 batches of brownies", "2 brownies"},

		// Upstream's taquito plural is misspelled as "tacquitos".
		{"1 taquito", "1 taquito"},
		{"2 taquitos", "2 servings"},
		{"2 tacquitos", "2 tacquitos"},

		// Range handling and its two-step split quirks.
		{"4 to 6 servings", "6 servings"},
		{"Serves 4 to 6", "6 servings"},
		{"12 TO 15 cookies", "15 cookies"},
		{"12 To 15 cookies", "15 cookies"},
		{"12 to 15", "15 servings"},
		{"12to15", "12 servings"},
		{"12-15", "15 servings"},
		{"12 - 15 cookies", "12 cookies"},
		{"gluten-free 4-6 cookies", "4 servings"},

		// make/porzioni marker and generic fallbacks.
		{"makes 12", "12 items"},
		{"mAKES 12", "12 items"},
		{"Makes 8", "8 items"},
		{"porzioni", "0 items"},
		{"Porzioni 6 porzioni", "6 items"},
		{"serves 4", "4 servings"},
		{" ", "0 servings"},

		// Number extraction quirks.
		{".5 servings", "5 servings"},
		{"1,5 servings", "1 serving"},
		{"2.0 servings", "2 servings"},
		{"1.5 dozen", "1.5 dozen"},

		// Non-string accepted values.
		{5, "5 servings"},
		{5.0, "5 servings"},
		{1.0, "1 serving"},
		{1.5, "1.5 servings"},
		{0, "0 servings"},
		{[]string{"4", "750 grams"}, "750 grams"},
		{[]string{"4", "750g"}, "750 grams"},
		{[]string{"750", "750g"}, "750 grams"},
		{[]string{"4", "1 kg"}, "1 kilogram"},
		{[]string{"1 kilogram", "4"}, "1 kilogram"},
		{[]string{"4", "16 oz"}, "16 ounces"},
		{[]string{"4", "2 lb"}, "2 pounds"},
		{[]string{"4", "500ml"}, "500 milliliters"},
		{[]string{"Makes 12 cookies"}, "12 cookies"},
		{[]string{"batch"}, "0 batches"},
		{[]any{"4", 750.0}, "4 servings"},
	}

	for _, test := range tests {
		got, err := Yields(test.input)
		if err != nil {
			t.Errorf("Yields(%#v): unexpected error: %v", test.input, err)
			continue
		}
		if got != test.want {
			t.Errorf("Yields(%#v) = %q, want %q", test.input, got, test.want)
		}
	}
}

func TestYieldsErrors(t *testing.T) {
	tests := []struct {
		name  string
		input any
		want  error
	}{
		{"nil", nil, ErrElementNotFound},
		{"empty string", "", ErrEmptyYield},
		{"empty string list", []string{}, ErrEmptyYieldList},
		{"empty any list", []any{}, ErrEmptyYieldList},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := Yields(test.input)
			if !errors.Is(err, test.want) {
				t.Fatalf("Yields(%#v) error = %v, want %v", test.input, err, test.want)
			}
		})
	}
}
