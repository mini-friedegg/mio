package arisa

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
	"unicode"
	"unicode/utf16"
	"unicode/utf8"
)

type MarkdownSender struct {
	bot    *Bot
	serial string
	adb    string
}

type MarkdownOption func(*MarkdownSender)

func WithAdbPath(path string) MarkdownOption {
	return func(m *MarkdownSender) {
		if strings.TrimSpace(path) != "" {
			m.adb = strings.TrimSpace(path)
		}
	}
}

func (b *Bot) Markdown(serial string, opts ...MarkdownOption) *MarkdownSender {
	m := &MarkdownSender{bot: b, serial: strings.TrimSpace(serial), adb: "adb"}
	for _, opt := range opts {
		if opt != nil {
			opt(m)
		}
	}
	return m
}

func (m *MarkdownSender) Send(target any, markdown string) error {
	text, attachment := FormatMarkdown(markdown)
	return m.SendRich(target, text, attachment)
}

func (m *MarkdownSender) SendID(chatID int64, markdown string) error {
	text, attachment := FormatMarkdown(markdown)
	return m.SendRichID(chatID, text, attachment)
}

func (m *MarkdownSender) SendRich(target any, text string, attachment any) error {
	if m == nil || m.bot == nil {
		return fmt.Errorf("arisa: markdown sender is nil")
	}
	ch := m.bot.GetChannel(target)
	if err := ch.Err(); err != nil {
		return err
	}
	return m.SendRichID(ch.ID, text, attachment)
}

func (m *MarkdownSender) SendRichID(chatID int64, text string, attachment any) error {
	if m == nil || m.bot == nil {
		return fmt.Errorf("arisa: markdown sender is nil")
	}
	if chatID <= 0 {
		return errInvalidChannelID
	}
	if strings.TrimSpace(text) == "" {
		return fmt.Errorf("arisa: markdown message is empty")
	}
	raw, err := json.Marshal(normalizeAttachment(attachment))
	if err != nil {
		return fmt.Errorf("arisa: encode attachment: %w", err)
	}
	cmd := exec.Command(m.adbPath(), "-s", strings.TrimSpace(m.serial), "shell", "sh", "-s")
	cmd.Stdin = strings.NewReader(m.script(chatID, text, string(raw)))
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("arisa: adb send: %w: %s", err, strings.TrimSpace(out.String()))
	}
	output := out.String()
	for _, failure := range []string{"Error", "Exception", "does not exist", "Failure", "not found"} {
		if strings.Contains(output, failure) {
			return fmt.Errorf("arisa: adb send: %s", strings.TrimSpace(output))
		}
	}
	return nil
}

func (m *MarkdownSender) script(chatID int64, text string, attachment string) string {
	quoted := shellQuote(text)
	return "#!/system/bin/sh\n" +
		"am start -n com.kakao.talk/.activity.RecentExcludeIntentFilterActivity" +
		" -a android.intent.action.SEND -t text/plain" +
		" --es android.intent.extra.TEXT " + quoted +
		" --es EXTRA_CHAT_MESSAGE " + quoted +
		" --es EXTRA_CHAT_ATTACHMENT " + shellQuote(attachment) +
		" --ei EXTRA_CHAT_MESSAGE_TYPE_VALUE 1" +
		fmt.Sprintf(" --el key_id %d --ei key_type 1 --ez key_from_direct_share true\n", chatID)
}

func (m *MarkdownSender) adbPath() string {
	if m == nil || strings.TrimSpace(m.adb) == "" {
		return "adb"
	}
	return m.adb
}

func normalizeAttachment(attachment any) Attachment {
	out := Attachment{}
	switch v := attachment.(type) {
	case Attachment:
		for key, value := range v {
			out[key] = value
		}
	case map[string]any:
		for key, value := range v {
			out[key] = value
		}
	}
	return out
}

func shellQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", `'\''`) + "'"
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
		if level := headingLevel(trimmed); level > 0 {
			line = trimmed[level:]
			line = strings.TrimLeft(line, " ")
			heading = true
		} else if strings.HasPrefix(trimmed, "- ") || strings.HasPrefix(trimmed, "* ") {
			line = strings.Repeat(" ", len(line)-len(trimmed)) + "• " + trimmed[2:]
		} else if strings.HasPrefix(trimmed, "> ") {
			line = strings.Repeat(" ", len(line)-len(trimmed)) + trimmed[2:]
		} else if strings.TrimSpace(line) == "---" || strings.TrimSpace(line) == "***" {
			line = strings.Repeat(" ", len(line)-len(trimmed)) + "─────────"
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
			if end := strings.Index(rest[2:], marker); end >= 0 && end > 0 {
				start := w.pos
				parseInline(w, rest[2:2+end], bold, italic, strike)
				bold.add(start, w.pos-start)
				i += 2 + end + 2
				continue
			}
		}
		if strings.HasPrefix(rest, "~~") {
			if end := strings.Index(rest[2:], "~~"); end >= 0 && end > 0 {
				start := w.pos
				parseInline(w, rest[2:2+end], bold, italic, strike)
				strike.add(start, w.pos-start)
				i += 2 + end + 2
				continue
			}
		}
		if strings.HasPrefix(rest, "`") {
			if end := strings.Index(rest[1:], "`"); end >= 0 && end > 0 {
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
			if end := strings.Index(rest[1:], string(r)); end >= 0 && end > 0 {
				inner := rest[1 : 1+end]
				if !strings.Contains(inner, "\n") && strings.TrimSpace(inner) != "" {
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
