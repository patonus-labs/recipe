package recipe

import "testing"

const bestImageSchema = `<html><head><script type="application/ld+json">{
  "@context":"https://schema.org","@type":"Recipe","name":"Image Comparison",
  "image":["https://images.example.com/recipe-320x240.jpg",
    {"@type":"ImageObject","url":"https://images.example.com/recipe-1280x720.jpg","width":1280,"height":720},
    "https://images.example.com/recipe-640x480.jpg"],
  "recipeIngredient":[],"recipeInstructions":[]
}</script></head></html>`

func TestBestImageSelection(t *testing.T) {
	t.Parallel()
	got, err := Scrape([]byte(bestImageSchema), "", WithSupportedOnly(false))
	if err != nil {
		t.Fatal(err)
	}
	if got.Image != "https://images.example.com/recipe-1280x720.jpg" {
		t.Fatalf("Image = %q", got.Image)
	}
}

func TestBestImageDisabled(t *testing.T) {
	t.Parallel()
	got, err := Scrape([]byte(bestImageSchema), "", WithSupportedOnly(false), WithBestImage(false))
	if err != nil {
		t.Fatal(err)
	}
	if got.Image != "https://images.example.com/recipe-320x240.jpg" {
		t.Fatalf("Image = %q", got.Image)
	}
}
