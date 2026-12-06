package arisa

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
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

	Attachment map[string]any

	Raw *MessageEvent
}

func NewChatContext(c *Client, m *MessageEvent) *ChatContext {
	return newChatContext(context.Background(), c, nil, m)
}

func newChatContext(parent context.Context, c *Client, b *Bot, m *MessageEvent) *ChatContext {
	if parent == nil {
		parent = context.Background()
	}

	ch := m.Channel
	if ch != nil {
		cp := *ch
		cp.client = c
		cp.bot = b
		if cp.Name == "" {
			if cp.PrivateName != "" {
				cp.Name = cp.PrivateName
			} else {
				cp.Name = fmt.Sprintf("%d", cp.ID)
			}
		}
		ch = &cp
	} else {
		ch = &Channel{client: c, bot: b}
	}
	author := m.Author
	user := author
	if user == nil {
		user = &User{}
	} else if user.Name == "" {
		u := *user
		u.Name = fmt.Sprintf("%d", u.ID)
		user = &u
	}

	body := m.Text
	if strings.HasPrefix(strings.TrimSpace(body), "--->") {
		body = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(body), "--->"))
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
		Channel:    ch,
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
	if c.ctx != nil {
		return c.ctx
	}
	return context.Background()
}

func (c *ChatContext) Client() *Client { return c.client }

func (c *ChatContext) Bot() *Bot { return c.bot }

// Reply sends a message. It keeps the plain form and adds a destination form,
// mirroring the overloads the original Node arisa API offered:
//
//	Reply("안녕")                     // this chat
//	Reply("안녕", threadID)           // this chat, as a thread reply
//	Reply(chatID, "안녕")             // another chat by id
//	Reply("방이름", "안녕")            // another chat by room name
//	Reply(chatID, "안녕", threadID)   // another chat by id, as a thread reply
//	Reply("방이름", "안녕", threadID)  // another chat by room name, as a thread reply
//
// A string followed by an integer is always read as (message, threadID), so
// every existing call keeps its meaning.
func (c *ChatContext) Reply(first any, rest ...any) error {
	channelID := int64(0)
	if c.Channel != nil {
		channelID = c.Channel.ID
	}
	return replyToDefault(c.Context(), c.client, c.bot, channelID, c.ThreadID, first, rest...)
}

// ReplyTo sends message to another channel identified by target, which may be
// a room name (string) or a chat id (int64, int, int32, uint64).
func (c *ChatContext) ReplyTo(target any, message any) error {
	return replyTo(c.client, c.bot, target, message)
}

func (c *ChatContext) ReplyMedia(input any, mode ...MediaMode) error {
	files, err := normalizeMediaInput(input)
	if err != nil {
		return err
	}
	var total int
	for _, f := range files {
		total += len(f.Data)
	}
	if total > 1<<20 {
		return c.client.SendMediaByChunk(c.Context(), c.Channel.ID, files, mode...)
	}
	return c.client.SendMedia(c.Context(), c.Channel.ID, files, mode...)
}

func normalizeMediaInput(input any) ([]MediaFile, error) {
	switch v := input.(type) {
	case []MediaFile:
		return v, nil
	case MediaFile:
		return []MediaFile{v}, nil
	case string:
		mf, err := PrepareMedia(v)
		if err != nil {
			return nil, err
		}
		return []MediaFile{mf}, nil
	case []string:
		files := make([]MediaFile, 0, len(v))
		for _, s := range v {
			mf, err := PrepareMedia(s)
			if err != nil {
				return nil, err
			}
			files = append(files, mf)
		}
		return files, nil
	case []byte:
		return []MediaFile{PrepareMediaBytes(v)}, nil
	default:
		return nil, fmt.Errorf("arisa: unsupported media input type %T", input)
	}
}

func (c *ChatContext) ReplyImage(source string, opts ...MediaOption) error {
	mf, err := PrepareMedia(source, opts...)
	if err != nil {
		return err
	}
	return c.ReplyMedia([]MediaFile{mf}, MediaSingle)
}

func (c *ChatContext) ReplyImageBytes(name string, data []byte) error {
	if name == "" {
		name = "image.png"
	}
	return c.ReplyMedia([]MediaFile{{Name: name, Data: data}}, MediaSingle)
}

func (c *ChatContext) HasSource() bool { return c.Raw.SourceID() != 0 }

func (c *ChatContext) GetSource() (*ChatContext, error) {
	srcID := c.Raw.SourceID()
	if srcID == 0 {
		return nil, nil
	}

	ev, err := c.client.GetMessage(c.Context(), c.Channel.ID, srcID)
	if err != nil {
		return nil, err
	}
	if ev == nil {
		return nil, nil
	}
	return newChatContext(c.Context(), c.client, c.bot, ev), nil
}

func (c *ChatContext) GetReadMembers(messageID ...int64) ([]*User, error) {
	return c.membersByWatermark(true, messageID...)
}

func (c *ChatContext) GetUnreadMembers(messageID ...int64) ([]*User, error) {
	return c.membersByWatermark(false, messageID...)
}

func (c *ChatContext) GetThreadChats(threadID ...int64) ([]*ChatContext, error) {
	tid := c.ThreadID
	if len(threadID) > 0 && threadID[0] > 0 {
		tid = threadID[0]
	} else if tid == 0 {
		tid = c.ID
	}
	if tid == 0 {
		return nil, nil
	}
	rows, err := c.client.RawQuery(c.Context(),
		"SELECT id FROM chat_logs WHERE chat_id = ? AND thread_id = ? ORDER BY _id ASC",
		c.Channel.ID, tid,
	)
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	ids := make([]int64, 0, len(rows))
	for _, r := range rows {
		if id := anyToInt64(r["id"]); id != 0 {
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 {
		return nil, nil
	}
	msgs, err := c.client.GetMessages(c.Context(), c.Channel.ID, ids)
	if err != nil {
		return nil, err
	}
	out := make([]*ChatContext, 0, len(msgs))
	for _, m := range msgs {
		out = append(out, newChatContext(c.Context(), c.client, c.bot, m))
	}
	return out, nil
}

func anyToInt64(v any) int64 {
	switch n := v.(type) {
	case int64:
		return n
	case int:
		return int64(n)
	case int32:
		return int64(n)
	case uint64:
		return int64(n)
	case float64:
		return int64(n)
	case json.Number:
		if i, err := n.Int64(); err == nil {
			return i
		}
		if f, err := n.Float64(); err == nil {
			return int64(f)
		}
		return 0
	case string:
		s := strings.TrimSpace(n)
		if s == "" || s == "<nil>" || s == "null" {
			return 0
		}
		id, err := strconv.ParseInt(s, 10, 64)
		if err != nil {
			return 0
		}
		return id
	default:
		return 0
	}
}

func (c *ChatContext) membersByWatermark(wantRead bool, messageID ...int64) ([]*User, error) {
	targetID := c.ID
	if len(messageID) > 0 && messageID[0] > 0 {
		targetID = messageID[0]
	} else if c.Raw != nil && c.Raw.SourceID() != 0 {
		targetID = c.Raw.SourceID()
	}

	rows, err := c.client.RawQuery(c.Context(),
		"SELECT active_member_ids, watermarks FROM chat_rooms WHERE id = ?",
		c.Channel.ID,
	)
	if err != nil || len(rows) == 0 {
		return nil, err
	}

	memberIDs := parseJSONInt64Array(rows[0]["active_member_ids"])
	watermarks := parseJSONInt64Array(rows[0]["watermarks"])

	var matched []int64
	for i, mid := range memberIDs {
		var wm int64
		if i < len(watermarks) {
			wm = watermarks[i]
		}
		isRead := wm >= targetID
		if isRead == wantRead {
			matched = append(matched, mid)
		}
	}
	if len(matched) == 0 {
		return nil, nil
	}
	return c.client.GetUsers(c.Context(), c.Channel.ID, matched)
}

func parseJSONInt64Array(v any) []int64 {
	s, ok := v.(string)
	if !ok || s == "" {
		return nil
	}
	var arr []int64
	if err := json.Unmarshal([]byte(s), &arr); err != nil {
		return nil
	}
	return arr
}

func (c *ChatContext) GetPrevChat(count ...int) (*ChatContext, error) {
	n := 1
	if len(count) > 0 && count[0] > 0 {
		n = count[0]
	}
	rows, err := c.client.RawQuery(c.Context(),
		"SELECT id FROM chat_logs WHERE chat_id = ? AND id < ? ORDER BY id DESC LIMIT 1 OFFSET ?",
		c.Channel.ID, c.ID, n-1,
	)
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	id, ok := parseRowID(rows[0]["id"])
	if !ok {
		return nil, nil
	}
	ev, err := c.client.GetMessage(c.Context(), c.Channel.ID, id)
	if err != nil || ev == nil {
		return nil, err
	}
	return newChatContext(c.Context(), c.client, c.bot, ev), nil
}

func (c *ChatContext) GetNextChat(count ...int) (*ChatContext, error) {
	n := 1
	if len(count) > 0 && count[0] > 0 {
		n = count[0]
	}
	rows, err := c.client.RawQuery(c.Context(),
		"SELECT id FROM chat_logs WHERE chat_id = ? AND id > ? ORDER BY id ASC LIMIT 1 OFFSET ?",
		c.Channel.ID, c.ID, n-1,
	)
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	id, ok := parseRowID(rows[0]["id"])
	if !ok {
		return nil, nil
	}
	ev, err := c.client.GetMessage(c.Context(), c.Channel.ID, id)
	if err != nil || ev == nil {
		return nil, err
	}
	return newChatContext(c.Context(), c.client, c.bot, ev), nil
}

func parseRowID(v any) (int64, bool) {
	switch x := v.(type) {
	case json.Number:
		id, err := x.Int64()
		return id, err == nil
	case float64:
		return int64(x), true
	case int64:
		return x, true
	case string:
		var id int64
		_, err := fmt.Sscan(x, &id)
		return id, err == nil
	default:
		return 0, false
	}
}

func (c *ChatContext) IsNormal() bool     { return c.Type == 1 }
func (c *ChatContext) IsPhoto() bool      { return c.Type == 2 }
func (c *ChatContext) IsVideo() bool      { return c.Type == 3 }
func (c *ChatContext) IsAudio() bool      { return c.Type == 5 }
func (c *ChatContext) IsFile() bool       { return c.Type == 18 }
func (c *ChatContext) IsReply() bool      { return c.Type == 26 }
func (c *ChatContext) IsMultiPhoto() bool { return c.Type == 27 }
func (c *ChatContext) IsEmoticon() bool   { return c.Type == 12 || c.Type == 20 || c.Type == 25 }

func (c *ChatContext) String() string {
	return fmt.Sprintf("%s/%s: %s", c.Channel.Name, c.User.Name, c.Text)
}
