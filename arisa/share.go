package arisa

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"math"
	"os"
	"os/exec"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf16"

	jsonv2 "encoding/json/v2"
)

const (
	defaultADBPath   = "adb"
	locationMimeType = "text/location"
	contactMimeType  = "text/x-vcard"
	contactFileName  = "mio-contact.vcf"
	profileMessage   = "카카오톡 프로필"
	profileAction    = "com.kakao.talk.action.ACTION_SEND_CHAT_MESSAGE"
	fileProviderURL  = "content://io.zugu.fileprovider/sdcard/Download/"
)

const adbTimeout = 20 * time.Second

var adbSem = make(chan struct{}, 1)

type ADBError struct {
	Serial string
	Output string
	Err    error
}

func (e *ADBError) Error() string {
	if e == nil {
		return "arisa: adb send"
	}
	detail := strings.TrimSpace(e.Output)
	switch {
	case e.Err == nil && detail == "":
		return "arisa: adb send"
	case e.Err == nil:
		return "arisa: adb send: " + detail
	case detail == "":
		return "arisa: adb send: " + e.Err.Error()
	}
	return "arisa: adb send: " + e.Err.Error() + ": " + detail
}

func (e *ADBError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Err
}

func (rt RichText) attachment() Attachment {
	if rt.Empty() {
		return nil
	}
	return Attachment{"richText": rt}
}

func richTextJSON(rich RichText) string {
	if rich.Empty() {
		return ""
	}
	var b strings.Builder
	b.Grow(32 + len(rich.Bold)*8 + len(rich.Italic)*8 + len(rich.Strike)*8)
	b.WriteString(`{"richText":{`)
	first := true
	write := func(key string, set [][2]int) {
		if len(set) == 0 {
			return
		}
		if first {
			first = false
		} else {
			b.WriteByte(',')
		}
		b.WriteString(`"`)
		b.WriteString(key)
		b.WriteString(`":[`)
		for i, span := range set {
			if i > 0 {
				b.WriteByte(',')
			}
			b.WriteByte('[')
			b.WriteString(strconv.Itoa(span[0]))
			b.WriteByte(',')
			b.WriteString(strconv.Itoa(span[1]))
			b.WriteByte(']')
		}
		b.WriteByte(']')
	}
	write("bold", rich.Bold)
	write("italic", rich.Italic)
	write("strike", rich.Strike)
	b.WriteString("}}")
	return b.String()
}

func adbExecutable() (string, error) {
	path := defaultADBPath
	if value := strings.TrimSpace(os.Getenv("ADB_PATH")); value != "" {
		path = value
	}
	if _, err := exec.LookPath(path); err != nil {
		return "", fmt.Errorf("arisa: sending requires adb, but the %q executable was not found in PATH: %w", path, err)
	}
	return path, nil
}

func adbSerial(ctx context.Context, path, explicit string) (string, error) {
	if value := strings.TrimSpace(explicit); value != "" {
		return value, nil
	}
	for _, name := range []string{"ADB_SERIAL", "ANDROID_SERIAL"} {
		if value := strings.TrimSpace(os.Getenv(name)); value != "" {
			return value, nil
		}
	}
	serials, err := adbSerials(ctx, path)
	if err != nil {
		return "", err
	}
	if len(serials) == 0 {
		return "", errors.New("arisa: cannot send message: no online adb device connected (ensure an Android device or emulator is connected and authorized)")
	}
	if len(serials) > 1 {
		return "", fmt.Errorf("arisa: cannot send message: %d adb devices are connected (%s), so the target is ambiguous; set WithADBSerial or ADB_SERIAL", len(serials), strings.Join(serials, ", "))
	}
	return serials[0], nil
}

func adbSerials(ctx context.Context, path string) ([]string, error) {
	ctx, cancel := withTimeout(ctx, adbTimeout)
	defer cancel()
	output, err := exec.CommandContext(ctx, path, "devices").Output()
	if err != nil {
		return nil, fmt.Errorf("arisa: failed to query adb devices: %w", err)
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

func adbTarget(ctx context.Context, explicit string) (string, string, error) {
	path, err := adbExecutable()
	if err != nil {
		return "", "", err
	}
	serial, err := adbSerial(ctx, path, explicit)
	if err != nil {
		return "", "", err
	}
	return path, serial, nil
}

func runAdbIntent(ctx context.Context, path, serial, script string) error {
	ctx, cancel := withTimeout(ctx, adbTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, path, "-s", serial, "shell", "sh", "-s")
	cmd.Stdin = strings.NewReader(script)
	var output bytes.Buffer
	cmd.Stdout = &output
	cmd.Stderr = &output
	if err := cmd.Run(); err != nil {
		return &ADBError{Serial: serial, Output: output.String(), Err: err}
	}
	result := output.String()
	for _, failure := range []string{"Error:", "Exception", "Failure"} {
		if strings.Contains(result, failure) {
			return &ADBError{Serial: serial, Output: result}
		}
	}
	return nil
}

func adbCommand(ctx context.Context, path, serial string, args ...string) ([]byte, error) {
	ctx, cancel := withTimeout(ctx, adbTimeout)
	defer cancel()
	full := make([]string, 0, len(args)+2)
	full = append(full, "-s", serial)
	full = append(full, args...)
	cmd := exec.CommandContext(ctx, path, full...)
	var output, failure bytes.Buffer
	cmd.Stdout = &output
	cmd.Stderr = &failure
	if err := cmd.Run(); err != nil {
		return nil, &ADBError{Serial: serial, Output: failure.String() + output.String(), Err: err}
	}
	return output.Bytes(), nil
}

func lockAdb(ctx context.Context) (func(), error) {
	if ctx == nil {
		ctx = context.Background()
	}
	select {
	case adbSem <- struct{}{}:
		return func() { <-adbSem }, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func botADBSerial(b *Bot) string {
	if b == nil {
		return ""
	}
	return b.adbSerial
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
	return adbSendIntent(channelID, append(body, "--ei EXTRA_CHAT_MESSAGE_TYPE_VALUE 1"))
}

func locationIntentScript(channelID int64, attachment string) string {
	return adbSendIntent(channelID, []string{
		"am start -n com.kakao.talk/.activity.RecentExcludeIntentFilterActivity",
		"-a android.intent.action.SEND -t " + locationMimeType,
		"--es EXTRA_CHAT_ATTACHMENT " + shellQuote(attachment),
		"--ei EXTRA_CHAT_MESSAGE_TYPE_VALUE " + strconv.FormatInt(int64(MessageTypeLocation), 10),
	})
}

func adbSendIntent(channelID int64, body []string) string {
	size := 96
	for _, part := range body {
		size += len(part) + 1
	}
	var b strings.Builder
	b.Grow(size)
	for _, part := range body {
		b.WriteString(part)
		b.WriteByte(' ')
	}
	b.WriteString("--el key_id ")
	b.WriteString(strconv.FormatInt(channelID, 10))
	b.WriteString(" --ei key_type 1 --ez key_from_direct_share true\n")
	return b.String()
}

func shellQuote(value string) string {
	if !strings.Contains(value, "'") {
		return "'" + value + "'"
	}
	var b strings.Builder
	b.Grow(len(value) + 2)
	b.WriteByte('\'')
	for i := 0; i < len(value); i++ {
		if value[i] == '\'' {
			b.WriteString(`'\''`)
			continue
		}
		b.WriteByte(value[i])
	}
	b.WriteByte('\'')
	return b.String()
}

func sendShare(ctx context.Context, explicitSerial string, channelID int64, attachment func() (string, error), script func(int64, string) string) error {
	if channelID == 0 {
		return ErrInvalidChannelID
	}
	body, err := attachment()
	if err != nil {
		return err
	}
	release, err := lockAdb(ctx)
	if err != nil {
		return err
	}
	defer release()
	path, serial, err := adbTarget(ctx, explicitSerial)
	if err != nil {
		return err
	}
	return runAdbIntent(ctx, path, serial, script(channelID, body))
}

func textScript(text string) func(int64, string) string {
	return func(channelID int64, attachment string) string {
		return adbIntentScript(channelID, text, attachment)
	}
}

func sendMarkdown(ctx context.Context, serial string, channelID int64, markdown string) error {
	parsed := parseMarkdown(markdown)
	return sendRawMarkdown(ctx, serial, channelID, parsed.text, parsed.richText)
}

func sendRawMarkdown(ctx context.Context, serial string, channelID int64, text string, rich RichText) error {
	return sendShare(ctx, serial, channelID, func() (string, error) {
		if strings.TrimSpace(text) == "" {
			return "", errors.New("arisa: markdown message is empty")
		}
		return richTextJSON(rich), nil
	}, textScript(text))
}

func sendLocation(ctx context.Context, serial string, channelID int64, loc Location) error {
	return sendShare(ctx, serial, channelID, loc.attachmentJSON, locationIntentScript)
}

func (c *ChatContext) ReplyMarkdown(text string, opts ...SendOption) error {
	if c == nil {
		return ErrNilChat
	}
	cfg := newSendConfig(opts)
	ctx := c.Context()
	channelID, err := cfg.channel(ctx, c.client, c.bot, c.ChannelID())
	if err != nil {
		return err
	}
	return sendMarkdown(ctx, botADBSerial(c.bot), channelID, text)
}

func chatReplyTo[T Target](c *ChatContext, target T, send func(context.Context, int64) error) error {
	if c == nil {
		return ErrNilChat
	}
	ctx := c.Context()
	ch, err := resolveChannel(ctx, c.client, c.bot, target)
	if err != nil {
		return err
	}
	return send(ctx, ch.ID)
}

func botReplyTo[T Target](ctx context.Context, b *Bot, target T, send func(context.Context, int64) error) error {
	if b == nil {
		return ErrNoClient
	}
	ctx = orBackground(ctx)
	ch, err := resolveChannel(ctx, b.client, b, target)
	if err != nil {
		return err
	}
	return send(ctx, ch.ID)
}

func (c *ChatContext) ReplyMarkdownTo[T Target](target T, text string) error {
	return chatReplyTo(c, target, func(ctx context.Context, channelID int64) error {
		return sendMarkdown(ctx, botADBSerial(c.bot), channelID, text)
	})
}

func (c *ChatContext) ReplyRawMarkdown(text string, rich RichText, opts ...SendOption) error {
	if c == nil {
		return ErrNilChat
	}
	cfg := newSendConfig(opts)
	ctx := c.Context()
	channelID, err := cfg.channel(ctx, c.client, c.bot, c.ChannelID())
	if err != nil {
		return err
	}
	return sendRawMarkdown(ctx, botADBSerial(c.bot), channelID, text, rich)
}

func (c *ChatContext) ReplyRawMarkdownTo[T Target](target T, text string, rich RichText) error {
	return chatReplyTo(c, target, func(ctx context.Context, channelID int64) error {
		return sendRawMarkdown(ctx, botADBSerial(c.bot), channelID, text, rich)
	})
}

func (b *Bot) ReplyMarkdown[T Target](ctx context.Context, target T, text string, opts ...SendOption) error {
	if b == nil {
		return ErrNoClient
	}
	ctx = orBackground(ctx)
	cfg := newSendConfig(opts)
	channelID, err := botChannelID(ctx, b.client, b, &cfg, target)
	if err != nil {
		return err
	}
	return sendMarkdown(ctx, botADBSerial(b), channelID, text)
}

func (b *Bot) ReplyRawMarkdown[T Target](ctx context.Context, target T, text string, rich RichText, opts ...SendOption) error {
	if b == nil {
		return ErrNoClient
	}
	ctx = orBackground(ctx)
	cfg := newSendConfig(opts)
	channelID, err := botChannelID(ctx, b.client, b, &cfg, target)
	if err != nil {
		return err
	}
	return sendRawMarkdown(ctx, botADBSerial(b), channelID, text, rich)
}

type Location struct {
	Lat     float64
	Lon     float64
	Title   string
	Address string
}

type locationAttachment struct {
	Lat       float64 `json:"lat"`
	Lng       float64 `json:"lng"`
	Title     string  `json:"t"`
	Address   string  `json:"a"`
	Confirmed bool    `json:"c"`
}

func (loc Location) validate() error {
	if math.IsNaN(loc.Lat) || math.IsNaN(loc.Lon) || math.IsInf(loc.Lat, 0) || math.IsInf(loc.Lon, 0) {
		return errors.New("arisa: location coordinates must be finite numbers")
	}
	if loc.Lat < -90 || loc.Lat > 90 {
		return fmt.Errorf("arisa: location latitude %v is out of range", loc.Lat)
	}
	if loc.Lon < -180 || loc.Lon > 180 {
		return fmt.Errorf("arisa: location longitude %v is out of range", loc.Lon)
	}
	if loc.Lat == 0 && loc.Lon == 0 && strings.TrimSpace(loc.Title) == "" && strings.TrimSpace(loc.Address) == "" {
		return errors.New("arisa: location is empty")
	}
	return nil
}

func (loc Location) attachmentJSON() (string, error) {
	if err := loc.validate(); err != nil {
		return "", err
	}
	raw, err := jsonv2.Marshal(locationAttachment{
		Lat:     loc.Lat,
		Lng:     loc.Lon,
		Title:   loc.Title,
		Address: loc.Address,
	}, jsonMarshalOptions)
	if err != nil {
		return "", err
	}
	return strings.TrimRight(string(raw), "\n"), nil
}

func (c *ChatContext) ReplyLocation(loc Location) error {
	if c == nil {
		return ErrNilChat
	}
	return sendLocation(c.Context(), botADBSerial(c.bot), c.ChannelID(), loc)
}

func (c *ChatContext) ReplyLocationTo[T Target](target T, loc Location) error {
	return chatReplyTo(c, target, func(ctx context.Context, channelID int64) error {
		return sendLocation(ctx, botADBSerial(c.bot), channelID, loc)
	})
}

func (b *Bot) ReplyLocation[T Target](ctx context.Context, target T, loc Location) error {
	return botReplyTo(ctx, b, target, func(ctx context.Context, channelID int64) error {
		return sendLocation(ctx, botADBSerial(b), channelID, loc)
	})
}

const (
	maxMiniEmojis   = 150
	minMiniEmojiLen = 1
	maxMiniEmojiLen = 12
)

var miniEmojiIDPattern = regexp.MustCompile(`^\d+_\d+$`)

type MiniEmoji struct {
	ID  string
	At  int
	Len int
}

type miniEmojiKey struct {
	ID  string
	Len int
}

type miniEmojiItem struct {
	At  []int  `json:"at"`
	ID  string `json:"id"`
	Len int    `json:"len"`
}

type miniEmojiBody struct {
	Items     []miniEmojiItem `json:"items"`
	TotalItem int             `json:"total_item"`
	TotalLen  int             `json:"total_len"`
}

type miniEmojiAttachment struct {
	Emojis miniEmojiBody `json:"emojis"`
}

func miniEmojiAttachmentJSON(text string, emojis []MiniEmoji) (string, error) {
	if strings.TrimSpace(text) == "" {
		return "", errors.New("arisa: mini emoji message is empty")
	}
	if len(emojis) == 0 {
		return "", errors.New("arisa: mini emoji message needs at least one emoji")
	}
	if len(emojis) > maxMiniEmojis {
		return "", fmt.Errorf("arisa: kakaotalk takes at most %d mini emojis in a message, not %d", maxMiniEmojis, len(emojis))
	}
	units := utf16.Encode([]rune(text))
	opens := make([]int, 0, 4)
	for i, unit := range units {
		if unit == '(' {
			opens = append(opens, i)
		}
	}
	taken := make(map[int]bool, len(emojis))
	order := make([]miniEmojiKey, 0, len(emojis))
	byKey := make(map[miniEmojiKey][]int, len(emojis))
	next := 1
	for _, emoji := range emojis {
		id := strings.TrimSpace(emoji.ID)
		if !miniEmojiIDPattern.MatchString(id) {
			return "", fmt.Errorf("arisa: mini emoji id %q is not \"<item code>_<number>\", such as \"1234567_1\"", emoji.ID)
		}
		if emoji.At < 0 {
			return "", fmt.Errorf("arisa: mini emoji at %d is negative", emoji.At)
		}
		if emoji.Len < 0 {
			return "", fmt.Errorf("arisa: mini emoji len %d is negative", emoji.Len)
		}
		ordinal := emoji.At
		if ordinal == 0 {
			for taken[next] {
				next++
			}
			ordinal = next
		}
		if ordinal < 1 || ordinal > len(opens) {
			if emoji.At == 0 {
				return "", fmt.Errorf("arisa: no placeholder left for mini emoji %q: the text has %d '('", id, len(opens))
			}
			return "", fmt.Errorf("arisa: mini emoji %q is at the %dth '(', but the text has %d", id, emoji.At, len(opens))
		}
		if taken[ordinal] {
			return "", fmt.Errorf("arisa: two mini emojis are at the %dth '('", ordinal)
		}
		taken[ordinal] = true
		start := opens[ordinal-1]
		length := emoji.Len
		if length == 0 {
			close := -1
			for i := start + 1; i < len(units); i++ {
				if units[i] == ')' {
					close = i
					break
				}
			}
			if close < 0 {
				return "", fmt.Errorf("arisa: the placeholder at the %dth '(' has no ')'", ordinal)
			}
			length = close - start + 1
		}
		if length < minMiniEmojiLen || length > maxMiniEmojiLen || start+length > len(units) {
			return "", fmt.Errorf("arisa: the placeholder of mini emoji %q is %d characters; kakaotalk takes %d to %d, within the text", id, length, minMiniEmojiLen, maxMiniEmojiLen)
		}
		key := miniEmojiKey{ID: id, Len: length}
		if _, ok := byKey[key]; !ok {
			order = append(order, key)
		}
		byKey[key] = append(byKey[key], ordinal)
	}
	items := make([]miniEmojiItem, 0, len(order))
	totalItem, totalLen := 0, 0
	for _, key := range order {
		at := byKey[key]
		sort.Ints(at)
		totalItem += len(at)
		totalLen += key.Len * len(at)
		items = append(items, miniEmojiItem{At: at, ID: key.ID, Len: key.Len})
	}
	raw, err := jsonv2.Marshal(miniEmojiAttachment{Emojis: miniEmojiBody{
		Items:     items,
		TotalItem: totalItem,
		TotalLen:  totalLen,
	}}, jsonMarshalOptions)
	if err != nil {
		return "", err
	}
	return strings.TrimRight(string(raw), "\n"), nil
}

func sendMiniEmoji(ctx context.Context, serial string, channelID int64, text string, emojis []MiniEmoji) error {
	return sendShare(ctx, serial, channelID, func() (string, error) {
		return miniEmojiAttachmentJSON(text, emojis)
	}, textScript(text))
}

func (c *ChatContext) ReplyMiniEmoji(text string, emojis ...MiniEmoji) error {
	if c == nil {
		return ErrNilChat
	}
	return sendMiniEmoji(c.Context(), botADBSerial(c.bot), c.ChannelID(), text, emojis)
}

func (c *ChatContext) ReplyMiniEmojiTo[T Target](target T, text string, emojis ...MiniEmoji) error {
	return chatReplyTo(c, target, func(ctx context.Context, channelID int64) error {
		return sendMiniEmoji(ctx, botADBSerial(c.bot), channelID, text, emojis)
	})
}

func (b *Bot) ReplyMiniEmoji[T Target](ctx context.Context, target T, text string, emojis ...MiniEmoji) error {
	return botReplyTo(ctx, b, target, func(ctx context.Context, channelID int64) error {
		return sendMiniEmoji(ctx, botADBSerial(b), channelID, text, emojis)
	})
}

type ProfileCard struct {
	UserID              string
	NickName            string
	StatusMessage       string
	ProfileImageURL     string
	FullProfileImageURL string
}

type profileAttachment struct {
	UserID              int64  `json:"userId"`
	NickName            string `json:"nickName"`
	StatusMessage       string `json:"statusMessage,omitempty"`
	ProfileImageURL     string `json:"profileImageUrl,omitempty"`
	FullProfileImageURL string `json:"fullProfileImageUrl,omitempty"`
}

func (p ProfileCard) validate() (int64, error) {
	id := strings.TrimSpace(p.UserID)
	if id == "" {
		return 0, errors.New("arisa: profile userId is empty")
	}
	number, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("arisa: profile userId %q is not a number", p.UserID)
	}
	if number <= 0 {
		return 0, fmt.Errorf("arisa: profile userId %d must be positive", number)
	}
	if strings.TrimSpace(p.NickName) == "" {
		return 0, errors.New("arisa: profile nickName is empty")
	}
	return number, nil
}

func (p ProfileCard) attachmentJSON() (string, error) {
	userID, err := p.validate()
	if err != nil {
		return "", err
	}
	raw, err := jsonv2.Marshal(profileAttachment{
		UserID:              userID,
		NickName:            p.NickName,
		StatusMessage:       p.StatusMessage,
		ProfileImageURL:     p.ProfileImageURL,
		FullProfileImageURL: p.FullProfileImageURL,
	}, jsonMarshalOptions)
	if err != nil {
		return "", err
	}
	return strings.TrimRight(string(raw), "\n"), nil
}

func profileIntentScript(channelID int64, attachment string) string {
	return adbSendIntent(channelID, []string{
		"am start -n com.kakao.talk/.activity.RecentExcludeIntentFilterActivity",
		"-a " + profileAction,
		"--es EXTRA_CHAT_MESSAGE " + shellQuote(profileMessage),
		"--es EXTRA_CHAT_ATTACHMENT " + shellQuote(attachment),
		"--ei EXTRA_CHAT_MESSAGE_TYPE_VALUE " + strconv.FormatInt(int64(MessageTypeProfile), 10),
	})
}

func sendProfile(ctx context.Context, serial string, channelID int64, p ProfileCard) error {
	return sendShare(ctx, serial, channelID, p.attachmentJSON, profileIntentScript)
}

func (c *ChatContext) ReplyProfile(p ProfileCard) error {
	if c == nil {
		return ErrNilChat
	}
	return sendProfile(c.Context(), botADBSerial(c.bot), c.ChannelID(), p)
}

func (c *ChatContext) ReplyProfileTo[T Target](target T, p ProfileCard) error {
	return chatReplyTo(c, target, func(ctx context.Context, channelID int64) error {
		return sendProfile(ctx, botADBSerial(c.bot), channelID, p)
	})
}

func (b *Bot) ReplyProfile[T Target](ctx context.Context, target T, p ProfileCard) error {
	return botReplyTo(ctx, b, target, func(ctx context.Context, channelID int64) error {
		return sendProfile(ctx, botADBSerial(b), channelID, p)
	})
}

type Contact struct {
	Name  string
	Phone string
	Fax   string
	Email string
}

func (ct Contact) validate() error {
	if ct.empty() {
		return errors.New("arisa: contact is empty")
	}
	return nil
}

func (ct Contact) empty() bool {
	return strings.TrimSpace(ct.Name) == "" &&
		strings.TrimSpace(ct.Phone) == "" &&
		strings.TrimSpace(ct.Fax) == "" &&
		strings.TrimSpace(ct.Email) == ""
}

func (ct Contact) displayName() string {
	for _, value := range [4]string{ct.Name, ct.Phone, ct.Fax, ct.Email} {
		if name := strings.TrimSpace(value); name != "" {
			return name
		}
	}
	return ""
}

const vcardSpecials = "\\;,\r\n"

func vcardEscape(value string) string {
	if !strings.ContainsAny(value, vcardSpecials) {
		return value
	}
	var b strings.Builder
	b.Grow(len(value) + 8)
	for i := 0; i < len(value); i++ {
		switch c := value[i]; c {
		case '\\', ';', ',':
			b.WriteByte('\\')
			b.WriteByte(c)
		case '\r':
			if i+1 < len(value) && value[i+1] == '\n' {
				i++
			}
			b.WriteString(`\n`)
		case '\n':
			b.WriteString(`\n`)
		default:
			b.WriteByte(c)
		}
	}
	return b.String()
}

func writeVCardLine(b *strings.Builder, line string) {
	if b.Len() > 0 {
		b.WriteString("\r\n")
	}
	b.WriteString(line)
}

func writeVCardField(b *strings.Builder, prefix, value string) {
	if b.Len() > 0 {
		b.WriteString("\r\n")
	}
	b.WriteString(prefix)
	b.WriteString(vcardEscape(value))
}

func writeVCardValue(b *strings.Builder, prefix, value string) {
	if value = strings.TrimSpace(value); value != "" {
		writeVCardField(b, prefix, value)
	}
}

func (ct Contact) vCard() (string, error) {
	if err := ct.validate(); err != nil {
		return "", err
	}
	name := vcardEscape(ct.displayName())
	var b strings.Builder
	b.Grow(128 + len(name)*2 + len(ct.Phone) + len(ct.Fax) + len(ct.Email))
	writeVCardLine(&b, "BEGIN:VCARD")
	writeVCardLine(&b, "VERSION:3.0")
	b.WriteString("\r\nN:;")
	b.WriteString(name)
	b.WriteString(";;;\r\nFN:")
	b.WriteString(name)
	writeVCardValue(&b, "TEL;TYPE=CELL:", ct.Phone)
	writeVCardValue(&b, "TEL;TYPE=FAX:", ct.Fax)
	writeVCardValue(&b, "EMAIL;TYPE=INTERNET:", ct.Email)
	writeVCardLine(&b, "END:VCARD")
	b.WriteString("\r\n")
	return b.String(), nil
}

func contactIntentScript(channelID int64, vcard string) string {
	encoded := make([]byte, base64.StdEncoding.EncodedLen(len(vcard)))
	base64.StdEncoding.Encode(encoded, []byte(vcard))
	target := fileProviderURL + contactFileName + "?name=" + contactFileName + "&mimeType=" + contactMimeType
	var b strings.Builder
	b.Grow(len(encoded) + 512)
	b.WriteString("rm -f /sdcard/Download/mio-contact*.vcf\n")
	b.WriteString("echo '")
	b.Write(encoded)
	b.WriteString("' | base64 -d > /sdcard/Download/")
	b.WriteString(contactFileName)
	b.WriteString("\n")
	b.WriteString("[ -s /sdcard/Download/")
	b.WriteString(contactFileName)
	b.WriteString(" ] || echo '")
	b.WriteString("Error: failed to write the contact vCard to /sdcard/Download/")
	b.WriteString(contactFileName)
	b.WriteString("'\n")
	b.WriteString("pm path io.zugu.fileprovider >/dev/null 2>&1 || echo '")
	b.WriteString("Error: io.zugu.fileprovider is not installed on this device, so the contact vCard cannot be shared")
	b.WriteString("'\n")
	b.WriteString(adbSendIntent(channelID, []string{
		"am start -n com.kakao.talk/.activity.RecentExcludeIntentFilterActivity",
		"-a android.intent.action.SEND -t " + contactMimeType,
		"--eu android.intent.extra.STREAM " + shellQuote(target),
	}))
	b.WriteString("sleep 8\nrm -f /sdcard/Download/")
	b.WriteString(contactFileName)
	b.WriteByte('\n')
	return b.String()
}

func sendContact(ctx context.Context, serial string, channelID int64, ct Contact) error {
	return sendShare(ctx, serial, channelID, ct.vCard, contactIntentScript)
}

func (c *ChatContext) ReplyContact(ct Contact) error {
	if c == nil {
		return ErrNilChat
	}
	return sendContact(c.Context(), botADBSerial(c.bot), c.ChannelID(), ct)
}

func (c *ChatContext) ReplyContactTo[T Target](target T, ct Contact) error {
	return chatReplyTo(c, target, func(ctx context.Context, channelID int64) error {
		return sendContact(ctx, botADBSerial(c.bot), channelID, ct)
	})
}

func (b *Bot) ReplyContact[T Target](ctx context.Context, target T, ct Contact) error {
	return botReplyTo(ctx, b, target, func(ctx context.Context, channelID int64) error {
		return sendContact(ctx, botADBSerial(b), channelID, ct)
	})
}
