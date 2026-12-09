// Package bestimage ports the image ranking performed by recipe-scrapers'
// BestImagePlugin.
package bestimage

import (
	"net/url"
	"regexp"
	"strconv"
	"strings"
)

// Candidate is one image URL with optional dimensions and provenance.
//
// Source is optional. When empty it defaults to the argument the candidate
// arrived in: "primary", "schema", or "opengraph". Set it to "twitter" for
// Twitter meta images.
//
// Order is the final tie-breaker. Zero means the next first-seen position is
// assigned, which reproduces upstream's collection order when callers leave
// it unset. Non-zero values are used as supplied.
type Candidate struct {
	URL    string
	Width  int
	Height int
	Source string
	Order  int
}

// Select returns the best image candidate, or primary when selection is
// disabled or no candidate wins. The algorithm matches the pinned upstream
// BestImagePlugin: normalize URLs, merge duplicates by URL, score by area,
// source priority, HTTPS, then first-seen order, and keep the junk-URL quirks.
func Select(primary string, schemaImages []Candidate, meta []Candidate, enabled bool, baseURL string) string {
	if !enabled {
		return primary
	}

	candidates := collect(primary, schemaImages, meta, baseURL)
	if len(candidates) == 0 {
		return primary
	}
	if best := selectBest(candidates); best != "" {
		if isJunkURL(best) {
			return ""
		}
		return best
	}
	return primary
}

type candidate struct {
	url     string
	width   int
	height  int
	sources map[string]bool
	order   int
}

func collect(primary string, schemaImages []Candidate, meta []Candidate, baseURL string) []*candidate {
	var candidates []*candidate
	byURL := map[string]*candidate{}

	register := func(entry Candidate, defaultSource string) {
		normalized := normalizeURL(entry.URL, baseURL)
		if normalized == "" {
			return
		}

		source := entry.Source
		if source == "" {
			source = defaultSource
		}

		if existing, ok := byURL[normalized]; ok {
			existing.width = max(existing.width, entry.Width)
			existing.height = max(existing.height, entry.Height)
			existing.sources[source] = true
			return
		}

		order := entry.Order
		if order == 0 {
			order = len(candidates)
		}
		current := &candidate{
			url:     normalized,
			width:   entry.Width,
			height:  entry.Height,
			sources: map[string]bool{source: true},
			order:   order,
		}
		byURL[normalized] = current
		candidates = append(candidates, current)
	}

	register(Candidate{URL: primary}, "primary")
	for _, entry := range schemaImages {
		register(entry, "schema")
	}
	for _, entry := range meta {
		register(entry, "opengraph")
	}

	return candidates
}

type score struct {
	area     int64
	priority int
	secure   int
	order    int
}

func (s score) betterThan(other score) bool {
	if s.area != other.area {
		return s.area > other.area
	}
	if s.priority != other.priority {
		return s.priority > other.priority
	}
	if s.secure != other.secure {
		return s.secure > other.secure
	}
	return s.order > other.order
}

func selectBest(candidates []*candidate) string {
	bestScore := score{area: -1, priority: -1, secure: -1}
	var best *candidate

	for _, current := range candidates {
		currentScore := scoreCandidate(current)
		if currentScore.betterThan(bestScore) {
			best = current
			bestScore = currentScore
		}
	}

	if best == nil {
		return ""
	}
	return best.url
}

func scoreCandidate(current *candidate) score {
	if isJunkURL(current.url) {
		// Upstream uses the raw order here, so when every candidate is junk
		// the last one wins instead of the first.
		return score{area: -1, priority: 0, secure: 0, order: current.order}
	}

	width, height := current.dimensions()
	area := int64(0)
	if width != 0 && height != 0 {
		area = int64(width) * int64(height)
	} else if width != 0 || height != 0 {
		side := width
		if side == 0 {
			side = height
		}
		area = int64(side) * int64(side)
	}

	secure := 0
	if strings.HasPrefix(current.url, "https://") {
		secure = 1
	}

	return score{
		area:     area,
		priority: sourcePriority(current.sources),
		secure:   secure,
		order:    -current.order,
	}
}

func (c *candidate) dimensions() (int, int) {
	width, height := c.width, c.height
	if width != 0 && height != 0 {
		return width, height
	}

	if urlWidth, urlHeight, ok := dimensionsFromURL(c.url); ok {
		if width == 0 {
			width = urlWidth
		}
		if height == 0 {
			height = urlHeight
		}
	}

	return width, height
}

var (
	dimensionPattern   = regexp.MustCompile(`(?:^|[^0-9])([0-9]{3,5})[xX]([0-9]{3,5})(?:[^0-9]|$)`)
	queryWidthPattern  = regexp.MustCompile(`(?i)[?&](?:w|width)=([0-9]{3,5})`)
	queryHeightPattern = regexp.MustCompile(`(?i)[?&](?:h|height)=([0-9]{3,5})`)
	junkURLPattern     = regexp.MustCompile(`(?i)(?:^|[/._-])(?:favicon[\w-]*|apple-touch-icon|icon(?:[.-][\w-]+)?|logo(?:[._-][\w-]+)?|placeholder[\w-]*|default(?:[._-][\w-]+)?\.(?:jpe?g|png|webp|gif|avif))(?:[/._-]|$)`)
)

func dimensionsFromURL(raw string) (int, int, bool) {
	if raw == "" {
		return 0, 0, false
	}

	if match := dimensionPattern.FindStringSubmatch(raw); match != nil {
		width, widthErr := strconv.Atoi(match[1])
		height, heightErr := strconv.Atoi(match[2])
		if widthErr != nil || heightErr != nil {
			return 0, 0, false
		}
		return width, height, true
	}

	width, hasWidth := queryDimension(queryWidthPattern, raw)
	height, hasHeight := queryDimension(queryHeightPattern, raw)
	if hasWidth && hasHeight {
		return width, height, true
	}

	return 0, 0, false
}

func queryDimension(pattern *regexp.Regexp, raw string) (int, bool) {
	match := pattern.FindStringSubmatch(raw)
	if match == nil {
		return 0, false
	}
	value, err := strconv.Atoi(match[1])
	if err != nil {
		return 0, false
	}
	return value, true
}

func isJunkURL(raw string) bool {
	parsed, err := url.Parse(raw)
	if err != nil {
		return false
	}
	return junkURLPattern.MatchString(parsed.EscapedPath())
}

var sourcePriorities = map[string]int{
	"primary":   3,
	"schema":    2,
	"opengraph": 1,
	"twitter":   1,
}

func sourcePriority(sources map[string]bool) int {
	priority := 0
	for source := range sources {
		if value := sourcePriorities[source]; value > priority {
			priority = value
		}
	}
	return priority
}

func normalizeURL(raw, baseURL string) string {
	value := strings.TrimSpace(raw)
	if value == "" || strings.HasPrefix(value, "data:") {
		return ""
	}

	if strings.HasPrefix(value, "//") {
		value = "https:" + value
	} else if !strings.HasPrefix(value, "http://") && !strings.HasPrefix(value, "https://") {
		if base := resolveBaseURL(baseURL); base != "" {
			value = joinURL(base, value)
		}
	}

	parsed, err := url.Parse(value)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return ""
	}
	return value
}

func resolveBaseURL(raw string) string {
	value := strings.TrimSpace(raw)
	if value == "" {
		return ""
	}
	if strings.HasPrefix(value, "//") {
		return "https:" + value
	}
	if !strings.HasPrefix(value, "http://") && !strings.HasPrefix(value, "https://") {
		return "http://" + strings.TrimLeft(value, "/")
	}
	return value
}

func joinURL(base, reference string) string {
	baseURL, err := url.Parse(base)
	if err != nil {
		return ""
	}
	referenceURL, err := url.Parse(reference)
	if err != nil {
		return ""
	}
	// Python's urljoin returns absolute references unchanged. Keeping the raw
	// value preserves case and escaping that URL.String would rewrite.
	if referenceURL.IsAbs() {
		return reference
	}
	return baseURL.ResolveReference(referenceURL).String()
}
