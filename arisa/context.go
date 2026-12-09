package arisa

import (
	"context"
	"fmt"
	"reflect"
	"strconv"
	"strings"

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

	return &ChatContext{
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

func (c *ChatContext) GetSource(opts ...CallOption) (*ChatContext, error) {
	if c == nil || c.Raw == nil || c.client == nil {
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

func (c *ChatContext) GetMentions(opts ...CallOption) ([]*User, error) {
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
