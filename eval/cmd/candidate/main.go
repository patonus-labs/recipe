// Command candidate runs the Go recipe library against the eval JSONL stream.
package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/patonus-labs/recipe"
	"github.com/patonus-labs/recipe/eval/conformance"
	"github.com/patonus-labs/recipe/eval/internal/model"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "candidate:", err)
		os.Exit(1)
	}
}

func run() error {
	dec := json.NewDecoder(bufio.NewReaderSize(os.Stdin, 1<<20))
	enc := json.NewEncoder(os.Stdout)
	enc.SetEscapeHTML(false)
	for {
		var c model.Case
		err := dec.Decode(&c)
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("decode case: %w", err)
		}
		pred := model.Prediction{
			CaseID: c.ID,
			Host:   c.Host,
			Fields: map[string]model.PredictionField{},
		}
		html, err := os.ReadFile(c.HTMLPath)
		if err != nil {
			pred.Error = &model.Error{Type: "ReadError", Message: err.Error()}
		} else {
			scraped, scrapeErr := recipe.Scrape(
				html,
				c.URL,
				recipe.WithSupportedOnly(false),
				recipe.WithBestImage(true),
			)
			if scrapeErr != nil {
				pred.Error = &model.Error{Type: errorType(scrapeErr), Message: scrapeErr.Error()}
			} else {
				pred.Fields = conformance.Prediction(scraped).Fields
			}
		}
		if err := enc.Encode(pred); err != nil {
			return fmt.Errorf("encode prediction: %w", err)
		}
	}
}

func errorType(err error) string {
	switch {
	case errors.Is(err, recipe.ErrInvalidURL):
		return "ErrInvalidURL"
	case errors.Is(err, recipe.ErrUnsupportedSite):
		return "ErrUnsupportedSite"
	case errors.Is(err, recipe.ErrIncomplete):
		return "ErrIncomplete"
	case errors.Is(err, recipe.ErrNotFound):
		return "ErrNotFound"
	default:
		return fmt.Sprintf("%T", err)
	}
}
