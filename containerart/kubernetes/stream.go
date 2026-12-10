package kubernetes

import (
	"bytes"
	"strings"
)

// StreamObjects scans a multi-document manifest stream, as `kubectl apply -f -` would
// be given, written by anyone, and lists its documents in stream order. It is a scan and
// not a YAML parser, and it never returns an error.
//
// A document ends at a line that starts at column 0 with "---" and then ends or
// continues with a space or a tab; a CRLF line end is read as LF. A document of blank
// and comment lines only is not an object. For each document the scan reads, as text
// after the first colon with a trailing " #" comment and one pair of matching quotes
// removed: Kind from a "kind:" line at column 0, and Name and Namespace from the
// "name:" and "namespace:" lines at the indentation of the first indented line under a
// "metadata:" line at column 0 (a deeper line, under labels or ownerReferences, is not
// read). The first name and the first namespace win. A document with two "kind:" lines
// at column 0 has no Kind: readers differ on which of the two counts, and a caller that
// refuses by kind must not be told the harmless one. Size is the number of bytes of the
// document as it stands in the stream, counting its final newline when it has one and
// not the separator line, so for a stream that Manifest.Render wrote it is the Size
// that Manifest.Objects gives. ClusterWide is never set.
//
// A field the scan cannot read this way is empty: a flow mapping such as
// "metadata: {name: x}", a block scalar, a missing field, an empty value or a repeated
// kind. A caller names such an object by its position in the stream, since the list
// holds one entry per document.
func StreamObjects(stream []byte) []Object {
	var out []Object
	start := 0
	flush := func(end int) {
		if o, ok := scanDocument(stream[start:end]); ok {
			out = append(out, o)
		}
	}
	for pos := 0; pos < len(stream); {
		text, next := nextLine(stream, pos)
		if isSeparator(text) {
			flush(pos)
			start = next
		}
		pos = next
	}
	flush(len(stream))
	return out
}

// nextLine returns the line of b that starts at pos, without its LF and one CR before
// it, and the offset of the line after it.
func nextLine(b []byte, pos int) (text string, next int) {
	end, next := len(b), len(b)
	if i := bytes.IndexByte(b[pos:], '\n'); i >= 0 {
		end, next = pos+i, pos+i+1
	}
	return strings.TrimSuffix(string(b[pos:end]), "\r"), next
}

// isSeparator reports whether line is a "---" document separator.
func isSeparator(line string) bool {
	return strings.HasPrefix(line, "---") && (len(line) == 3 || line[3] == ' ' || line[3] == '\t')
}

// scanDocument reads one document. It reports false for one with no line other than
// blank and comment lines.
func scanDocument(doc []byte) (Object, bool) {
	o := Object{Size: len(doc)}
	var content, inMeta, seenKind, seenName, seenNS bool
	indent := -1
	for pos := 0; pos < len(doc); {
		var text string
		text, pos = nextLine(doc, pos)
		line := strings.TrimLeft(text, " \t")
		if line == "" || line[0] == '#' {
			continue
		}
		content = true
		if lead := len(text) - len(line); lead > 0 {
			if !inMeta {
				continue
			}
			if indent < 0 {
				indent = lead
			}
			switch {
			case lead != indent:
			case strings.HasPrefix(line, "name:") && !seenName:
				o.Name, seenName = scalar(line[len("name:"):]), true
			case strings.HasPrefix(line, "namespace:") && !seenNS:
				o.Namespace, seenNS = scalar(line[len("namespace:"):]), true
			}
			continue
		}
		inMeta = false
		switch {
		case strings.HasPrefix(text, "kind:") && seenKind:
			o.Kind = ""
		case strings.HasPrefix(text, "kind:"):
			o.Kind, seenKind = scalar(text[len("kind:"):]), true
		case strings.HasPrefix(text, "metadata:"):
			rest := strings.TrimLeft(text[len("metadata:"):], " \t")
			inMeta, indent = rest == "" || rest[0] == '#', -1
		}
	}
	return o, content
}

// scalar reads the value after a colon: trimmed, a trailing " #" comment removed and
// one pair of matching quotes removed. It returns "" for what it cannot read this way,
// which is an empty value, a quote that is not closed or is followed by more than a
// comment, and a flow or block value.
func scalar(s string) string {
	s = strings.Trim(s, " \t")
	if s == "" || strings.ContainsRune("#{[|>", rune(s[0])) {
		return ""
	}
	if q := s[0]; q == '"' || q == '\'' {
		end := strings.IndexByte(s[1:], q)
		if end < 0 {
			return ""
		}
		if rest := strings.TrimLeft(s[end+2:], " \t"); rest != "" && rest[0] != '#' {
			return ""
		}
		return s[1 : end+1]
	}
	for i := 1; i < len(s); i++ {
		if s[i] == '#' && (s[i-1] == ' ' || s[i-1] == '\t') {
			s = s[:i]
			break
		}
	}
	return strings.TrimRight(s, " \t")
}
