package arisa

import (
	"bytes"
	"slices"
	"sort"
	"strings"
	"unicode"
	"unicode/utf16"
	"unicode/utf8"
)

type RichText struct {
	Bold   [][2]int `json:"bold,omitempty"`
	Italic [][2]int `json:"italic,omitempty"`
	Strike [][2]int `json:"strike,omitempty"`
}

func (rt RichText) Empty() bool {
	return len(rt.Bold) == 0 && len(rt.Italic) == 0 && len(rt.Strike) == 0
}

type markdownText struct {
	text     string
	richText RichText
}

func parseMarkdown(markdown string) markdownText {
	text, richText := formatMarkdown(markdown)
	return markdownText{text: text, richText: richText}
}

func formatMarkdown(markdown string) (string, RichText) {
	normalized := markdown
	if strings.Contains(normalized, "\r\n") {
		normalized = strings.ReplaceAll(normalized, "\r\n", "\n")
	}
	writer := &markdownWriter{}
	writer.buf.Grow(len(normalized))
	bold := rangeSet{}
	italic := rangeSet{}
	strike := rangeSet{}
	if strings.ContainsAny(normalized, "*_~") {
		capacity := min(max(len(normalized)/48, 4), 16)
		bold = make(rangeSet, 0, capacity)
		italic = make(rangeSet, 0, capacity)
		strike = make(rangeSet, 0, capacity)
	}
	started := false
	fence := false
	emit := func() {
		if started {
			writer.writeRune('\n')
		}
		started = true
	}
	remaining := normalized
	for {
		line := remaining
		last := true
		if i := strings.IndexByte(remaining, '\n'); i >= 0 {
			line = remaining[:i]
			remaining = remaining[i+1:]
			last = false
		}
		trimmed := strings.TrimLeft(line, " ")
		if strings.HasPrefix(trimmed, "```") {
			if fence {
				fence = false
				if last {
					break
				}
				continue
			}
			if !strings.Contains(trimmed[3:], "```") {
				fence = true
				if last {
					break
				}
				continue
			}
		}
		emit()
		if fence {
			writeLiteral(writer, line)
		} else {
			heading := false
			indent := line[:len(line)-len(trimmed)]
			if level := headingLevel(trimmed); level > 0 {
				line = strings.TrimLeft(trimmed[level:], " ")
				heading = true
			} else if strings.HasPrefix(trimmed, "- ") || strings.HasPrefix(trimmed, "* ") {
				line = indent + "• " + trimmed[2:]
			} else if strings.HasPrefix(trimmed, "> ") {
				line = indent + trimmed[2:]
			} else if trimmed == "---" || trimmed == "***" {
				line = indent + "─────────"
			}
			start := writer.pos
			parseInline(writer, line, &bold, &italic, &strike)
			if heading && writer.pos > start {
				bold.add(start, writer.pos-start)
			}
		}
		if last {
			break
		}
	}
	text := writer.String()
	return text, RichText{Bold: bold.value(), Italic: italic.value(), Strike: strike.value()}
}

type rangeSet [][2]int

func (r *rangeSet) add(start, length int) {
	if length <= 0 {
		return
	}
	set := *r
	end := start + length
	first := sort.Search(len(set), func(i int) bool { return set[i][0]+set[i][1] >= start })
	last := first
	for last < len(set) && set[last][0] <= end {
		start = min(start, set[last][0])
		end = max(end, set[last][0]+set[last][1])
		last++
	}
	merged := [2]int{start, end - start}
	if first == last {
		if len(set) == cap(set) {
			set = slices.Grow(set, 1)
		}
		set = set[:len(set)+1]
		copy(set[first+1:], set[first:])
		set[first] = merged
		*r = set
		return
	}
	set[first] = merged
	if drop := last - first - 1; drop > 0 {
		set = slices.Delete(set, first+1, last)
	}
	*r = set
}

func (r rangeSet) value() [][2]int {
	if len(r) == 0 {
		return nil
	}
	return r
}

type markdownWriter struct {
	buf bytes.Buffer
	pos int
}

func (w *markdownWriter) String() string {
	return w.buf.String()
}

func (w *markdownWriter) writeRune(r rune) {
	w.buf.WriteRune(r)
	w.pos += utf16.RuneLen(r)
}

func writeLiteral(w *markdownWriter, text string) {
	w.buf.WriteString(text)
	ascii := 0
	for ascii < len(text) && text[ascii] < utf8.RuneSelf {
		ascii++
	}
	w.pos += ascii
	for _, r := range text[ascii:] {
		w.pos += utf16.RuneLen(r)
	}
}

func headingLevel(line string) int {
	level := 0
	for level < len(line) && line[level] == '#' {
		level++
	}
	if level == 0 || level > 6 {
		return 0
	}
	if level >= len(line) || line[level] != ' ' {
		return 0
	}
	return level
}

func parseInline(w *markdownWriter, line string, bold, italic, strike *rangeSet) {
	for i := 0; i < len(line); {
		rest := line[i:]
		next := strings.IndexAny(rest, "*_~")
		if next < 0 {
			writeLiteral(w, rest)
			return
		}
		if next > 0 {
			writeLiteral(w, rest[:next])
			i += next
			continue
		}
		if strings.HasPrefix(rest, "***") || strings.HasPrefix(rest, "___") {
			if emphasisOpens(line, i) {
				if body, width, ok := emphasisBody(rest[3:], rest[:3]); ok {
					start := w.pos
					parseInline(w, body, bold, italic, strike)
					bold.add(start, w.pos-start)
					italic.add(start, w.pos-start)
					i += 3 + width
					continue
				}
			}
		}
		if strings.HasPrefix(rest, "**") || strings.HasPrefix(rest, "__") {
			if emphasisOpens(line, i) {
				if body, width, ok := emphasisBody(rest[2:], rest[:2]); ok {
					start := w.pos
					parseInline(w, body, bold, italic, strike)
					bold.add(start, w.pos-start)
					i += 2 + width
					continue
				}
			}
		}
		if strings.HasPrefix(rest, "~~") {
			if end := strings.Index(rest[2:], "~~"); end > 0 {
				start := w.pos
				parseInline(w, rest[2:2+end], bold, italic, strike)
				strike.add(start, w.pos-start)
				i += 2 + end + 2
				continue
			}
		}
		r, size := utf8.DecodeRuneInString(rest)
		if (r == '*' || r == '_') && (len(rest) == size || rest[size] != rest[0]) {
			if emphasisOpens(line, i) {
				if body, width, ok := emphasisBody(rest[size:], rest[:size]); ok {
					start := w.pos
					parseInline(w, body, bold, italic, strike)
					italic.add(start, w.pos-start)
					i += size + width
					continue
				}
			}
		}
		w.writeRune(r)
		i += size
	}
}

func emphasisBody(rest, marker string) (string, int, bool) {
	if rest == "" || isMarkdownSpace(rest[0]) {
		return "", 0, false
	}
	end := findCloser(rest, marker)
	if end <= 0 {
		return "", 0, false
	}
	return rest[:end], end + len(marker), true
}

func findCloser(text, marker string) int {
	for offset := 0; offset < len(text); {
		index := strings.Index(text[offset:], marker)
		if index < 0 {
			return -1
		}
		pos := offset + index
		if marker[0] == '_' && wordRuneAfter(text, pos+len(marker)) {
			offset = pos + len(marker)
			continue
		}
		if len(marker) == 1 && strings.HasPrefix(text[pos:], marker+marker) {
			offset = pos + 2
			continue
		}
		if pos > 0 && !isMarkdownSpace(text[pos-1]) && text[pos-1] != marker[0] {
			return pos
		}
		offset = pos + len(marker)
	}
	return -1
}

func isMarkdownSpace(value byte) bool {
	return value == ' ' || value == '\t'
}

func emphasisOpens(line string, index int) bool {
	if line[index] != '_' || index == 0 {
		return true
	}
	previous, _ := utf8.DecodeLastRuneInString(line[:index])
	return !isWordRune(previous)
}

func wordRuneAfter(text string, index int) bool {
	if index <= 0 || index >= len(text) {
		return false
	}
	next, _ := utf8.DecodeRuneInString(text[index:])
	return isWordRune(next)
}

func isWordRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r)
}
