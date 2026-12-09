package arisa

import (
	"context"
	"fmt"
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

func (c *ChatContext) Reply(text string, threadID ...int64) error {
	return c.ReplyContext(nil, text, threadID...)
}

func (c *ChatContext) ReplyContext(ctx context.Context, text string, threadID ...int64) error {
	if c == nil {
		return ErrNilChat
	}
	if ctx == nil {
		ctx = c.Context()
	}
	tid := c.ThreadID
	if len(threadID) > 0 {
		tid = threadID[0]
	}
	return replyToChannel(ctx, c.client, c.ChannelID(), text, tid)
}

func (c *ChatContext) ReplyTo[T Target](target T, text string, threadID ...int64) error {
	return c.ReplyToContext(nil, target, text, threadID...)
}

func (c *ChatContext) ReplyToContext[T Target](ctx context.Context, target T, text string, threadID ...int64) error {
	if c == nil {
		return ErrNilChat
	}
	if ctx == nil {
		ctx = c.Context()
	}
	return replyToTarget(ctx, c.client, c.bot, target, text, firstThreadID(threadID))
}

func (c *ChatContext) ReplyMedia[M MediaInput](input M, mode ...MediaMode) error {
	return c.ReplyMediaContext(nil, input, mode...)
}

func (c *ChatContext) ReplyMediaContext[M MediaInput](ctx context.Context, input M, mode ...MediaMode) error {
	if c == nil {
		return ErrNilChat
	}
	if ctx == nil {
		ctx = c.Context()
	}
	files, err := normalizeMedia(ctx, input)
	if err != nil {
		return err
	}
	return sendMediaFiles(ctx, c.client, c.ChannelID(), files, mode...)
}

func normalizeMedia[M MediaInput](ctx context.Context, input M) ([]MediaFile, error) {
	switch v := any(input).(type) {
	case []MediaFile:
		return v, nil
	case MediaFile:
		return []MediaFile{v}, nil
	case string:
		mf, err := PrepareMediaContext(ctx, v)
		if err != nil {
			return nil, err
		}
		return []MediaFile{mf}, nil
	case []string:
		files := make([]MediaFile, 0, len(v))
		for _, s := range v {
			mf, err := PrepareMediaContext(ctx, s)
			if err != nil {
				return nil, err
			}
			files = append(files, mf)
		}
		return files, nil
	case []byte:
		return []MediaFile{PrepareMediaBytes(v)}, nil
	}
	return nil, fmt.Errorf("arisa: unsupported media input")
}

func (c *ChatContext) ReplyImage(source string, opts ...MediaOption) error {
	return c.ReplyImageContext(nil, source, opts...)
}

func (c *ChatContext) ReplyImageContext(ctx context.Context, source string, opts ...MediaOption) error {
	mf, err := PrepareMediaContext(ctx, source, opts...)
	if err != nil {
		return err
	}
	return c.ReplyMediaContext(ctx, []MediaFile{mf}, MediaSingle)
}

func (c *ChatContext) ReplyImageBytes(name string, data []byte) error {
	return c.ReplyImageBytesContext(nil, name, data)
}

func (c *ChatContext) ReplyImageBytesContext(ctx context.Context, name string, data []byte) error {
	if name == "" {
		name = "image.png"
	}
	return c.ReplyMediaContext(ctx, []MediaFile{{Name: name, Data: data}}, MediaSingle)
}

func (c *ChatContext) HasSource() bool {
	if c == nil || c.Raw == nil {
		return false
	}
	return c.Raw.SourceID() != 0
}

func (c *ChatContext) GetSource() (*ChatContext, error) {
	return c.GetSourceContext(nil)
}

func (c *ChatContext) GetSourceContext(ctx context.Context) (*ChatContext, error) {
	if c == nil || c.Raw == nil || c.client == nil {
		return nil, nil
	}
	if ctx == nil {
		ctx = c.Context()
	}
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

func (c *ChatContext) GetReadMembers(messageID ...int64) ([]*User, error) {
	return c.GetReadMembersContext(nil, messageID...)
}

func (c *ChatContext) GetReadMembersContext(ctx context.Context, messageID ...int64) ([]*User, error) {
	return c.membersByWatermark(ctx, true, messageID...)
}

func (c *ChatContext) GetUnreadMembers(messageID ...int64) ([]*User, error) {
	return c.GetUnreadMembersContext(nil, messageID...)
}

func (c *ChatContext) GetUnreadMembersContext(ctx context.Context, messageID ...int64) ([]*User, error) {
	return c.membersByWatermark(ctx, false, messageID...)
}

func (c *ChatContext) membersByWatermark(ctx context.Context, wantRead bool, messageID ...int64) ([]*User, error) {
	if c == nil || c.client == nil {
		return nil, ErrNoClient
	}
	if c.Channel == nil {
		return nil, ErrNilChannel
	}
	if ctx == nil {
		ctx = c.Context()
	}
	targetID := c.ID
	if len(messageID) > 0 && messageID[0] > 0 {
		targetID = messageID[0]
	} else if c.Raw != nil && c.Raw.SourceID() != 0 {
		targetID = c.Raw.SourceID()
	}
	return watermarkMembers(ctx, c.client, c.Channel.ID, targetID, wantRead)
}

func (c *ChatContext) GetThreadChats(threadID ...int64) ([]*ChatContext, error) {
	return c.GetThreadChatsContext(nil, threadID...)
}

func (c *ChatContext) GetThreadChatsContext(ctx context.Context, threadID ...int64) ([]*ChatContext, error) {
	if c == nil || c.client == nil {
		return nil, ErrNoClient
	}
	if c.Channel == nil {
		return nil, ErrNilChannel
	}
	if ctx == nil {
		ctx = c.Context()
	}
	tid := c.ThreadID
	if len(threadID) > 0 && threadID[0] > 0 {
		tid = threadID[0]
	} else if tid == 0 {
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

func (c *ChatContext) GetPrevChat(count ...int) (*ChatContext, error) {
	return c.GetPrevChatContext(nil, count...)
}

func (c *ChatContext) GetPrevChatContext(ctx context.Context, count ...int) (*ChatContext, error) {
	return c.adjacentChat(ctx, "id < ?", "DESC", count...)
}

func (c *ChatContext) GetNextChat(count ...int) (*ChatContext, error) {
	return c.GetNextChatContext(nil, count...)
}

func (c *ChatContext) GetNextChatContext(ctx context.Context, count ...int) (*ChatContext, error) {
	return c.adjacentChat(ctx, "id > ?", "ASC", count...)
}

func (c *ChatContext) adjacentChat(ctx context.Context, where, order string, count ...int) (*ChatContext, error) {
	if c == nil || c.client == nil {
		return nil, ErrNoClient
	}
	if c.Channel == nil {
		return nil, ErrNilChannel
	}
	if ctx == nil {
		ctx = c.Context()
	}
	n := 1
	if len(count) > 0 && count[0] > 0 {
		n = count[0]
	}
	rows, err := c.client.RawQuery(ctx,
		fmt.Sprintf("SELECT id FROM chat_logs WHERE chat_id = ? AND %s ORDER BY id %s LIMIT 1 OFFSET ?", where, order),
		c.Channel.ID, c.ID, n-1,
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

func (c *ChatContext) IsNormal() bool     { return c.Type == 1 }
func (c *ChatContext) IsPhoto() bool      { return c.Type == 2 }
func (c *ChatContext) IsVideo() bool      { return c.Type == 3 }
func (c *ChatContext) IsAudio() bool      { return c.Type == 5 }
func (c *ChatContext) IsFile() bool       { return c.Type == 18 }
func (c *ChatContext) IsReply() bool      { return c.Type == 26 }
func (c *ChatContext) IsMultiPhoto() bool { return c.Type == 27 }
func (c *ChatContext) IsEmoticon() bool   { return c.Type == 12 || c.Type == 20 || c.Type == 25 }

func (c *ChatContext) IsMention() bool {
	if c == nil || c.Raw == nil {
		return false
	}
	return c.Raw.IsMention()
}

func (c *ChatContext) GetMentions() ([]*User, error) {
	return c.GetMentionsContext(nil)
}

func (c *ChatContext) GetMentionsContext(ctx context.Context) ([]*User, error) {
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
	if ctx == nil {
		ctx = c.Context()
	}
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
		return nil, err
	}
	out := make([]*ChatContext, 0, len(msgs))
	for _, m := range msgs {
		out = append(out, newChatContext(context.Background(), c, b, m))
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
	var matched []int64
	for i, id := range memberIDs {
		var wm int64
		if i < len(watermarks) {
			wm = watermarks[i]
		}
		if (wm >= targetID) == wantRead {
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
			if id := toInt64(item); id != 0 {
				out = append(out, id)
			}
		}
		return out
	case string:
		if value == "" {
			return nil
		}
		var arr []int64
		if err := jsonv2.Unmarshal([]byte(value), &arr, jsonUnmarshalOptions); err != nil {
			return nil
		}
		return arr
	}
	return nil
}
