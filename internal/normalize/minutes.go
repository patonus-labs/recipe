package normalize

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Sentinel errors classify the failures that upstream signals with Python
// exceptions. Absence (upstream None) is reported by the boolean result of
// Minutes, not by an error.
var (
	ErrElementNotFound = errors.New("normalize: element not found")
	ErrInvalidTime     = errors.New("normalize: unexpected format for time element")
	ErrInvalidFraction = errors.New("normalize: unrecognized fraction format")
	ErrEmptyYield      = errors.New("normalize: cannot extract yield information from empty string")
	ErrEmptyYieldList  = errors.New("normalize: cannot extract yield information from empty list")
)

// Minutes ports upstream get_minutes. It accepts strings, integers, floats,
// booleans, and json.Number values.
//
// The integer result is the minute count. ok is false where upstream returns
// None: no time units were found, or the parsed time rounded to zero. An
// error is returned only for inputs where upstream raises.
func Minutes(value any) (minutes int, ok bool, err error) {
	if value == nil {
		return 0, false, ErrElementNotFound
	}

	switch v := value.(type) {
	case string:
		if n, parsed := parsePythonInt(v); parsed {
			if n < 0 {
				return 0, false, nil
			}
			return n, true, nil
		}
		return minutesFromText(v)
	case bool:
		if v {
			return 1, true, nil
		}
		return 0, true, nil
	case int:
		return nonNegativeMinutes(v)
	case int8:
		return nonNegativeMinutes(int(v))
	case int16:
		return nonNegativeMinutes(int(v))
	case int32:
		return nonNegativeMinutes(int(v))
	case int64:
		return nonNegativeMinutes(int(v))
	case uint:
		return int(v), true, nil
	case uint8:
		return int(v), true, nil
	case uint16:
		return int(v), true, nil
	case uint32:
		return int(v), true, nil
	case uint64:
		if v > uint64(^uint(0)>>1) {
			return 0, false, nil
		}
		return int(v), true, nil
	case float32:
		return minutesFromFloat(float64(v))
	case float64:
		return minutesFromFloat(v)
	case json.Number:
		if n, parsed := parsePythonInt(string(v)); parsed {
			return n, true, nil
		}
		f, floatErr := parsePythonFloat(string(v))
		if floatErr != nil {
			return 0, false, fmt.Errorf("%w: %q", ErrInvalidTime, string(v))
		}
		return minutesFromFloat(f)
	default:
		return 0, false, fmt.Errorf("%w: %T", ErrInvalidTime, value)
	}
}

func minutesFromFloat(f float64) (int, bool, error) {
	if math.IsNaN(f) || math.IsInf(f, 0) {
		return 0, false, fmt.Errorf("%w: %v", ErrInvalidTime, f)
	}
	if f < 0 {
		return 0, false, nil
	}
	return int(f), true, nil
}

func nonNegativeMinutes(value int) (int, bool, error) {
	if value < 0 {
		return 0, false, nil
	}
	return value, true, nil
}

func minutesFromText(text string) (int, bool, error) {
	timeText := text
	trimmed := strings.TrimSpace(text)
	upper := strings.ToUpper(trimmed)
	// Negative durations are not valid recipe times. Reject both leading-sign
	// forms and malformed ISO durations with the sign inside the period
	// (for example PT-475323H41M52S).
	if strings.HasPrefix(trimmed, "-") || (strings.HasPrefix(upper, "P") && strings.Contains(trimmed, "-")) {
		return 0, false, nil
	}

	// Upstream partitions at the first hyphen and then at the first " to "
	// before attempting ISO parsing. This is why malformed negative ISO
	// durations can fall through to the time regex.
	if i := strings.Index(timeText, "-"); i >= 0 {
		timeText = timeText[i+1:]
	}
	if i := strings.Index(timeText, " to "); i >= 0 {
		timeText = timeText[i+len(" to "):]
	}

	if strings.HasPrefix(timeText, "P") && strings.Contains(timeText, "T") {
		if totalSeconds, parsed := parseISODurationSeconds(timeText); parsed {
			return isoTotalMinutes(totalSeconds)
		}
		if totalSeconds, parsed := parseISOAlternativeSeconds(timeText); parsed {
			return isoTotalMinutes(totalSeconds)
		}
	}

	units := matchTimeUnits(timeText)
	if units.empty() {
		return 0, false, nil
	}

	days := 0.0
	hours := 0.0
	minutes := 0.0
	seconds := 0.0
	var err error
	if units.days != "" {
		if days, err = parsePythonFloat(units.days); err != nil {
			return 0, false, err
		}
	}
	if units.hours != "" {
		if hours, err = Fraction(units.hours); err != nil {
			return 0, false, err
		}
	}
	if units.minutes != "" {
		if minutes, err = parsePythonFloat(units.minutes); err != nil {
			return 0, false, err
		}
	}
	if units.seconds != "" {
		if seconds, err = parsePythonFloat(units.seconds); err != nil {
			return 0, false, err
		}
	}

	total := minutes + hours*60 + days*24*60 + seconds/60
	// CPython's one-argument round is round-half-to-even.
	rounded := int(math.RoundToEven(total))
	if rounded == 0 {
		return 0, false, nil
	}
	return rounded, true, nil
}

// Fraction ports upstream _extract_fractional. It understands decimals,
// unicode fractions, "1 1/2" mixed numbers, and simple "n/d" fractions.
func Fraction(input string) (float64, error) {
	input = pythonTrim(input)

	// Upstream iterates a dict, so the first unicode fraction in that order
	// wins when several are present.
	for _, f := range unicodeFractions {
		if strings.Contains(input, f.glyph) {
			wholePart, _, _ := strings.Cut(input, f.glyph)
			whole := 0.0
			if wholePart != "" {
				var err error
				whole, err = parsePythonFloat(wholePart)
				if err != nil {
					return 0, fractionFloatError(wholePart, err)
				}
			}
			return whole + f.value, nil
		}
	}

	if f, err := parsePythonFloat(input); err == nil {
		return f, nil
	}

	if strings.Contains(input, " ") && strings.Contains(input, "/") {
		wholePart, fractionalPart, _ := strings.Cut(input, " ")
		parts := strings.Split(fractionalPart, "/")
		if len(parts) != 2 {
			return 0, fmt.Errorf("%w: %q", ErrInvalidFraction, input)
		}
		whole, err := parsePythonFloat(wholePart)
		if err != nil {
			return 0, fractionFloatError(wholePart, err)
		}
		numerator, err := parsePythonFloat(parts[0])
		if err != nil {
			return 0, fractionFloatError(parts[0], err)
		}
		denominator, err := parsePythonFloat(parts[1])
		if err != nil {
			return 0, fractionFloatError(parts[1], err)
		}
		if denominator == 0 {
			return 0, fmt.Errorf("%w: division by zero in %q", ErrInvalidFraction, input)
		}
		return whole + numerator/denominator, nil
	}

	if strings.Contains(input, "/") {
		parts := strings.Split(input, "/")
		if len(parts) != 2 {
			return 0, fmt.Errorf("%w: %q", ErrInvalidFraction, input)
		}
		numerator, err := parsePythonFloat(parts[0])
		if err != nil {
			return 0, fractionFloatError(parts[0], err)
		}
		denominator, err := parsePythonFloat(parts[1])
		if err != nil {
			return 0, fractionFloatError(parts[1], err)
		}
		if denominator == 0 {
			return 0, fmt.Errorf("%w: division by zero in %q", ErrInvalidFraction, input)
		}
		return numerator / denominator, nil
	}

	return 0, fmt.Errorf("%w: %q", ErrInvalidFraction, input)
}

func fractionFloatError(part string, err error) error {
	return fmt.Errorf("%w: cannot convert %q to float: %w", ErrInvalidFraction, part, err)
}

var unicodeFractions = [...]struct {
	glyph string
	value float64
}{
	{"½", 0.5},
	{"⅓", 1.0 / 3.0},
	{"⅔", 2.0 / 3.0},
	{"¼", 0.25},
	{"¾", 0.75},
	{"⅕", 0.2},
	{"⅖", 0.4},
	{"⅗", 0.6},
	{"⅘", 0.8},
	{"⅙", 1.0 / 6.0},
	{"⅚", 5.0 / 6.0},
	{"⅛", 0.125},
	{"⅜", 0.375},
	{"⅝", 0.625},
	{"⅞", 0.875},
}

// pySpaceClass is the Unicode-mode equivalent of Python's re \s character
// class. It is spliced into the compiled regexes below.
const pySpaceClass = `\t\n\v\f\r \x{1c}-\x{1f}\x{85}\x{a0}\x{1680}\x{2000}-\x{200a}\x{2028}\x{2029}\x{202f}\x{205f}\x{3000}`

var timeRegex = regexp.MustCompile(
	`(?i)(?:[^\p{Nd}]*(?P<days>\p{Nd}+)[` + pySpaceClass + `]*(?:days|D))?` +
		`(?:[^\p{Nd}]*(?P<hours>[\p{Nd}.\/?` + pySpaceClass + `¼½¾⅓⅔⅕⅖⅗]+)[` + pySpaceClass + `]*(?:hours|hrs|hr|h|óra|:))?` +
		`(?:[^\p{Nd}]*(?P<minutes>\p{Nd}+)[` + pySpaceClass + `]*(?:minutes|mins|min|m|perc|\z))?` +
		`(?:[^\p{Nd}]*(?P<seconds>\p{Nd}+)[` + pySpaceClass + `]*(?:seconds|secs|sec|s))?`,
)

type timeUnits struct {
	days    string
	hours   string
	minutes string
	seconds string
}

func (u timeUnits) empty() bool {
	return u.days == "" && u.hours == "" && u.minutes == "" && u.seconds == ""
}

func matchTimeUnits(text string) timeUnits {
	match := timeRegex.FindStringSubmatch(text)
	if match == nil {
		return timeUnits{}
	}
	get := func(name string) string {
		i := timeRegex.SubexpIndex(name)
		if i <= 0 || i >= len(match) {
			return ""
		}
		return match[i]
	}
	return timeUnits{
		days:    get("days"),
		hours:   get("hours"),
		minutes: get("minutes"),
		seconds: get("seconds"),
	}
}

// parseISODurationSeconds implements the subset of isodate 0.7.2's
// parse_duration that affects total_seconds(). Years and months are parsed but
// deliberately do not contribute, matching Duration.total_seconds(). The sign
// is applied as isodate applies it. Non-period strings are handled by
// parseISOAlternativeSeconds, mirroring isodate's date-time fallback.
func parseISODurationSeconds(s string) (float64, bool) {
	i := 0
	sign := 1.0
	if i < len(s) && (s[i] == '+' || s[i] == '-') {
		if s[i] == '-' {
			sign = -1
		}
		i++
	}
	if i >= len(s) || s[i] != 'P' {
		return 0, false
	}
	i++
	// isodate's ISO8601_PERIOD_REGEX has P(?!\b): the character after P must
	// be a word character.
	if i >= len(s) || !isASCIIWord(s[i]) {
		return 0, false
	}

	total := 0.0
	stage := 0
	dateComponents := [...]struct {
		designator byte
		scale      float64
	}{
		{'Y', 0},
		{'M', 0},
		{'W', 7 * 24 * 60 * 60},
		{'D', 24 * 60 * 60},
	}
	for i < len(s) && s[i] != 'T' {
		value, designator, next, ok := scanISOComponent(s, i)
		if !ok {
			return 0, false
		}
		found := -1
		for j := stage; j < len(dateComponents); j++ {
			if dateComponents[j].designator == designator {
				found = j
				break
			}
		}
		if found < 0 || found >= len(dateComponents) {
			return 0, false
		}
		total += value * dateComponents[found].scale //nolint:gosec // found bounds checked above
		stage = found + 1
		i = next
	}

	if i < len(s) && s[i] == 'T' {
		i++
		stage = 0
		timeComponents := [...]struct {
			designator byte
			scale      float64
		}{
			{'H', 60 * 60},
			{'M', 60},
			{'S', 1},
		}
		for i < len(s) {
			value, designator, next, ok := scanISOComponent(s, i)
			if !ok {
				return 0, false
			}
			found := -1
			for j := stage; j < len(timeComponents); j++ {
				if timeComponents[j].designator == designator {
					found = j
					break
				}
			}
			if found < 0 || found >= len(timeComponents) {
				return 0, false
			}
			total += value * timeComponents[found].scale //nolint:gosec // found bounds checked above
			stage = found + 1
			i = next
		}
	}

	if i != len(s) {
		return 0, false
	}
	return sign * total, true
}

func scanISOComponent(s string, start int) (value float64, designator byte, next int, ok bool) {
	i := start
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		i++
	}
	if i == start {
		return 0, 0, 0, false
	}
	if i < len(s) && (s[i] == '.' || s[i] == ',') {
		i++
		fractionStart := i
		for i < len(s) && s[i] >= '0' && s[i] <= '9' {
			i++
		}
		if i == fractionStart {
			return 0, 0, 0, false
		}
	}
	if i >= len(s) {
		return 0, 0, 0, false
	}
	number := strings.ReplaceAll(s[start:i], ",", ".")
	parsed, err := strconv.ParseFloat(number, 64)
	if err != nil {
		return 0, 0, 0, false
	}
	return parsed, s[i], i + 1, true
}

func isoTotalMinutes(totalSeconds float64) (int, bool, error) {
	totalMinutes := math.Ceil(totalSeconds / 60)
	if totalMinutes == 0 {
		return 0, false, nil
	}
	return int(totalMinutes), true, nil
}

func isASCIIWord(b byte) bool {
	return b == '_' || (b >= '0' && b <= '9') || (b >= 'A' && b <= 'Z') || (b >= 'a' && b <= 'z')
}

// parseISOAlternativeSeconds ports the fallback isodate.parse_duration path:
// when the period grammar does not match a string that starts with P, isodate
// parses the rest as a date-time and reports only the date's day-of-month and
// the time of day as a timedelta.
func parseISOAlternativeSeconds(s string) (float64, bool) {
	if !strings.HasPrefix(s, "P") {
		return 0, false
	}
	rest := s[1:]
	if strings.Count(rest, "T") != 1 {
		return 0, false
	}
	datePart, timePart, _ := strings.Cut(rest, "T")
	day, ok := parseISOAlternativeDate(datePart)
	if !ok {
		return 0, false
	}
	hour, minute, second, microsecond, ok := parseISOAlternativeTime(timePart)
	if !ok {
		return 0, false
	}
	return float64(day)*24*60*60 +
		float64(hour)*60*60 +
		float64(minute)*60 +
		float64(second) +
		float64(microsecond)/1e6, true
}

// parseISOAlternativeDate parses the basic (hyphen-free) date forms that can
// reach this fallback. Extended forms always contain "-" and are consumed by
// Minutes' earlier partition at the first hyphen, so upstream never reaches
// them from a time field.
func parseISOAlternativeDate(s string) (dayOfMonth int, ok bool) {
	if isASCIIDigits(s) {
		switch len(s) {
		case 8:
			year, _ := strconv.Atoi(s[0:4])
			month, _ := strconv.Atoi(s[4:6])
			day, _ := strconv.Atoi(s[6:8])
			if !validISODate(year, month, day) {
				return 0, false
			}
			return day, true
		case 7:
			year, _ := strconv.Atoi(s[0:4])
			ordinal, _ := strconv.Atoi(s[4:7])
			return isodateOrdinalDay(year, ordinal)
		case 6:
			year, _ := strconv.Atoi(s[0:4])
			month, _ := strconv.Atoi(s[4:6])
			if !validISODate(year, month, 1) {
				return 0, false
			}
			return 1, true
		case 4:
			year, _ := strconv.Atoi(s)
			if year < 1 || year > 9999 {
				return 0, false
			}
			return 1, true
		case 2:
			century, _ := strconv.Atoi(s)
			year := century*100 + 1
			if year < 1 || year > 9999 {
				return 0, false
			}
			return 1, true
		default:
			return 0, false
		}
	}

	if len(s) == 8 && s[4] == 'W' && isASCIIDigits(s[0:4]) && isASCIIDigits(s[5:7]) && isASCIIDigits(s[7:8]) {
		return isodateWeekDay(s[0:4], s[5:7], s[7:8])
	}
	if len(s) == 7 && s[4] == 'W' && isASCIIDigits(s[0:4]) && isASCIIDigits(s[5:7]) {
		return isodateWeekDay(s[0:4], s[5:7], "1")
	}
	return 0, false
}

func isodateOrdinalDay(year, ordinal int) (int, bool) {
	if year < 1 || year > 9999 || ordinal < 0 {
		return 0, false
	}
	start := time.Date(year, time.January, 1, 0, 0, 0, 0, time.UTC)
	result := start.AddDate(0, 0, ordinal-1)
	if result.Year() < 1 || result.Year() > 9999 {
		return 0, false
	}
	return result.Day(), true
}

func isodateWeekDay(yearDigits, weekDigits, dayDigits string) (int, bool) {
	year, _ := strconv.Atoi(yearDigits)
	week, _ := strconv.Atoi(weekDigits)
	day, _ := strconv.Atoi(dayDigits)
	if year < 1 || year > 9999 {
		return 0, false
	}
	start := time.Date(year, time.January, 1, 0, 0, 0, 0, time.UTC)
	_, startWeek := start.ISOWeek()
	startDay := int(start.Weekday())
	if startDay == 0 {
		startDay = 7
	}
	weeks := week
	if startWeek == 1 {
		weeks--
	}
	result := start.AddDate(0, 0, 7*weeks-startDay+day)
	if result.Year() < 1 || result.Year() > 9999 {
		return 0, false
	}
	return result.Day(), true
}

func parseISOAlternativeTime(s string) (hour, minute, second, microsecond int, ok bool) {
	s = stripISOTimezone(s)

	if strings.Contains(s, ":") {
		parts := strings.Split(s, ":")
		switch len(parts) {
		case 3:
			if len(parts[0]) != 2 || len(parts[1]) != 2 || !isASCIIDigits(parts[0]) || !isASCIIDigits(parts[1]) {
				return 0, 0, 0, 0, false
			}
			secondDigits, fraction, hasFraction := splitISOFraction(parts[2])
			if !isASCIIDigits(secondDigits) || len(secondDigits) != 2 || (hasFraction && fraction == "") {
				return 0, 0, 0, 0, false
			}
			hour, _ = strconv.Atoi(parts[0])
			minute, _ = strconv.Atoi(parts[1])
			second, _ = strconv.Atoi(secondDigits)
			microsecond = secondsFractionMicro(fraction)
			if !validISOTime(hour, minute, second, microsecond) {
				return 0, 0, 0, 0, false
			}
			return hour, minute, second, microsecond, true
		case 2:
			if len(parts[0]) != 2 || !isASCIIDigits(parts[0]) {
				return 0, 0, 0, 0, false
			}
			minuteDigits, fraction, hasFraction := splitISOFraction(parts[1])
			if !isASCIIDigits(minuteDigits) || len(minuteDigits) != 2 || (hasFraction && fraction == "") {
				return 0, 0, 0, 0, false
			}
			hour, _ = strconv.Atoi(parts[0])
			minute, _ = strconv.Atoi(minuteDigits)
			var parsed bool
			second, microsecond, parsed = fractionalUnitToTime(fraction, 60)
			if !parsed || !validISOTime(hour, minute, second, microsecond) {
				return 0, 0, 0, 0, false
			}
			return hour, minute, second, microsecond, true
		default:
			return 0, 0, 0, 0, false
		}
	}

	digits, fraction, hasFraction := splitISOFraction(s)
	if !isASCIIDigits(digits) || (hasFraction && fraction == "") {
		return 0, 0, 0, 0, false
	}
	switch len(digits) {
	case 6:
		hour, _ = strconv.Atoi(digits[0:2])
		minute, _ = strconv.Atoi(digits[2:4])
		second, _ = strconv.Atoi(digits[4:6])
		microsecond = secondsFractionMicro(fraction)
	case 4:
		hour, _ = strconv.Atoi(digits[0:2])
		minute, _ = strconv.Atoi(digits[2:4])
		var parsed bool
		second, microsecond, parsed = fractionalUnitToTime(fraction, 60)
		if !parsed {
			return 0, 0, 0, 0, false
		}
	case 2:
		hour, _ = strconv.Atoi(digits)
		var parsed bool
		minute, second, microsecond, parsed = fractionalHourToTime(fraction)
		if !parsed {
			return 0, 0, 0, 0, false
		}
	default:
		return 0, 0, 0, 0, false
	}
	if !validISOTime(hour, minute, second, microsecond) {
		return 0, 0, 0, 0, false
	}
	return hour, minute, second, microsecond, true
}

func splitISOFraction(s string) (digits, fraction string, hasFraction bool) {
	if i := strings.LastIndexAny(s, ".,"); i >= 0 {
		return s[:i], s[i+1:], true
	}
	return s, "", false
}

func secondsFractionMicro(fraction string) int {
	if fraction == "" {
		return 0
	}
	if len(fraction) > 6 {
		fraction = fraction[:6]
	}
	for len(fraction) < 6 {
		fraction += "0"
	}
	micro, _ := strconv.Atoi(fraction)
	return micro
}

func fractionalUnitToTime(fraction string, scale float64) (second, microsecond int, ok bool) {
	if fraction == "" {
		return 0, 0, true
	}
	value, err := parsePythonFloat("0." + fraction)
	if err != nil {
		return 0, 0, false
	}
	totalMicroseconds := int(math.Floor(value * scale * 1e6))
	second = totalMicroseconds / 1_000_000
	microsecond = totalMicroseconds % 1_000_000
	return second, microsecond, true
}

func fractionalHourToTime(fraction string) (minute, second, microsecond int, ok bool) {
	if fraction == "" {
		return 0, 0, 0, true
	}
	value, err := parsePythonFloat("0." + fraction)
	if err != nil {
		return 0, 0, 0, false
	}
	totalMicroseconds := int(math.Floor(value * 60 * 60 * 1e6))
	minute = totalMicroseconds / (60 * 1_000_000)
	remainder := totalMicroseconds % (60 * 1_000_000)
	second = remainder / 1_000_000
	microsecond = remainder % 1_000_000
	return minute, second, microsecond, true
}

func validISOTime(hour, minute, second, microsecond int) bool {
	return hour >= 0 && hour < 24 &&
		minute >= 0 && minute < 60 &&
		second >= 0 && second < 60 &&
		microsecond >= 0 && microsecond < 1_000_000
}

func stripISOTimezone(s string) string {
	if strings.HasSuffix(s, "Z") {
		return s[:len(s)-1]
	}
	for i := len(s) - 1; i >= 0; i-- {
		if s[i] != '+' && s[i] != '-' {
			continue
		}
		if validISOTimezone(s[i:]) {
			return s[:i]
		}
		break
	}
	return s
}

func validISOTimezone(s string) bool {
	if len(s) < 3 || (s[0] != '+' && s[0] != '-') {
		return false
	}
	switch len(s) {
	case 3:
		return isASCIIDigits(s[1:3])
	case 5:
		return isASCIIDigits(s[1:5])
	case 6:
		return s[3] == ':' && isASCIIDigits(s[1:3]) && isASCIIDigits(s[4:6])
	default:
		return false
	}
}

func validISODate(year, month, day int) bool {
	if year < 1 || year > 9999 || month < 1 || month > 12 || day < 1 || day > 31 {
		return false
	}
	t := time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.UTC)
	return t.Year() == year && int(t.Month()) == month && t.Day() == day
}

func isASCIIDigits(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}
