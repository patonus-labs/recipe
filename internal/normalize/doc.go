// Package normalize ports the text, time, and yield helpers from the pinned
// upstream recipe-scrapers 15.14.0 release
// (recipe_scrapers/_utils.py).
//
// The ports are deliberately bug-for-bug compatible. Upstream quirks are
// preserved rather than fixed, including the heuristic that malformed
// negative ISO 8601 durations fall through to the time regex.
package normalize
