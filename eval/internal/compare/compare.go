// Package compare implements the case/field comparison engine for the eval.
package compare

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"math"
	"net/url"
	"os"
	"os/exec"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/patonus-labs/recipe/eval/internal/model"
	"golang.org/x/text/unicode/norm"
)

type Kind string

const (
	KindString Kind = "string"
	KindList   Kind = "list"
	KindTime   Kind = "time"
	KindURL    Kind = "url"
	KindMap    Kind = "map"
	KindGroups Kind = "groups"
	KindNumber Kind = "number"
	KindError  Kind = "error"
)

var FieldKinds = map[string]Kind{
	model.FieldTitle:               KindString,
	model.FieldDescription:         KindString,
	model.FieldAuthor:              KindString,
	model.FieldSiteName:            KindString,
	model.FieldLanguage:            KindString,
	model.FieldCanonicalURL:        KindURL,
	model.FieldHost:                KindString,
	model.FieldImage:               KindURL,
	model.FieldIngredients:         KindList,
	model.FieldInstructions:        KindString,
	model.FieldInstructionsList:    KindList,
	model.FieldIngredientGroups:    KindGroups,
	model.FieldCategory:            KindString,
	model.FieldCuisine:             KindString,
	model.FieldYields:              KindString,
	model.FieldPrepTime:            KindTime,
	model.FieldCookTime:            KindTime,
	model.FieldTotalTime:           KindTime,
	model.FieldRatings:             KindNumber,
	model.FieldRatingsCount:        KindNumber,
	model.FieldNutrients:           KindMap,
	model.FieldEquipment:           KindList,
	model.FieldKeywords:            KindList,
	model.FieldDietaryRestrictions: KindList,
	model.FieldCookingMethod:       KindString,
	model.FieldNotes:               KindList,
}

type Options struct {
	FuzzyThreshold float64
	TimeTolerance  float64
}

type Result struct {
	Field    string  `json:"field"`
	Kind     Kind    `json:"kind"`
	Status   string  `json:"status"`
	Severity string  `json:"severity"`
	Score    float64 `json:"score"`
	Python   any     `json:"python_value"`
	Go       any     `json:"go_value"`
	Detail   string  `json:"detail,omitempty"`
}

type CaseResult struct {
	CaseID     string   `json:"case_id"`
	Host       string   `json:"host"`
	Fields     []Result `json:"fields"`
	Pass       bool     `json:"pass"`
	Critical   int      `json:"critical"`
	Major      int      `json:"major"`
	Minor      int      `json:"minor"`
	Error      string   `json:"error,omitempty"`
	ErrorType  string   `json:"error_type,omitempty"`
	DurationMS float64  `json:"duration_ms,omitempty"`
}

type Summary struct {
	Cases          int             `json:"cases"`
	Passed         int             `json:"passed"`
	Failed         int             `json:"failed"`
	Critical       int             `json:"critical"`
	Major          int             `json:"major"`
	Minor          int             `json:"minor"`
	CaseErrorCount int             `json:"case_error_count"`
	CaseErrors     []CaseErrorStat `json:"case_errors"`
	FieldStats     []FieldSummary  `json:"field_stats"`
	StatusCount    map[string]int  `json:"status_counts"`
}

type CaseErrorStat struct {
	Type  string `json:"type"`
	Count int    `json:"count"`
}

type FieldSummary struct {
	Field    string  `json:"field"`
	Compared int     `json:"compared"`
	Passed   int     `json:"passed"`
	F1       float64 `json:"f1"`
	Exact    float64 `json:"exact_rate"`
}

func Case(py model.BaselineCase, candidate model.Prediction, opts Options) CaseResult {
	if opts.FuzzyThreshold == 0 {
		opts.FuzzyThreshold = 0.90
	}
	if opts.TimeTolerance == 0 {
		opts.TimeTolerance = 1
	}
	out := CaseResult{CaseID: py.CaseID, Host: py.Host}
	if candidate.Error != nil {
		out.Error = candidate.Error.Type + ": " + candidate.Error.Message
		out.ErrorType = candidate.Error.Type
		for _, field := range model.Fields {
			pyField, ok := py.Fields[field]
			if !ok {
				continue
			}
			res := Result{
				Field:    field,
				Kind:     FieldKinds[field],
				Status:   "error_difference",
				Severity: severityFor(field),
				Python:   pyField.Value,
				Detail:   "candidate error: " + candidate.Error.Type,
			}
			out.Fields = append(out.Fields, res)
			switch res.Severity {
			case "critical":
				out.Critical++
			case "major":
				out.Major++
			case "minor":
				out.Minor++
			}
		}
		return out
	}
	for _, field := range model.Fields {
		pyField, ok := py.Fields[field]
		if !ok {
			continue
		}
		goField, ok := candidate.Fields[field]
		if !ok {
			goField = model.PredictionField{Value: nil}
		}
		res := compareField(field, pyField, goField, opts)
		out.Fields = append(out.Fields, res)
		if isDiff(res.Status) {
			switch res.Severity {
			case "critical":
				out.Critical++
			case "major":
				out.Major++
			case "minor":
				out.Minor++
			}
		}
	}
	out.Pass = out.Critical == 0 && out.Error == ""
	return out
}

func compareField(field string, py model.FieldResult, goField model.PredictionField, opts Options) Result {
	kind := FieldKinds[field]
	res := Result{Field: field, Kind: kind, Python: py.Value, Go: goField.Value}
	severity := severityFor(field)
	res.Severity = severity
	switch {
	case py.Error != nil && goField.Error != nil:
		if py.Error.Type == goField.Error.Type {
			res.Status = "equal"
			res.Score = 1
		} else {
			res.Status = "error_difference"
			res.Detail = py.Error.Type + " vs " + goField.Error.Type
		}
		return res
	case py.Error != nil:
		if goField.Value == nil {
			res.Status = "equal"
			res.Score = 1
			res.Detail = "both fields unavailable"
		} else {
			res.Status = "go_extra"
			res.Detail = "python error: " + py.Error.Type
		}
		return res
	case goField.Error != nil:
		if py.Value == nil {
			res.Status = "equal"
			res.Score = 1
			res.Detail = "both fields unavailable"
		} else {
			res.Status = "go_missing"
			res.Detail = "go error: " + goField.Error.Type
		}
		return res
	}
	if isEmptyValue(py.Value) && isEmptyValue(goField.Value) {
		res.Status = "equal"
		res.Score = 1
		res.Detail = "both empty"
		return res
	}
	if py.Value == nil && goField.Value == nil {
		res.Status = "equal"
		res.Score = 1
		return res
	}
	if py.Value == nil {
		res.Status = "go_extra"
		return res
	}
	if goField.Value == nil {
		res.Status = "python_missing"
		return res
	}

	switch kind {
	case KindString:
		compareString(&res, fmt.Sprint(py.Value), fmt.Sprint(goField.Value), opts)
	case KindList:
		compareList(&res, toSlice(py.Value), toSlice(goField.Value), opts)
	case KindTime:
		compareTime(&res, py.Value, goField.Value, opts)
	case KindURL:
		compareURL(&res, fmt.Sprint(py.Value), fmt.Sprint(goField.Value))
	case KindMap:
		compareMap(&res, py.Value, goField.Value, opts)
	case KindGroups:
		compareGroups(&res, toSlice(py.Value), toSlice(goField.Value), opts)
	case KindNumber:
		compareNumber(&res, py.Value, goField.Value)
	default:
		compareString(&res, fmt.Sprint(py.Value), fmt.Sprint(goField.Value), opts)
	}
	if res.Status == "" {
		res.Status = "go_wrong"
	}
	return res
}

func severityFor(field string) string {
	if model.CoreFields[field] {
		return "critical"
	}
	switch field {
	case model.FieldDescription, model.FieldAuthor, model.FieldSiteName,
		model.FieldLanguage, model.FieldCanonicalURL, model.FieldCategory,
		model.FieldCuisine, model.FieldYields:
		return "major"
	default:
		return "minor"
	}
}

func compareString(res *Result, a, b string, opts Options) {
	if a == b {
		res.Status = "equal"
		res.Score = 1
		return
	}
	la, lb := Light(a), Light(b)
	if la == lb {
		res.Status = "equal_normalized"
		res.Score = 1
		return
	}
	ha, hb := Heavy(a), Heavy(b)
	if ha == hb {
		res.Status = "equal_heavy"
		res.Score = 1
		return
	}
	score := TokenF1(ha, hb)
	res.Score = score
	if score >= opts.FuzzyThreshold {
		res.Status = "semantic_equal"
		return
	}
	res.Status = "go_wrong"
}

func compareList(res *Result, a, b []any, opts Options) {
	as := stringSlice(a)
	bs := stringSlice(b)
	if equalStrings(as, bs) {
		res.Status = "equal"
		res.Score = 1
		return
	}
	al := normalizeSlice(as)
	bl := normalizeSlice(bs)
	if equalStrings(al, bl) {
		res.Status = "equal_normalized"
		res.Score = 1
		return
	}
	if equalStrings(sortedCopy(al), sortedCopy(bl)) {
		res.Status = "ordering_only"
		res.Score = 1
		return
	}
	f1 := listF1(al, bl, opts.FuzzyThreshold)
	res.Score = f1
	if f1 >= 0.98 {
		res.Status = "semantic_equal"
	} else {
		res.Status = "go_wrong"
		res.Detail = fmt.Sprintf("list F1 %.3f", f1)
	}
}

func compareGroups(res *Result, a, b []any, opts Options) {
	ga := normalizeGroups(a)
	gb := normalizeGroups(b)
	if equalStrings(ga, gb) {
		res.Status = "equal"
		res.Score = 1
		return
	}
	f1 := listF1(ga, gb, opts.FuzzyThreshold)
	res.Score = f1
	if f1 >= 0.95 {
		res.Status = "semantic_equal"
	} else {
		res.Status = "go_wrong"
		res.Detail = fmt.Sprintf("group F1 %.3f", f1)
	}
}

func compareTime(res *Result, a, b any, opts Options) {
	am, aok := minutes(a)
	bm, bok := minutes(b)
	if !aok || !bok {
		compareString(res, fmt.Sprint(a), fmt.Sprint(b), opts)
		return
	}
	if math.Abs(am-bm) <= opts.TimeTolerance {
		if am == bm {
			res.Status = "equal"
		} else {
			res.Status = "equal_normalized"
		}
		res.Score = 1
		return
	}
	res.Status = "go_wrong"
	res.Detail = fmt.Sprintf("%.1f vs %.1f minutes", am, bm)
}

func compareNumber(res *Result, a, b any) {
	af, aok := number(a)
	bf, bok := number(b)
	if !aok || !bok {
		compareURL(res, fmt.Sprint(a), fmt.Sprint(b))
		return
	}
	if af == bf {
		res.Status = "equal"
		res.Score = 1
		return
	}
	res.Status = "go_wrong"
	res.Detail = fmt.Sprintf("%v vs %v", a, b)
}

func compareURL(res *Result, a, b string) {
	if a == b {
		res.Status = "equal"
		res.Score = 1
		return
	}
	if NormalizeURL(a) == NormalizeURL(b) {
		res.Status = "equal_normalized"
		res.Score = 1
		return
	}
	res.Status = "go_wrong"
}

func compareMap(res *Result, a, b any, opts Options) {
	am, aok := a.(map[string]any)
	bm, bok := b.(map[string]any)
	if !aok || !bok {
		compareString(res, fmt.Sprint(a), fmt.Sprint(b), opts)
		return
	}
	if len(am) != len(bm) {
		res.Status = "go_wrong"
		res.Detail = fmt.Sprintf("%d vs %d keys", len(am), len(bm))
		return
	}
	for key, av := range am {
		bv, ok := bm[key]
		if !ok || Light(fmt.Sprint(av)) != Light(fmt.Sprint(bv)) {
			res.Status = "go_wrong"
			res.Detail = "map key " + key
			return
		}
	}
	res.Status = "equal_normalized"
	res.Score = 1
}

func Summarize(results []CaseResult) Summary {
	out := Summary{Cases: len(results), StatusCount: map[string]int{}, CaseErrors: nil}
	fields := map[string]*FieldSummary{}
	caseErrors := map[string]int{}
	for _, c := range results {
		if c.Pass {
			out.Passed++
		} else {
			out.Failed++
		}
		out.Critical += c.Critical
		out.Major += c.Major
		out.Minor += c.Minor
		if c.ErrorType != "" {
			out.CaseErrorCount++
			caseErrors[c.ErrorType]++
		}
		for _, f := range c.Fields {
			fs := fields[f.Field]
			if fs == nil {
				fs = &FieldSummary{Field: f.Field}
				fields[f.Field] = fs
			}
			fs.Compared++
			if f.Status == "equal" || f.Status == "equal_normalized" || f.Status == "equal_heavy" || f.Status == "semantic_equal" || f.Status == "ordering_only" {
				fs.Passed++
			}
			if f.Status == "equal" {
				fs.Exact += 1
			}
			fs.F1 += f.Score
			out.StatusCount[f.Status]++
		}
	}
	for _, fs := range fields {
		if fs.Compared > 0 {
			fs.Exact /= float64(fs.Compared)
			fs.F1 /= float64(fs.Compared)
		}
		out.FieldStats = append(out.FieldStats, *fs)
	}
	sort.Slice(out.FieldStats, func(i, j int) bool { return out.FieldStats[i].Field < out.FieldStats[j].Field })
	for typ, count := range caseErrors {
		out.CaseErrors = append(out.CaseErrors, CaseErrorStat{Type: typ, Count: count})
	}
	sort.Slice(out.CaseErrors, func(i, j int) bool {
		if out.CaseErrors[i].Count != out.CaseErrors[j].Count {
			return out.CaseErrors[i].Count > out.CaseErrors[j].Count
		}
		return out.CaseErrors[i].Type < out.CaseErrors[j].Type
	})
	return out
}

func isEmptyValue(value any) bool {
	switch v := value.(type) {
	case nil:
		return true
	case string:
		return v == ""
	case []any:
		return len(v) == 0
	case []string:
		return len(v) == 0
	case map[string]any:
		return len(v) == 0
	case map[string]string:
		return len(v) == 0
	default:
		return false
	}
}

func toSlice(v any) []any {
	switch x := v.(type) {
	case []any:
		return x
	case []string:
		out := make([]any, len(x))
		for i := range x {
			out[i] = x[i]
		}
		return out
	default:
		return []any{v}
	}
}

func stringSlice(v []any) []string {
	out := make([]string, 0, len(v))
	for _, item := range v {
		out = append(out, fmt.Sprint(item))
	}
	return out
}

func normalizeSlice(in []string) []string {
	out := make([]string, len(in))
	for i, s := range in {
		out[i] = Light(s)
	}
	return out
}

func normalizeGroups(in []any) []string {
	var out []string
	for _, item := range in {
		m, ok := item.(map[string]any)
		if !ok {
			out = append(out, Light(fmt.Sprint(item)))
			continue
		}
		purpose := Light(fmt.Sprint(m["purpose"]))
		if purpose == "<nil>" || purpose == "None" {
			purpose = ""
		}
		ingredients := normalizeSlice(stringSlice(toSlice(m["ingredients"])))
		out = append(out, purpose+"|"+strings.Join(ingredients, ";"))
	}
	sort.Strings(out)
	return out
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func sortedCopy(in []string) []string {
	out := append([]string(nil), in...)
	sort.Strings(out)
	return out
}

func listF1(a, b []string, threshold float64) float64 {
	used := make([]bool, len(b))
	matches := 0
	scoreSum := 0.0
	for _, x := range a {
		best := -1
		bestScore := 0.0
		for i, y := range b {
			if used[i] {
				continue
			}
			score := TokenF1(x, y)
			if score > bestScore {
				bestScore = score
				best = i
			}
		}
		if best >= 0 && bestScore >= threshold {
			used[best] = true
			matches++
			scoreSum += bestScore
		}
	}
	if len(a) == 0 && len(b) == 0 {
		return 1
	}
	if len(a) == 0 || len(b) == 0 {
		return 0
	}
	precision := float64(matches) / float64(len(b))
	recall := float64(matches) / float64(len(a))
	if precision+recall == 0 {
		return 0
	}
	return 2 * precision * recall / (precision + recall)
}

// Light removes HTML entities and collapses whitespace without changing case.
func Light(s string) string {
	s = html.UnescapeString(s)
	s = html.UnescapeString(s)
	s = norm.NFC.String(s)
	s = strings.ReplaceAll(s, "\u00a0", " ")
	s = strings.ReplaceAll(s, "\u200b", "")
	s = strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) {
			return ' '
		}
		return r
	}, s)
	return strings.Join(strings.Fields(s), " ")
}

// Heavy adds accent, case, and punctuation folding for fuzzy comparison.
func Heavy(s string) string {
	s = strings.ToLower(norm.NFD.String(Light(s)))
	var b strings.Builder
	for _, r := range s {
		switch {
		case unicode.Is(unicode.Mn, r):
			continue
		case unicode.IsLetter(r), unicode.IsDigit(r):
			b.WriteRune(r)
		case unicode.IsSpace(r):
			b.WriteRune(' ')
		default:
			b.WriteRune(' ')
		}
	}
	return strings.Join(strings.Fields(b.String()), " ")
}

func isDiff(status string) bool {
	switch status {
	case "equal", "equal_normalized", "equal_heavy", "semantic_equal", "ordering_only":
		return false
	default:
		return true
	}
}

func TokenF1(a, b string) float64 {
	at := strings.Fields(Heavy(a))
	bt := strings.Fields(Heavy(b))
	if len(at) == 0 && len(bt) == 0 {
		return 1
	}
	if len(at) == 0 || len(bt) == 0 {
		return 0
	}
	counts := map[string]int{}
	for _, t := range at {
		counts[t]++
	}
	overlap := 0
	for _, t := range bt {
		if counts[t] > 0 {
			counts[t]--
			overlap++
		}
	}
	precision := float64(overlap) / float64(len(bt))
	recall := float64(overlap) / float64(len(at))
	if precision+recall == 0 {
		return 0
	}
	return 2 * precision * recall / (precision + recall)
}

func NormalizeURL(s string) string {
	s = strings.TrimSpace(s)
	u, err := url.Parse(s)
	if err != nil || u.Host == "" {
		return Light(s)
	}
	u.Scheme = strings.ToLower(u.Scheme)
	u.Host = strings.ToLower(u.Host)
	if (u.Scheme == "http" && strings.HasSuffix(u.Host, ":80")) ||
		(u.Scheme == "https" && strings.HasSuffix(u.Host, ":443")) {
		u.Host = strings.TrimSuffix(strings.TrimSuffix(u.Host, ":80"), ":443")
	}
	u.Fragment = ""
	q := u.Query()
	u.RawQuery = q.Encode()
	return u.String()
}

func minutes(v any) (float64, bool) {
	switch x := v.(type) {
	case float64:
		return x, true
	case float32:
		return float64(x), true
	case int:
		return float64(x), true
	case int64:
		return float64(x), true
	case json.Number:
		f, err := x.Float64()
		return f, err == nil
	case string:
		x = strings.TrimSpace(x)
		if f, err := strconv.ParseFloat(x, 64); err == nil {
			return f, true
		}
		fields := strings.Fields(strings.ToLower(x))
		if len(fields) >= 2 {
			if f, err := strconv.ParseFloat(fields[0], 64); err == nil {
				switch strings.TrimSuffix(fields[1], "s") {
				case "h", "hr", "hour":
					return f * 60, true
				case "m", "min", "minute":
					return f, true
				}
			}
		}
	}
	return 0, false
}

func number(v any) (float64, bool) {
	return minutes(v)
}

func ReadPredictions(path string) ([]model.Prediction, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	dec := json.NewDecoder(bufio.NewReaderSize(file, 1<<20))
	var out []model.Prediction
	for {
		var p model.Prediction
		err := dec.Decode(&p)
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, nil
}

// RunCandidate reads JSONL cases from stdin and expects one prediction per
// line on stdout. The command is intentionally decoupled from the eval build
// so the library can be wired in after the core exists.
func RunCandidate(ctx context.Context, command []string, cases []model.Case) ([]model.Prediction, error) {
	if len(command) == 0 {
		return nil, fmt.Errorf("empty candidate command")
	}
	var input bytes.Buffer
	enc := json.NewEncoder(&input)
	for _, c := range cases {
		if err := enc.Encode(c); err != nil {
			return nil, fmt.Errorf("encode candidate case: %w", err)
		}
	}
	cmd := exec.CommandContext(ctx, command[0], command[1:]...) //nolint:gosec // candidate command is an explicit operator input.
	cmd.Stdin = &input
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	cmd.Stderr = os.Stderr
	cmd.WaitDelay = 10 * time.Second
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	dec := json.NewDecoder(bufio.NewReaderSize(stdout, 1<<20))
	var out []model.Prediction
	for {
		var p model.Prediction
		err := dec.Decode(&p)
		if err == io.EOF {
			break
		}
		if err != nil {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
			return nil, err
		}
		out = append(out, p)
	}
	if err := cmd.Wait(); err != nil {
		return nil, err
	}
	return out, nil
}
