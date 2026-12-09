package dom

import (
	"bytes"
	"io"
)

type inertSpan struct {
	start int
	end   int
}

// StripInert removes HTML comments and the contents of style elements. It
// preserves style elements themselves and never looks inside raw-text
// elements such as script, textarea, or noscript. The returned slice aliases
// input when nothing needs removing.
func StripInert(input []byte) []byte {
	ranges := inertRanges(input)
	if len(ranges) == 0 {
		return input
	}
	out := make([]byte, 0, len(input))
	position := 0
	for _, span := range ranges {
		out = append(out, input[position:span.start]...)
		position = span.end
	}
	out = append(out, input[position:]...)
	return out
}

func inertRanges(input []byte) []inertSpan {
	if !bytes.Contains(input, []byte("<style")) && !bytes.Contains(input, []byte("<STYLE")) && !bytes.Contains(input, []byte("<!--")) {
		return nil
	}
	var ranges []inertSpan
	i := 0
	for i < len(input) {
		if input[i] != '<' {
			next := bytes.IndexByte(input[i:], '<')
			if next < 0 {
				break
			}
			i += next
			continue
		}
		if bytes.HasPrefix(input[i:], []byte("<!--")) {
			end := bytes.Index(input[i+4:], []byte("-->"))
			if end < 0 {
				break
			}
			stop := i + 4 + end + 3
			ranges = append(ranges, inertSpan{start: i, end: stop})
			i = stop
			continue
		}
		if i+1 >= len(input) {
			break
		}
		j := i + 1
		if input[j] == '/' || input[j] == '!' || input[j] == '?' {
			j++
		}
		start := j
		for j < len(input) && isTagNameByte(input[j]) {
			j++
		}
		name := input[start:j]
		tagEnd := findTagEnd(input, j)
		if tagEnd < 0 {
			break
		}
		if tagNameEquals(name, "style") && input[i+1] != '/' {
			closeStart, _ := findCloseTag(input, tagEnd+1, name)
			if closeStart < 0 {
				// An unclosed raw-text element consumes the rest of the
				// document. Stop instead of interpreting its contents as
				// markup; this also keeps the scan linear when adversarial
				// input repeats unclosed style tags.
				break
			}
			if closeStart > tagEnd+1 {
				ranges = append(ranges, inertSpan{start: tagEnd + 1, end: closeStart})
			}
			i = closeStart
			continue
		}
		if isRawTextTag(name) && input[i+1] != '/' {
			_, closeEnd := findCloseTag(input, tagEnd+1, name)
			if closeEnd < 0 {
				// See the unclosed style case above.
				break
			}
			i = closeEnd
			continue
		}
		i = tagEnd + 1
	}
	return ranges
}

type inertReader struct {
	data   []byte
	ranges []inertSpan
	index  int
	pos    int
}

func (r *inertReader) Read(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	for {
		if r.index < len(r.ranges) && r.pos >= r.ranges[r.index].start {
			if r.pos < r.ranges[r.index].end {
				r.pos = r.ranges[r.index].end
			}
			r.index++
			continue
		}
		end := len(r.data)
		if r.index < len(r.ranges) && r.ranges[r.index].start < end {
			end = r.ranges[r.index].start
		}
		if r.pos < end {
			n := copy(p, r.data[r.pos:end])
			r.pos += n
			return n, nil
		}
		return 0, io.EOF
	}
}

// ParseFiltered parses HTML after omitting comments and style contents.
func ParseFiltered(html []byte) (*Document, error) {
	ranges := inertRanges(html)
	var reader io.Reader = bytes.NewReader(html)
	if len(ranges) > 0 {
		reader = &inertReader{data: html, ranges: ranges}
	}
	doc, err := newDocument(reader)
	if err != nil {
		return nil, err
	}
	doc.raw = html
	return doc, nil
}

func findTagEnd(input []byte, start int) int {
	var quote byte
	i := start
	for i < len(input) {
		next := bytes.IndexAny(input[i:], ">\"'")
		if next < 0 {
			return -1
		}
		i += next
		c := input[i]
		if c == '>' && quote == 0 {
			return i
		}
		switch quote {
		case 0:
			if c == '"' || c == '\'' {
				quote = c
			}
		case c:
			quote = 0
		}
		i++
	}
	return -1
}

func findCloseTag(input []byte, start int, name []byte) (int, int) {
	pos := start
	for {
		next := bytes.Index(input[pos:], []byte("</"))
		if next < 0 {
			return -1, -1
		}
		i := pos + next
		j := i + 2
		k := 0
		for j < len(input) && k < len(name) {
			if asciiLowerByte(input[j]) != asciiLowerByte(name[k]) {
				break
			}
			j++
			k++
		}
		if k != len(name) {
			pos = i + 2
			continue
		}
		if j < len(input) && input[j] != '>' && input[j] != ' ' && input[j] != '\t' && input[j] != '\n' && input[j] != '\r' {
			pos = i + 2
			continue
		}
		end := findTagEnd(input, j)
		if end >= 0 {
			return i, end + 1
		}
		return -1, -1
	}
}

func isRawTextTag(name []byte) bool {
	for _, candidate := range []string{"script", "textarea", "title", "xmp", "iframe", "noembed", "noframes", "noscript", "plaintext"} {
		if tagNameEquals(name, candidate) {
			return true
		}
	}
	return false
}

func tagNameEquals(name []byte, target string) bool {
	if len(name) != len(target) {
		return false
	}
	for i, c := range name {
		if asciiLowerByte(c) != target[i] {
			return false
		}
	}
	return true
}

func isTagNameByte(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '-' || c == ':'
}

func asciiLowerByte(c byte) byte {
	if c >= 'A' && c <= 'Z' {
		return c + ('a' - 'A')
	}
	return c
}
