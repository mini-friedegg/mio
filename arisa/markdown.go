package arisa

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"sort"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf16"
	"unicode/utf8"
)

type markdownText struct {
	text       string
	attachment Attachment
}

func parseMarkdown(markdown string) markdownText {
	text, attachment := formatMarkdown(markdown)
	return markdownText{text: text, attachment: attachment}
}

func formatMarkdown(markdown string) (string, Attachment) {
	normalized := strings.ReplaceAll(markdown, "\r\n", "\n")
	lines := strings.Split(normalized, "\n")
	writer := &markdownWriter{}
	bold := rangeSet{}
	italic := rangeSet{}
	strike := rangeSet{}
	started := false
	fence := false
	emit := func() {
		if started {
			writer.writeRune('\n')
		}
		started = true
	}
	for _, line := range lines {
		trimmed := strings.TrimLeft(line, " ")
		if strings.HasPrefix(trimmed, "```") {
			if fence {
				fence = false
				continue
			}
			if !strings.Contains(trimmed[3:], "```") {
				fence = true
				continue
			}
		}
		emit()
		if fence {
			writeLiteral(writer, line)
			continue
		}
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
	end := start + length
	merged := make([][2]int, 0, len(*r)+1)
	for _, item := range *r {
		itemEnd := item[0] + item[1]
		if itemEnd < start || end < item[0] {
			merged = append(merged, item)
			continue
		}
		if item[0] < start {
			start = item[0]
		}
		if itemEnd > end {
			end = itemEnd
		}
	}
	merged = append(merged, [2]int{start, end - start})
	sort.Slice(merged, func(i, j int) bool { return merged[i][0] < merged[j][0] })
	*r = merged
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
	for _, r := range text {
		w.writeRune(r)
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
		if (r == '*' || r == '_') && !strings.HasPrefix(rest[size:], string(r)) {
			if emphasisOpens(line, i) {
				if body, width, ok := emphasisBody(rest[size:], string(r)); ok {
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
	if line[index] != '_' {
		return true
	}
	return !wordRuneBefore(line, index)
}

func wordRuneBefore(text string, index int) bool {
	if index <= 0 || index > len(text) {
		return false
	}
	previous, _ := utf8.DecodeLastRuneInString(text[:index])
	return isWordRune(previous)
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

const defaultAdbPath = "adb"

func (b *Bot) ReplyMarkdown(target any, message any) error {
	if b == nil {
		return errNoClient
	}
	return markdownToTarget(b.client, b, target, message)
}

func (c *ChatContext) ReplyMarkdown(first any, rest ...any) error {
	if c == nil {
		return errNilChannel
	}
	var channelID int64
	if c.Channel != nil {
		channelID = c.Channel.ID
	}
	return replyMarkdown(c.client, c.bot, channelID, first, rest...)
}

func (b *Bot) ReplyRawMarkdown(target any, message any) error {
	if b == nil {
		return errNoClient
	}
	text, err := rawMarkdownText(message)
	if err != nil {
		return err
	}
	return b.Reply(target, text)
}

func (c *ChatContext) ReplyRawMarkdown(first any, rest ...any) error {
	if c == nil {
		return errNilChannel
	}
	message, args, err := rawMarkdownArgs(first, rest)
	if err != nil {
		return err
	}
	return c.Reply(message, args...)
}

func rawMarkdownText(message any) (string, error) {
	text, err := replyMessageText(message)
	if err != nil {
		return "", err
	}
	return parseMarkdown(text).text, nil
}

func rawMarkdownArgs(first any, rest []any) (any, []any, error) {
	switch len(rest) {
	case 0:
		text, err := rawMarkdownText(first)
		return text, nil, err
	case 1:
		if _, ok := first.(string); ok {
			if _, ok := replyInt64(rest[0]); ok {
				text, err := rawMarkdownText(first)
				return text, rest, err
			}
		}
		text, err := rawMarkdownText(rest[0])
		return first, []any{text}, err
	case 2:
		text, err := rawMarkdownText(rest[0])
		return first, []any{text, rest[1]}, err
	default:
		return first, rest, nil
	}
}

func replyMarkdown(c *Client, b *Bot, channelID int64, first any, rest ...any) error {
	if c == nil {
		return errNoClient
	}
	switch len(rest) {
	case 0:
		return markdownToChannel(channelID, first)
	case 1:
		if _, ok := first.(string); ok {
			if _, ok := replyInt64(rest[0]); ok {
				return markdownToChannel(channelID, first)
			}
		}
		if !isReplyTarget(first) {
			return fmt.Errorf("arisa: unsupported reply target type %T", first)
		}
		return markdownToTarget(c, b, first, rest[0])
	case 2:
		if _, ok := replyInt64(rest[1]); !ok {
			return fmt.Errorf("arisa: reply thread id must be an integer, got %T", rest[1])
		}
		if !isReplyTarget(first) {
			return fmt.Errorf("arisa: unsupported reply target type %T", first)
		}
		return markdownToTarget(c, b, first, rest[0])
	default:
		return fmt.Errorf("arisa: reply accepts at most 3 arguments, got %d", len(rest)+1)
	}
}

func markdownToChannel(channelID int64, message any) error {
	if channelID == 0 {
		return fmt.Errorf("arisa: reply channel id is 0")
	}
	text, err := replyMessageText(message)
	if err != nil {
		return err
	}
	return sendMarkdown(channelID, text)
}

func markdownToTarget(c *Client, b *Bot, target any, message any) error {
	if c == nil {
		return errNoClient
	}
	text, err := replyMessageText(message)
	if err != nil {
		return err
	}
	ch := resolveChannel(c, b, target)
	if err := ch.Err(); err != nil {
		return err
	}
	return sendMarkdown(ch.ID, text)
}

func sendMarkdown(channelID int64, markdown string) error {
	if channelID <= 0 {
		return errInvalidChannelID
	}
	parsed := parseMarkdown(markdown)
	if strings.TrimSpace(parsed.text) == "" {
		return errors.New("arisa: markdown message is empty")
	}
	attachment := ""
	if len(parsed.attachment) > 0 {
		raw, err := json.Marshal(parsed.attachment)
		if err != nil {
			return fmt.Errorf("arisa: encode attachment: %w", err)
		}
		attachment = string(raw)
	}
	path, serial, err := adbTarget()
	if err != nil {
		return err
	}
	return runAdbIntent(path, serial, channelID, parsed.text, attachment)
}

func adbTarget() (string, string, error) {
	path := defaultAdbPath
	if value := strings.TrimSpace(os.Getenv("ADB_PATH")); value != "" {
		path = value
	}
	if _, err := exec.LookPath(path); err != nil {
		return "", "", fmt.Errorf("arisa: ReplyMarkdown requires adb, but the %q executable was not found in PATH: %w", path, err)
	}
	for _, name := range []string{"ADB_SERIAL", "ANDROID_SERIAL"} {
		if value := strings.TrimSpace(os.Getenv(name)); value != "" {
			return path, value, nil
		}
	}
	serials, err := adbSerials(path)
	if err != nil {
		return "", "", err
	}
	if len(serials) == 0 {
		return "", "", errors.New("arisa: ReplyMarkdown cannot send message: no online adb device connected (ensure an Android device or emulator is connected and authorized)")
	}
	return path, serials[0], nil
}

func adbSerials(path string) ([]string, error) {
	output, err := exec.Command(path, "devices").Output()
	if err != nil {
		return nil, fmt.Errorf("arisa: ReplyMarkdown failed to query adb devices: %w", err)
	}
	var serials []string
	for _, line := range strings.Split(string(output), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 || fields[1] != "device" {
			continue
		}
		serials = append(serials, fields[0])
	}
	return serials, nil
}

func runAdbIntent(path, serial string, channelID int64, text, attachment string) error {
	cmd := exec.Command(path, "-s", serial, "shell", "sh", "-s")
	cmd.Stdin = strings.NewReader(adbIntentScript(channelID, text, attachment))
	var output bytes.Buffer
	cmd.Stdout = &output
	cmd.Stderr = &output
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("arisa: adb send: %w: %s", err, strings.TrimSpace(output.String()))
	}
	result := output.String()
	for _, failure := range []string{"Error:", "Exception", "Failure"} {
		if strings.Contains(result, failure) {
			return fmt.Errorf("arisa: adb send: %s", strings.TrimSpace(result))
		}
	}
	return nil
}

func adbIntentScript(channelID int64, text, attachment string) string {
	body := []string{
		"am start -n com.kakao.talk/.activity.RecentExcludeIntentFilterActivity",
		"-a android.intent.action.SEND -t text/plain",
		"--es android.intent.extra.TEXT " + shellQuote(text),
		"--es EXTRA_CHAT_MESSAGE " + shellQuote(text),
	}
	if attachment != "" {
		body = append(body, "--es EXTRA_CHAT_ATTACHMENT "+shellQuote(attachment))
	}
	body = append(body,
		"--ei EXTRA_CHAT_MESSAGE_TYPE_VALUE 1",
		"--el key_id "+strconv.FormatInt(channelID, 10)+" --ei key_type 1 --ez key_from_direct_share true",
	)
	return strings.Join(body, " ") + "\n"
}

func shellQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", `'\''`) + "'"
}
