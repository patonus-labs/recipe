// Package contract records the upstream public method and nutrition ordering.
package contract

// MethodOrder is AbstractScraper.__dict__ order from recipe-scrapers 15.14.0.
var MethodOrder = []string{
	"author", "canonical_url", "site_name", "host", "language", "title",
	"ingredients", "ingredient_groups", "notes", "instructions",
	"instructions_list", "category", "yields", "description", "total_time",
	"cook_time", "prep_time", "cuisine", "cooking_method", "ratings",
	"ratings_count", "equipment", "nutrients", "dietary_restrictions",
	"image", "keywords",
}

// PublicMethods is the sorted subset exposed by dir(AbstractScraper), excluding
// soup, links, and to_json.
var PublicMethods = []string{
	"author", "canonical_url", "category", "cook_time", "cooking_method",
	"cuisine", "description", "dietary_restrictions", "equipment", "host",
	"image", "ingredient_groups", "ingredients", "instructions",
	"instructions_list", "keywords", "language", "notes", "nutrients",
	"prep_time", "ratings", "ratings_count", "site_name", "title",
	"total_time", "yields",
}

// NutritionKeys is the canonical nutrition key order.
var NutritionKeys = []string{
	"servingSize", "calories", "fatContent", "saturatedFatContent",
	"unsaturatedFatContent", "transFatContent", "carbohydrateContent",
	"sugarContent", "proteinContent", "sodiumContent", "fiberContent",
	"cholesterolContent",
}
