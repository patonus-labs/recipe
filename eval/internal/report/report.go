// Package report renders baseline and comparison reports.
package report

import (
	"fmt"
	"html"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/patonus-labs/recipe/eval/internal/baseline"
	"github.com/patonus-labs/recipe/eval/internal/compare"
	"github.com/patonus-labs/recipe/eval/internal/model"
)

func WriteMarkdown(path, content string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(content), 0o600)
}

func WriteHTML(path, title, markdown string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	doc := fmt.Sprintf("<!doctype html>\n<html><head><meta charset=\"utf-8\"><title>%s</title>\n"+
		"<style>body{font-family:system-ui,sans-serif;max-width:1100px;margin:2rem auto;padding:0 1rem}"+
		"pre{white-space:pre-wrap;line-height:1.45}table{border-collapse:collapse}td,th{border:1px solid #ccc;padding:4px 8px}</style>"+
		"</head><body><h1>%s</h1><pre>%s</pre></body></html>\n",
		html.EscapeString(title), html.EscapeString(title), html.EscapeString(markdown))
	return os.WriteFile(path, []byte(doc), 0o600)
}

func BaselineMarkdown(summary baseline.Summary, manifest *model.CaptureManifest) string {
	var b strings.Builder
	b.WriteString("# Python baseline report\n\n")
	if manifest != nil {
		fmt.Fprintf(&b, "- recipe-scrapers: `%s`\n", manifest.LibraryVersion)
		fmt.Fprintf(&b, "- Python: `%s`\n", manifest.PythonVersion)
		fmt.Fprintf(&b, "- commit: `%s`\n", manifest.Upstream.Commit)
		fmt.Fprintf(&b, "- cases: %d\n", manifest.Cases)
		fmt.Fprintf(&b, "- captured: %s\n", manifest.CapturedAt.Format("2006-01-02 15:04:05Z"))
		fmt.Fprintf(&b, "- baseline SHA-256: `%s`\n", manifest.BaselineSHA256)
	}
	fmt.Fprintf(&b, "- sites: %d\n", summary.Sites)
	fmt.Fprintf(&b, "- supported hosts: %d\n", summary.Supported)
	fmt.Fprintf(&b, "- schema present: %d/%d (%.1f%%)\n", summary.SchemaPresent, summary.Cases, pct(summary.SchemaPresent, summary.Cases))
	fmt.Fprintf(&b, "- OpenGraph present: %d/%d (%.1f%%)\n", summary.OpenGraphPresent, summary.Cases, pct(summary.OpenGraphPresent, summary.Cases))
	fmt.Fprintf(&b, "- top-level errors: %d\n", summary.TopLevelErrors)
	fmt.Fprintf(&b, "- total method time: %.1fs (avg %.2fms/case)\n\n", summary.TotalDurationMS/1000, summary.AvgCaseDurationMS)

	b.WriteString("## Field coverage\n\n")
	b.WriteString("| Field | Present | Missing | Errors | Implemented | Inherited | Present % | Expected checked | Expected mismatch | p50 ms | p95 ms |\n")
	b.WriteString("|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|\n")
	for _, f := range summary.FieldStats {
		fmt.Fprintf(&b, "| %s | %d | %d | %d | %d | %d | %.1f%% | %d | %d | %.2f | %.2f |\n",
			f.Field, f.Present, f.Missing, f.Errors, f.Implemented, f.Inherited,
			pct(f.Present, f.Cases), f.ExpectedChecked, f.ExpectedMismatch, f.P50MS, f.P95MS)
	}
	if len(summary.FieldErrors) > 0 {
		b.WriteString("\n## Top field errors\n\n")
		b.WriteString("| Field | Error | Count |\n|---|---|---:|\n")
		limit := min(len(summary.FieldErrors), 20)
		for _, e := range summary.FieldErrors[:limit] {
			fmt.Fprintf(&b, "| %s | %s | %d |\n", e.Field, e.Type, e.Count)
		}
	}
	if len(summary.Mismatches) > 0 {
		b.WriteString("\n## Expected JSON mismatches\n\n")
		b.WriteString("The live Python baseline disagrees with the upstream expected fixture. This flags stale fixtures or plugin changes; Python remains the oracle.\n\n")
		b.WriteString("| Case | Field | Expected | Actual |\n|---|---|---|---|\n")
		for _, m := range summary.Mismatches {
			fmt.Fprintf(&b, "| %s | %s | %s | %s |\n", m.CaseID, m.Field, truncate(fmt.Sprint(m.Expected), 100), truncate(fmt.Sprint(m.Actual), 100))
		}
		fmt.Fprintf(&b, "\nTotal mismatches: %d\n", summary.MismatchCount)
	}
	b.WriteString("\n## Notes\n\n")
	b.WriteString("- Python is the migration oracle; expected JSON is only a staleness check.\n")
	b.WriteString("- `implemented` is class-level and captured before plugin installation mutates the class.\n")
	b.WriteString("- `instructions` is the joined form; `instructions_list` is the canonical instruction representation.\n")
	b.WriteString("- Method timing is in-process and excludes process startup.\n")
	return b.String()
}

func CompareMarkdown(summary compare.Summary, fieldOrder []string) string {
	var b strings.Builder
	b.WriteString("# Go vs Python parity report\n\n")
	fmt.Fprintf(&b, "- cases: %d\n", summary.Cases)
	fmt.Fprintf(&b, "- passed: %d\n", summary.Passed)
	fmt.Fprintf(&b, "- failed: %d\n", summary.Failed)
	fmt.Fprintf(&b, "- critical diffs: %d\n", summary.Critical)
	fmt.Fprintf(&b, "- major diffs: %d\n", summary.Major)
	fmt.Fprintf(&b, "- minor diffs: %d\n", summary.Minor)
	fmt.Fprintf(&b, "- cases with candidate errors: %d\n\n", summary.CaseErrorCount)
	if len(summary.CaseErrors) > 0 {
		b.WriteString("## Candidate errors\n\n")
		b.WriteString("| Error | Cases |\n|---|---:|\n")
		for _, e := range summary.CaseErrors {
			fmt.Fprintf(&b, "| %s | %d |\n", e.Type, e.Count)
		}
		b.WriteString("\n")
	}
	b.WriteString("## Fields\n\n")
	b.WriteString("| Field | Compared | Passed | Exact | F1 |\n|---|---:|---:|---:|---:|\n")
	stats := append([]compare.FieldSummary(nil), summary.FieldStats...)
	sort.Slice(stats, func(i, j int) bool { return stats[i].Field < stats[j].Field })
	for _, f := range stats {
		fmt.Fprintf(&b, "| %s | %d | %d | %.3f | %.3f |\n", f.Field, f.Compared, f.Passed, f.Exact, f.F1)
	}
	b.WriteString("\n## Status counts\n\n")
	keys := make([]string, 0, len(summary.StatusCount))
	for k := range summary.StatusCount {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		fmt.Fprintf(&b, "- %s: %d\n", k, summary.StatusCount[k])
	}
	return b.String()
}

func pct(part, total int) float64 {
	if total == 0 {
		return 0
	}
	return 100 * float64(part) / float64(total)
}

func truncate(s string, n int) string {
	s = strings.ReplaceAll(s, "\n", " ")
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}
