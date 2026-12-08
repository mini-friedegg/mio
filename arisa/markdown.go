package arisa

import (
	"bytes"
	"strings"
	"unicode"
	"unicode/utf16"
	"unicode/utf8"
)

type MarkdownText struct {
	Text       string
	Attachment Attachment
}

func ParseMarkdown(markdown string) MarkdownText {
	text, attachment := FormatMarkdown(markdown)
	return MarkdownText{Text: text, Attachment: attachment}
}

func FormatMarkdown(markdown string) (string, Attachment) {
	normalized := strings.ReplaceAll(markdown, "\r\n", "\n")
	lines := strings.Split(normalized, "\n")
	writer := &markdownWriter{}
	bold := rangeSet{}
	italic := rangeSet{}
	strike := rangeSet{}
	for index, line := range lines {
		if index > 0 {
			writer.writeRune('\n')
		}
		heading := false
		trimmed := strings.TrimLeft(line, " ")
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
	text := writer.String()
	if len(bold) == 0 && len(italic) == 0 && len(strike) == 0 {
		return text, Attachment{}
	}
	rich := map[string]any{}
	if len(bold) > 0 {
		rich["bold"] = bold.value()
	}
	if len(italic) > 0 {
		rich["italic"] = italic.value()
	}
	if len(strike) > 0 {
		rich["strike"] = strike.value()
	}
	return text, Attachment{"richText": rich}
}

type rangeSet [][2]int

func (r *rangeSet) add(start, length int) {
	if length <= 0 {
		return
	}
	for _, item := range *r {
		if item[0] <= start+length && start <= item[0]+item[1] {
			return
		}
	}
	*r = append(*r, [2]int{start, length})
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
		if strings.HasPrefix(rest, "**") || strings.HasPrefix(rest, "__") {
			marker := rest[:2]
			if end := strings.Index(rest[2:], marker); end > 0 {
				start := w.pos
				parseInline(w, rest[2:2+end], bold, italic, strike)
				bold.add(start, w.pos-start)
				i += 2 + end + 2
				continue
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
		if strings.HasPrefix(rest, "`") {
			if end := strings.Index(rest[1:], "`"); end > 0 {
				parseInline(w, rest[1:1+end], bold, italic, strike)
				i += 1 + end + 1
				continue
			}
		}
		r, size := utf8.DecodeRuneInString(rest)
		if r == '*' || r == '_' {
			if r == '_' {
				previous := byte(0)
				if i > 0 {
					previous = line[i-1]
				}
				next := byte(0)
				if i+1 < len(line) {
					next = line[i+1]
				}
				if isWordByte(previous) || isWordByte(next) {
					w.writeRune(r)
					i += size
					continue
				}
			}
			if end := strings.Index(rest[1:], string(r)); end > 0 {
				inner := rest[1 : 1+end]
				if strings.TrimSpace(inner) != "" {
					start := w.pos
					parseInline(w, inner, bold, italic, strike)
					italic.add(start, w.pos-start)
					i += 1 + end + 1
					continue
				}
			}
		}
		w.writeRune(r)
		i += size
	}
}

func isWordByte(value byte) bool {
	if value == 0 {
		return false
	}
	r := rune(value)
	return unicode.IsLetter(r) || unicode.IsDigit(r)
}
