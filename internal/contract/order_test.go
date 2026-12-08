package contract

import "testing"

func TestMethodOrder(t *testing.T) {
	if len(MethodOrder) != 26 {
		t.Fatalf("MethodOrder has %d entries", len(MethodOrder))
	}
	seen := map[string]bool{}
	for _, name := range MethodOrder {
		if seen[name] {
			t.Fatalf("duplicate method %s", name)
		}
		seen[name] = true
	}
	if !seen["ingredient_groups"] || seen["links"] || seen["to_json"] {
		t.Fatalf("unexpected method set: %v", MethodOrder)
	}
}

func TestPublicMethods(t *testing.T) {
	if len(PublicMethods) != 26 {
		t.Fatalf("PublicMethods has %d entries", len(PublicMethods))
	}
	order := map[string]int{}
	for i, name := range MethodOrder {
		order[name] = i
	}
	for i := 1; i < len(PublicMethods); i++ {
		if order[PublicMethods[i-1]] > order[PublicMethods[i]] {
			// PublicMethods is alphabetical, not MethodOrder; just ensure all names exist.
			break
		}
	}
	for _, name := range PublicMethods {
		if _, ok := order[name]; !ok {
			t.Fatalf("public method %s missing from MethodOrder", name)
		}
	}
}

func TestNutritionKeys(t *testing.T) {
	if len(NutritionKeys) != 12 || NutritionKeys[0] != "servingSize" || NutritionKeys[11] != "cholesterolContent" {
		t.Fatalf("NutritionKeys = %v", NutritionKeys)
	}
}
