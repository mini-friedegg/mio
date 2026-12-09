package arisa

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"time"

	jsonv2 "encoding/json/v2"
)

type ChatContext struct {
	client *Client
	bot    *Bot
	ctx    context.Context

	ID int64

	ThreadID int64
	IsThread bool
	Scope    string
	Type     int32

	Channel *Channel

	User *User

	ProfileLinkID int64

	Message string
	Text    string

	Command string
	Param   string
	Args    []string

	Attachment Attachment

	Raw *MessageEvent
}

func NewChatContext(c *Client, m *MessageEvent) *ChatContext {
	return newChatContext(context.Background(), c, nil, m)
}

func newChatContext(parent context.Context, c *Client, b *Bot, m *MessageEvent) *ChatContext {
	if parent == nil {
		parent = context.Background()
	}
	if m == nil {
		m = &MessageEvent{}
	}

	user := m.Author
	if user == nil {
		user = &User{}
	} else if user.Name == "" {
		cp := *user
		cp.Name = strconv.FormatInt(cp.ID, 10)
		user = &cp
	}

	body := strings.TrimSpace(m.Text)
	if strings.HasPrefix(body, "--->") {
		body = strings.TrimSpace(body[len("--->"):])
	}
	cmd, param, args := splitCommand(body)

	chat := &ChatContext{
		client:     c,
		bot:        b,
		ctx:        parent,
		ID:         m.ID,
		ThreadID:   m.ThreadID,
		IsThread:   m.IsThread(),
		Scope:      m.Scope,
		Type:       m.Type,
		Channel:    bindChannel(c, b, m.Channel),
		User:       user,
		Message:    m.Text,
		Text:       m.Text,
		Command:    cmd,
		Param:      param,
		Args:       args,
		Attachment: m.Attachment,
		Raw:        m,
	}
	c.fillLinkID(parent, chat.Channel)
	chat.ProfileLinkID = c.profileLinkID(parent, chat.Channel, chat.User)
	chat.restoreLongText()
	return chat
}

func splitCommand(text string) (cmd, param string, args []string) {
	t := strings.TrimSpace(text)
	if t == "" {
		return "", "", nil
	}
	i := strings.IndexAny(t, " \t\r\n")
	if i < 0 {
		return t, "", nil
	}
	cmd = t[:i]
	param = strings.TrimSpace(t[i+1:])
	if param != "" {
		args = strings.Fields(param)
	}
	return cmd, param, args
}

func (c *ChatContext) Context() context.Context {
	if c == nil || c.ctx == nil {
		return context.Background()
	}
	return c.ctx
}

func (c *ChatContext) WithContext(ctx context.Context) *ChatContext {
	if c == nil {
		return nil
	}
	clone := *c
	if ctx == nil {
		ctx = context.Background()
	}
	clone.ctx = ctx
	return &clone
}

func (c *ChatContext) Client() *Client {
	if c == nil {
		return nil
	}
	return c.client
}

func (c *ChatContext) Bot() *Bot {
	if c == nil {
		return nil
	}
	return c.bot
}

func (c *ChatContext) ChannelID() int64 {
	if c == nil || c.Channel == nil {
		return 0
	}
	return c.Channel.ID
}

func (c *ChatContext) Reply(text string, opts ...SendOption) error {
	if c == nil {
		return ErrNilChat
	}
	cfg := newSendConfig(opts)
	ctx := c.Context()
	channelID, err := cfg.channel(ctx, c.client, c.bot, c.ChannelID())
	if err != nil {
		return err
	}
	return replyToChannel(ctx, c.client, channelID, text, cfg.threadID(c.ThreadID))
}

func (c *ChatContext) ReplyMedia[M MediaInput](input M, opts ...SendOption) error {
	if c == nil {
		return ErrNilChat
	}
	cfg := newSendConfig(opts)
	ctx := c.Context()
	channelID, err := cfg.channel(ctx, c.client, c.bot, c.ChannelID())
	if err != nil {
		return err
	}
	files, err := normalizeMedia(ctx, input)
	if err != nil {
		return err
	}
	return sendMediaFiles(ctx, c.client, channelID, files, cfg.modes()...)
}

func normalizeMedia[M MediaInput](ctx context.Context, input M) ([]MediaFile, error) {
	switch v := any(input).(type) {
	case []MediaFile:
		return v, nil
	case MediaFile:
		return []MediaFile{v}, nil
	case string:
		return mediaFromPath(ctx, v)
	case []string:
		return mediaFromPaths(ctx, v)
	case []byte:
		return []MediaFile{PrepareMediaBytes(v)}, nil
	}
	return normalizeMediaValue(ctx, reflect.ValueOf(input))
}

func mediaFromPath(ctx context.Context, source string) ([]MediaFile, error) {
	mf, err := prepareMedia(ctx, source)
	if err != nil {
		return nil, err
	}
	return []MediaFile{mf}, nil
}

func mediaFromPaths(ctx context.Context, sources []string) ([]MediaFile, error) {
	files := make([]MediaFile, 0, len(sources))
	for _, source := range sources {
		mf, err := prepareMedia(ctx, source)
		if err != nil {
			return nil, err
		}
		files = append(files, mf)
	}
	return files, nil
}

func normalizeMediaValue(ctx context.Context, value reflect.Value) ([]MediaFile, error) {
	if !value.IsValid() {
		return nil, fmt.Errorf("arisa: unsupported media input")
	}
	switch value.Kind() {
	case reflect.String:
		return mediaFromPath(ctx, value.String())
	case reflect.Slice:
		if value.Type().Elem().Kind() == reflect.Uint8 {
			return []MediaFile{PrepareMediaBytes(value.Bytes())}, nil
		}
		if value.Type().Elem().Kind() == reflect.String {
			sources := make([]string, 0, value.Len())
			for i := 0; i < value.Len(); i++ {
				sources = append(sources, value.Index(i).String())
			}
			return mediaFromPaths(ctx, sources)
		}
		if value.Type().Elem().ConvertibleTo(mediaFileType) {
			files := make([]MediaFile, 0, value.Len())
			for i := 0; i < value.Len(); i++ {
				files = append(files, value.Index(i).Convert(mediaFileType).Interface().(MediaFile))
			}
			return files, nil
		}
	}
	return nil, fmt.Errorf("arisa: unsupported media input")
}

func (c *ChatContext) ReplyImage(source string, opts ...MediaOption) error {
	if c == nil {
		return ErrNilChat
	}
	mf, err := prepareMedia(c.Context(), source, opts...)
	if err != nil {
		return err
	}
	return c.ReplyMedia([]MediaFile{mf}, WithMediaMode(MediaSingle))
}

func (c *ChatContext) ReplyImageBytes(name string, data []byte) error {
	if c == nil {
		return ErrNilChat
	}
	if name == "" {
		name = "image.png"
	}
	return c.ReplyMedia([]MediaFile{{Name: name, Data: data}}, WithMediaMode(MediaSingle))
}

func (c *ChatContext) HasSource() bool {
	if c == nil || c.Raw == nil {
		return false
	}
	return c.Raw.SourceID() != 0
}

func (c *ChatContext) GetSource() (*ChatContext, error) {
	if c == nil || c.Raw == nil || c.client == nil || c.Channel == nil {
		return nil, nil
	}
	ctx := c.Context()
	srcID := c.Raw.SourceID()
	if srcID == 0 {
		return nil, nil
	}
	ev, err := c.client.GetMessage(ctx, c.Channel.ID, srcID)
	if err != nil || ev == nil {
		return nil, err
	}
	return newChatContext(ctx, c.client, c.bot, ev), nil
}

func (c *ChatContext) GetReadMembers(opts ...CallOption) ([]*User, error) {
	cfg := newCallConfig(opts)
	return c.membersByWatermark(c.Context(), true, cfg.messageID)
}

func (c *ChatContext) GetUnreadMembers(opts ...CallOption) ([]*User, error) {
	cfg := newCallConfig(opts)
	return c.membersByWatermark(c.Context(), false, cfg.messageID)
}

func (c *ChatContext) membersByWatermark(ctx context.Context, wantRead bool, messageID int64) ([]*User, error) {
	if c == nil || c.client == nil {
		return nil, ErrNoClient
	}
	if c.Channel == nil {
		return nil, ErrNilChannel
	}
	targetID := c.ID
	if messageID > 0 {
		targetID = messageID
	} else if c.Raw != nil && c.Raw.SourceID() != 0 {
		targetID = c.Raw.SourceID()
	}
	return watermarkMembers(ctx, c.client, c.Channel.ID, targetID, wantRead)
}

func (c *ChatContext) GetThreadChats(opts ...CallOption) ([]*ChatContext, error) {
	if c == nil || c.client == nil {
		return nil, ErrNoClient
	}
	if c.Channel == nil {
		return nil, ErrNilChannel
	}
	cfg := newCallConfig(opts)
	ctx := c.Context()
	tid := cfg.threadID(c.ThreadID)
	if tid == 0 {
		tid = c.ID
	}
	if tid == 0 {
		return nil, nil
	}
	ids, err := queryIDs(ctx, c.client, "SELECT id FROM chat_logs WHERE chat_id = ? AND thread_id = ? ORDER BY _id ASC", c.Channel.ID, tid)
	if err != nil || len(ids) == 0 {
		return nil, err
	}
	return chatsByIDs(ctx, c.client, c.bot, c.Channel.ID, ids)
}

func (c *ChatContext) GetPrevChat(opts ...CallOption) (*ChatContext, error) {
	cfg := newCallConfig(opts)
	return c.adjacentChat(&cfg, "<", "DESC")
}

func (c *ChatContext) GetNextChat(opts ...CallOption) (*ChatContext, error) {
	cfg := newCallConfig(opts)
	return c.adjacentChat(&cfg, ">", "ASC")
}

func (c *ChatContext) adjacentChat(cfg *callConfig, op, order string) (*ChatContext, error) {
	if c == nil || c.client == nil {
		return nil, ErrNoClient
	}
	if c.Channel == nil {
		return nil, ErrNilChannel
	}
	ctx := c.Context()
	rows, err := c.client.RawQuery(ctx,
		fmt.Sprintf("SELECT id FROM chat_logs WHERE chat_id = ? AND _id %s (SELECT _id FROM chat_logs WHERE chat_id = ? AND id = ?) ORDER BY _id %s LIMIT 1 OFFSET ?", op, order),
		c.Channel.ID, c.Channel.ID, c.ID, cfg.chatCount(1)-1,
	)
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	id := toInt64(rows[0]["id"])
	if id == 0 {
		return nil, nil
	}
	ev, err := c.client.GetMessage(ctx, c.Channel.ID, id)
	if err != nil || ev == nil {
		return nil, err
	}
	return newChatContext(ctx, c.client, c.bot, ev), nil
}

func (c *ChatContext) IsNormal() bool     { return c != nil && c.Type == 1 }
func (c *ChatContext) IsPhoto() bool      { return c != nil && c.Type == 2 }
func (c *ChatContext) IsVideo() bool      { return c != nil && c.Type == 3 }
func (c *ChatContext) IsAudio() bool      { return c != nil && c.Type == 5 }
func (c *ChatContext) IsFile() bool       { return c != nil && c.Type == 18 }
func (c *ChatContext) IsReply() bool      { return c != nil && c.Type == 26 }
func (c *ChatContext) IsMultiPhoto() bool { return c != nil && c.Type == 27 }
func (c *ChatContext) IsEmoticon() bool {
	return c != nil && (c.Type == 12 || c.Type == 20 || c.Type == 25)
}

func (c *ChatContext) IsMention() bool {
	if c == nil || c.Raw == nil {
		return false
	}
	return c.Raw.IsMention()
}

func (c *ChatContext) GetMentions() ([]*User, error) {
	if c == nil || c.Raw == nil {
		return nil, nil
	}
	ids := c.Raw.MentionIDs()
	if len(ids) == 0 {
		return nil, nil
	}
	if c.client == nil {
		users := make([]*User, 0, len(ids))
		for _, id := range ids {
			users = append(users, &User{ID: id})
		}
		return users, nil
	}
	ctx := c.Context()
	var channelID int64
	if c.Channel != nil {
		channelID = c.Channel.ID
	}
	return c.client.GetUsers(ctx, channelID, ids)
}

func (c *ChatContext) String() string {
	if c == nil {
		return "<nil>"
	}
	name := ""
	if c.Channel != nil {
		name = c.Channel.Name
	}
	user := ""
	if c.User != nil {
		user = c.User.Name
	}
	return fmt.Sprintf("%s/%s: %s", name, user, c.Text)
}

func queryIDs(ctx context.Context, c *Client, sql string, args ...any) ([]int64, error) {
	rows, err := c.RawQuery(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	ids := make([]int64, 0, len(rows))
	for _, row := range rows {
		if id := toInt64(row["id"]); id != 0 {
			ids = append(ids, id)
		}
	}
	return ids, nil
}

func chatsByIDs(ctx context.Context, c *Client, b *Bot, channelID int64, ids []int64) ([]*ChatContext, error) {
	msgs, err := c.GetMessages(ctx, channelID, ids)
	if err != nil {
		msgs, err = c.getMessagesOneByOne(ctx, channelID, ids)
		if err != nil {
			return nil, err
		}
	}
	out := make([]*ChatContext, 0, len(msgs))
	for _, m := range msgs {
		out = append(out, newChatContext(ctx, c, b, m))
	}
	return out, nil
}

func watermarkMembers(ctx context.Context, c *Client, channelID, targetID int64, wantRead bool) ([]*User, error) {
	rows, err := c.RawQuery(ctx, "SELECT active_member_ids, watermarks FROM chat_rooms WHERE id = ?", channelID)
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	memberIDs := parseJSONInt64Array(rows[0]["active_member_ids"])
	watermarks := parseJSONInt64Array(rows[0]["watermarks"])
	if len(memberIDs) != len(watermarks) {
		return nil, nil
	}
	var matched []int64
	for i, id := range memberIDs {
		if id == 0 {
			continue
		}
		if (watermarks[i] >= targetID) == wantRead {
			matched = append(matched, id)
		}
	}
	if len(matched) == 0 {
		return nil, nil
	}
	return c.GetUsers(ctx, channelID, matched)
}

func parseJSONInt64Array(v any) []int64 {
	switch value := v.(type) {
	case []int64:
		return value
	case []any:
		out := make([]int64, 0, len(value))
		for _, item := range value {
			out = append(out, toInt64(item))
		}
		return out
	case string:
		return parseInt64Array(value)
	}
	return nil
}

func parseInt64Array(value string) []int64 {
	body := strings.TrimSpace(value)
	if len(body) < 2 || body[0] != '[' || body[len(body)-1] != ']' {
		return nil
	}
	inner := strings.TrimSpace(body[1 : len(body)-1])
	if inner == "" {
		return nil
	}
	out := make([]int64, 0, strings.Count(inner, ",")+1)
	start := 0
	for i := 0; i <= len(inner); i++ {
		if i < len(inner) && inner[i] != ',' {
			continue
		}
		id, err := strconv.ParseInt(strings.TrimSpace(inner[start:i]), 10, 64)
		start = i + 1
		if err != nil {
			var decoded []int64
			if jsonv2.Unmarshal([]byte(value), &decoded, jsonUnmarshalOptions) != nil {
				return nil
			}
			return decoded
		}
		out = append(out, id)
	}
	return out
}

const (
	longTextRoot       = "/data/media/0/Android/data/com.kakao.talk/contents"
	longTextActivity   = "com.kakao.talk/.activity.longmessage.presentation.LongMessageActivity"
	longTextBudget     = 25 * time.Second
	longTextPollEvery  = 500 * time.Millisecond
	longTextHead       = 64
	longTextFresh      = 8 * time.Second
	longTextCacheLimit = 1024
)

var longTextFailures = [][]byte{[]byte("Error:"), []byte("Failure")}

type longTextKey struct {
	channel int64
	message int64
}

var longTextPaths sync.Map

func (c *ChatContext) restoreLongText() {
	c.restoreLongTextWithin(longTextFresh)
}

func (c *ChatContext) restoreLongTextWithin(freshWindow time.Duration) {
	if c == nil || c.bot == nil || c.bot.client == nil || c.Raw == nil {
		return
	}
	if c.Type != MessageTypeText || c.ChannelID() == 0 || c.ID == 0 {
		return
	}
	att := c.Raw.Attachment
	if len(att) == 0 || !attachmentBool(att["sd"]) {
		return
	}
	size := int(toInt64(att["s"]))
	if size <= len(c.Raw.Text) {
		return
	}
	body, err := fetchLongText(c.Context(), botADBSerial(c.bot), c.ChannelID(), c.ID, size, c.Raw.Text, freshWindow)
	if err != nil {
		c.bot.logf("[go-arisa] longtext %d/%d: %v", c.ChannelID(), c.ID, err)
		return
	}
	if len(body) == 0 {
		return
	}
	c.Text = string(body)
}

func fetchLongText(ctx context.Context, explicitSerial string, channelID, messageID int64, size int, preview string, freshWindow time.Duration) (body []byte, err error) {
	defer func() {
		if r := recover(); r != nil {
			body, err = nil, fmt.Errorf("arisa: long text %d: %v", messageID, r)
		}
	}()

	ctx, cancel := context.WithTimeout(orBackground(ctx), longTextBudget)
	defer cancel()

	path, err := adbExecutable()
	if err != nil {
		return nil, err
	}
	serial, err := adbSerial(ctx, path, explicitSerial)
	if err != nil {
		return nil, err
	}
	release, err := lockAdb(ctx)
	if err != nil {
		return nil, err
	}
	defer release()

	key := longTextKey{channel: channelID, message: messageID}
	if cached, ok := longTextPaths.Load(key); ok {
		if data, err := readLongText(ctx, path, serial, cached.(string), size); err == nil {
			return data, nil
		}
		longTextPaths.Delete(key)
	}
	if err := triggerLongText(ctx, path, serial, channelID, messageID); err != nil {
		return nil, err
	}
	cleanup := context.WithoutCancel(ctx)
	defer func() {
		closeContext, cancel := context.WithTimeout(cleanup, adbTimeout)
		defer cancel()
		adbCommand(closeContext, path, serial, "shell", "input", "keyevent", "KEYCODE_BACK")
	}()

	start := time.Now()
	since := start.Unix()
	freshUntil := start.Add(freshWindow)
	settled := false
	ticker := time.NewTicker(longTextPollEvery)
	defer ticker.Stop()
	for {
		fresh, stale := scanLongText(ctx, path, serial, channelID, size, since)
		if fresh != "" {
			if data, err := readLongText(ctx, path, serial, fresh, size); err == nil {
				cacheLongTextPath(key, fresh)
				return data, nil
			}
		}
		if !settled && time.Now().After(freshUntil) {
			settled = true
			if file, data := pickCachedLongText(ctx, path, serial, stale, size, preview); data != nil {
				cacheLongTextPath(key, file)
				return data, nil
			}
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-ticker.C:
		}
	}
}

func cacheLongTextPath(key longTextKey, file string) {
	n := 0
	longTextPaths.Range(func(any, any) bool {
		n++
		return n <= longTextCacheLimit
	})
	if n >= longTextCacheLimit {
		longTextPaths.Clear()
	}
	longTextPaths.Store(key, file)
}

func pickCachedLongText(ctx context.Context, path, serial string, stale []string, size int, preview string) (string, []byte) {
	for _, file := range stale {
		data, err := readLongText(ctx, path, serial, file, size)
		if err != nil {
			continue
		}
		if len(stale) == 1 || longTextHeadMatches(data, preview) {
			return file, data
		}
	}
	return "", nil
}

func longTextHeadMatches(body []byte, preview string) bool {
	n := min(len(preview), longTextHead, len(body))
	return n > 0 && bytes.HasPrefix(body, []byte(preview[:n]))
}

func triggerLongText(ctx context.Context, path, serial string, channelID, messageID int64) error {
	if _, err := adbCommand(ctx, path, serial, "shell", "input", "keyevent", "KEYCODE_BACK"); err != nil {
		return err
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(300 * time.Millisecond):
	}
	output, err := adbCommand(ctx, path, serial, "shell", "am", "start", "-n", longTextActivity,
		"--el", "chat_id", strconv.FormatInt(channelID, 10),
		"--el", "chat_log_id", strconv.FormatInt(messageID, 10),
		"--ez", "use_trailer", "true",
	)
	if err != nil {
		return err
	}
	for _, failure := range longTextFailures {
		if bytes.Contains(output, failure) {
			return fmt.Errorf("arisa: long text %d: %s", messageID, strings.TrimSpace(string(output)))
		}
	}
	return nil
}

func longTextScanScript(channelID int64) string {
	id := strconv.FormatInt(channelID, 10)
	var b strings.Builder
	b.Grow(192 + len(id)*2)
	b.WriteString("for f in ")
	b.WriteString(longTextRoot)
	b.WriteByte('/')
	b.WriteString(id)
	b.WriteString("/*/* ")
	b.WriteString(longTextRoot)
	b.WriteByte('/')
	b.WriteString(id)
	b.WriteString("/*/*/*; do [ -f \"$f\" ] || continue; stat -c '%Y %s %n' \"$f\"; done")
	return b.String()
}

func scanLongText(ctx context.Context, path, serial string, channelID int64, size int, since int64) (string, []string) {
	output, err := adbCommand(ctx, path, serial, "shell", longTextScanScript(channelID))
	if err != nil {
		return "", nil
	}
	return parseLongTextScan(output, size, since)
}

func parseLongTextScan(output []byte, size int, since int64) (string, []string) {
	fresh := ""
	var newest int64
	var stale []string
	var seen map[string]struct{}
	for len(output) > 0 {
		line := output
		if i := bytes.IndexByte(output, '\n'); i >= 0 {
			line, output = output[:i], output[i+1:]
		} else {
			output = nil
		}
		modifiedField, rest, ok := cutField(line)
		if !ok {
			continue
		}
		sizeField, fileField, ok := cutField(rest)
		if !ok {
			continue
		}
		modified, ok := parseDecimal(modifiedField)
		if !ok {
			continue
		}
		length, ok := parseDecimal(sizeField)
		if !ok || length != int64(size) {
			continue
		}
		for len(fileField) > 0 && isFieldSpace(fileField[len(fileField)-1]) {
			fileField = fileField[:len(fileField)-1]
		}
		if modified >= since-2 {
			if modified >= newest {
				fresh, newest = string(fileField), modified
			}
			continue
		}
		if seen == nil {
			seen = make(map[string]struct{}, 4)
		}
		file := string(fileField)
		if _, ok := seen[file]; ok {
			continue
		}
		seen[file] = struct{}{}
		stale = append(stale, file)
	}
	return fresh, stale
}

func cutField(line []byte) (field, rest []byte, ok bool) {
	i := 0
	for i < len(line) && isFieldSpace(line[i]) {
		i++
	}
	start := i
	for i < len(line) && !isFieldSpace(line[i]) {
		i++
	}
	if start == i {
		return nil, nil, false
	}
	field = line[start:i]
	for i < len(line) && isFieldSpace(line[i]) {
		i++
	}
	return field, line[i:], true
}

func isFieldSpace(c byte) bool {
	return c == ' ' || c == '\t' || c == '\r'
}

func parseDecimal(value []byte) (int64, bool) {
	if len(value) == 0 {
		return 0, false
	}
	var n int64
	for _, c := range value {
		if c < '0' || c > '9' {
			return 0, false
		}
		n = n*10 + int64(c-'0')
	}
	return n, true
}

func readLongText(ctx context.Context, path, serial, file string, size int) ([]byte, error) {
	output, err := adbCommand(ctx, path, serial, "exec-out", "cat", file)
	if err != nil {
		return nil, err
	}
	if len(output) == 0 {
		return nil, errors.New("arisa: long text is empty")
	}
	if size > 0 && len(output) != size {
		return nil, fmt.Errorf("arisa: long text %s holds %d bytes, expected %d", file, len(output), size)
	}
	return output, nil
}
