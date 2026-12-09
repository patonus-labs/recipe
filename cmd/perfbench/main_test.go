package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRunCorpus(t *testing.T) {
	dir := t.TempDir()
	html := `<html><head><script type="application/ld+json">{"@context":"https://schema.org","@type":"Recipe","name":"Test","recipeIngredient":["1 thing"],"recipeInstructions":["do it"]}</script></head></html>`
	if err := os.WriteFile(filepath.Join(dir, "one.testhtml"), []byte(html), 0o600); err != nil {
		t.Fatal(err)
	}
	line := `{"case_id":"example.com/one","host":"example.com","url":"https://example.com/one","html_path":"one.testhtml"}` + "\n"
	if err := os.WriteFile(filepath.Join(dir, "baseline.jsonl"), []byte(line), 0o600); err != nil {
		t.Fatal(err)
	}
	res, err := run(options{baseline: filepath.Join(dir, "baseline.jsonl"), htmlRoot: dir, rounds: 2, warmup: 1})
	if err != nil {
		t.Fatal(err)
	}
	if res.Cases != 1 || res.Rounds != 2 || len(res.SecondsPerRound) != 2 {
		t.Fatalf("result = %+v", res)
	}
	if res.MeanMS <= 0 || res.AllocatedBytesPerCase <= 0 || res.AllocationsPerCase <= 0 {
		t.Fatalf("result = %+v", res)
	}
}

func TestLoadCorpusFilterAndLimit(t *testing.T) {
	dir := t.TempDir()
	html := `<html></html>`
	if err := os.WriteFile(filepath.Join(dir, "one.testhtml"), []byte(html), 0o600); err != nil {
		t.Fatal(err)
	}
	lines := `{"case_id":"a/one","host":"a","url":"https://a/one","html_path":"one.testhtml"}
{"case_id":"b/one","host":"b","url":"https://b/one","html_path":"one.testhtml"}
`
	if err := os.WriteFile(filepath.Join(dir, "baseline.jsonl"), []byte(lines), 0o600); err != nil {
		t.Fatal(err)
	}
	cases, _, err := loadCorpus(options{baseline: filepath.Join(dir, "baseline.jsonl"), htmlRoot: dir, host: "b"})
	if err != nil {
		t.Fatal(err)
	}
	if len(cases) != 1 || cases[0].ID != "b/one" {
		t.Fatalf("cases = %+v", cases)
	}
	cases, _, err = loadCorpus(options{baseline: filepath.Join(dir, "baseline.jsonl"), htmlRoot: dir, limit: 1})
	if err != nil {
		t.Fatal(err)
	}
	if len(cases) != 1 {
		t.Fatalf("cases = %+v", cases)
	}
}

func TestParseFlagsValidation(t *testing.T) {
	if _, err := parseFlags([]string{"--rounds", "0"}); err == nil {
		t.Fatal("rounds=0 accepted")
	}
	if _, err := parseFlags([]string{"--warmup", "-1"}); err == nil {
		t.Fatal("warmup=-1 accepted")
	}
}
