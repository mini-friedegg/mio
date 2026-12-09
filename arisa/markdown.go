package arisa

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf16"
	"unicode/utf8"

	jsonv2 "encoding/json/v2"
)

type RichText struct {
	Bold   [][2]int `json:"bold,omitempty"`
	Italic [][2]int `json:"italic,omitempty"`
	Strike [][2]int `json:"strike,omitempty"`
}

func (rt RichText) Empty() bool {
	return len(rt.Bold) == 0 && len(rt.Italic) == 0 && len(rt.Strike) == 0
}

func (rt RichText) attachment() Attachment {
	if rt.Empty() {
		return nil
	}
	return Attachment{"richText": rt}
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
	normalized := strings.ReplaceAll(markdown, "\r\n", "\n")
	lines := strings.Split(normalized, "\n")
	writer := &markdownWriter{}
	writer.buf.Grow(len(normalized))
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
	*r = slices.Replace(set, first, last, [2]int{start, end - start})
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
	for _, r := range text {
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

const defaultAdbPath = "adb"

const adbTimeout = 20 * time.Second

func (c *ChatContext) ReplyMarkdown(text string) error {
	return c.ReplyMarkdownContext(nil, text)
}

func (c *ChatContext) ReplyMarkdownContext(ctx context.Context, text string) error {
	if c == nil {
		return ErrNilChat
	}
	if ctx == nil {
		ctx = c.Context()
	}
	return sendMarkdown(ctx, c.ChannelID(), text)
}

func (c *ChatContext) ReplyMarkdownTo[T Target](target T, text string) error {
	return c.ReplyMarkdownToContext(nil, target, text)
}

func (c *ChatContext) ReplyMarkdownToContext[T Target](ctx context.Context, target T, text string) error {
	if c == nil {
		return ErrNilChat
	}
	if ctx == nil {
		ctx = c.Context()
	}
	return markdownToTarget(ctx, c.client, c.bot, target, text)
}

func (c *ChatContext) ReplyRawMarkdown(text string, rich RichText) error {
	return c.ReplyRawMarkdownContext(nil, text, rich)
}

func (c *ChatContext) ReplyRawMarkdownContext(ctx context.Context, text string, rich RichText) error {
	if c == nil {
		return ErrNilChat
	}
	if ctx == nil {
		ctx = c.Context()
	}
	return sendRawMarkdown(ctx, c.ChannelID(), text, rich)
}

func (c *ChatContext) ReplyRawMarkdownTo[T Target](target T, text string, rich RichText) error {
	return c.ReplyRawMarkdownToContext(nil, target, text, rich)
}

func (c *ChatContext) ReplyRawMarkdownToContext[T Target](ctx context.Context, target T, text string, rich RichText) error {
	if c == nil {
		return ErrNilChat
	}
	if ctx == nil {
		ctx = c.Context()
	}
	return rawMarkdownToTarget(ctx, c.client, c.bot, target, text, rich)
}

func markdownToTarget[T Target](ctx context.Context, c *Client, b *Bot, target T, text string) error {
	if c == nil {
		return ErrNoClient
	}
	ch, err := resolveChannel(ctx, c, b, target)
	if err != nil {
		return err
	}
	return sendMarkdown(ctx, ch.ID, text)
}

func rawMarkdownToTarget[T Target](ctx context.Context, c *Client, b *Bot, target T, text string, rich RichText) error {
	if c == nil {
		return ErrNoClient
	}
	ch, err := resolveChannel(ctx, c, b, target)
	if err != nil {
		return err
	}
	return sendRawMarkdown(ctx, ch.ID, text, rich)
}

func sendMarkdown(ctx context.Context, channelID int64, markdown string) error {
	parsed := parseMarkdown(markdown)
	return sendRawMarkdown(ctx, channelID, parsed.text, parsed.richText)
}

func sendRawMarkdown(ctx context.Context, channelID int64, text string, rich RichText) error {
	if channelID <= 0 {
		return ErrInvalidChannelID
	}
	if strings.TrimSpace(text) == "" {
		return errors.New("arisa: markdown message is empty")
	}
	attachment, err := richTextJSON(rich)
	if err != nil {
		return err
	}
	path, serial, err := adbTarget(ctx)
	if err != nil {
		return err
	}
	return runAdbIntent(ctx, path, serial, channelID, text, attachment)
}

func richTextJSON(rich RichText) (string, error) {
	attachment := rich.attachment()
	if len(attachment) == 0 {
		return "", nil
	}
	var buf bytes.Buffer
	enc := newJSONEncoder(&buf, "")
	if err := jsonv2.MarshalEncode(enc, map[string]any(attachment), jsonMarshalOptions); err != nil {
		return "", fmt.Errorf("arisa: encode attachment: %w", err)
	}
	return strings.TrimRight(buf.String(), "\n"), nil
}

func adbTarget(ctx context.Context) (string, string, error) {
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
	serials, err := adbSerials(ctx, path)
	if err != nil {
		return "", "", err
	}
	if len(serials) == 0 {
		return "", "", errors.New("arisa: ReplyMarkdown cannot send message: no online adb device connected (ensure an Android device or emulator is connected and authorized)")
	}
	return path, serials[0], nil
}

func adbSerials(ctx context.Context, path string) ([]string, error) {
	ctx, cancel := withTimeout(ctx, adbTimeout)
	defer cancel()
	output, err := exec.CommandContext(ctx, path, "devices").Output()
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

func runAdbIntent(ctx context.Context, path, serial string, channelID int64, text, attachment string) error {
	ctx, cancel := withTimeout(ctx, adbTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, path, "-s", serial, "shell", "sh", "-s")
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
