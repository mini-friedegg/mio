package arisa

import (
	"context"
	"encoding/json"
	"fmt"
	"time"
)

func (ch *Channel) callCtx() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), 15*time.Second)
}

func (ch *Channel) requireClient() (*Client, error) {
	if ch == nil {
		return nil, fmt.Errorf("arisa: channel is nil")
	}
	if ch.lookupErr != nil {
		return nil, ch.lookupErr
	}
	if ch.client == nil {
		return nil, fmt.Errorf("arisa: channel is not bound to a client")
	}
	return ch.client, nil
}

func (ch *Channel) Err() error {
	if ch == nil {
		return fmt.Errorf("arisa: channel is nil")
	}
	return ch.lookupErr
}

// IsDirectChat reports a 1:1 chat.
func (ch *Channel) IsDirectChat() bool {
	return ch != nil && ch.Type == "DirectChat"
}

// IsMultiChat reports a normal group chat.
func (ch *Channel) IsMultiChat() bool {
	return ch != nil && ch.Type == "MultiChat"
}

// IsOpenChat reports an OpenChat room, either OpenMultiChat ("OM") or
// OpenDirectChat ("OD").
func (ch *Channel) IsOpenChat() bool {
	return ch.IsOpenMultiChat() || ch.IsOpenDirectChat()
}

// IsOpenMultiChat reports a group OpenChat room ("OM").
func (ch *Channel) IsOpenMultiChat() bool {
	return ch != nil && ch.Type == "OM"
}

// IsOpenDirectChat reports a 1:1 OpenChat room ("OD").
func (ch *Channel) IsOpenDirectChat() bool {
	return ch != nil && ch.Type == "OD"
}

// IsTeamChat reports a team chat. KakaoTalk stores it as "TeamChat" (some
// builds/dumps shorten it to "TM").
func (ch *Channel) IsTeamChat() bool {
	if ch == nil {
		return false
	}
	return ch.Type == "TeamChat" || ch.Type == "TM"
}

// IsGroupChat reports a room with several members: a normal group chat or a
// team chat.
func (ch *Channel) IsGroupChat() bool {
	return ch.IsMultiChat() || ch.IsTeamChat()
}

// Reply sends a message to the channel. Besides the plain form it accepts a
// destination, the same way ChatContext.Reply does:
//
//	ch.Reply("안녕")
//	ch.Reply("안녕", threadID)
//	ch.Reply(chatID, "안녕")
//	ch.Reply("방이름", "안녕")
func (ch *Channel) Reply(first any, rest ...any) error {
	if ch == nil {
		return fmt.Errorf("arisa: channel is nil")
	}
	c, err := ch.requireClient()
	if err != nil {
		return err
	}
	ctx, cancel := ch.callCtx()
	defer cancel()
	return replyToDefault(ctx, c, ch.bot, ch.ID, 0, first, rest...)
}

// ReplyTo sends message to another channel identified by target, which may be
// a room name (string) or a chat id (int64, int, int32, uint64).
func (ch *Channel) ReplyTo(target any, message any) error {
	if ch == nil {
		return fmt.Errorf("arisa: channel is nil")
	}
	return replyTo(ch.client, ch.bot, target, message)
}

func (ch *Channel) GetChannel(target any) *Channel {
	if ch == nil {
		return &Channel{lookupErr: fmt.Errorf("arisa: channel is nil")}
	}
	return resolveChannel(ch.client, ch.bot, target)
}

func (ch *Channel) GetChannels(target any) []*Channel {
	if ch == nil {
		return []*Channel{{lookupErr: fmt.Errorf("arisa: channel is nil")}}
	}
	return resolveChannels(ch.client, ch.bot, target)
}

func (ch *Channel) Send(message string, threadID ...int64) error {
	c, err := ch.requireClient()
	if err != nil {
		return err
	}
	ctx, cancel := ch.callCtx()
	defer cancel()
	return c.Reply(ctx, ch.ID, message, threadID...)
}

func (ch *Channel) SendMedia(input any, mode ...MediaMode) error {
	c, err := ch.requireClient()
	if err != nil {
		return err
	}
	files, err := normalizeMediaInput(input)
	if err != nil {
		return err
	}
	ctx, cancel := ch.callCtx()
	defer cancel()
	var total int
	for _, f := range files {
		total += len(f.Data)
	}
	if total > 1<<20 {
		return c.SendMediaByChunk(ctx, ch.ID, files, mode...)
	}
	return c.SendMedia(ctx, ch.ID, files, mode...)
}

func (ch *Channel) SendImage(source string, opts ...MediaOption) error {
	mf, err := PrepareMedia(source, opts...)
	if err != nil {
		return err
	}
	return ch.SendMedia([]MediaFile{mf}, MediaSingle)
}

func (ch *Channel) MarkAsRead() error {
	c, err := ch.requireClient()
	if err != nil {
		return err
	}
	ctx, cancel := ch.callCtx()
	defer cancel()
	return c.MarkRead(ctx, ch.ID)
}

func (ch *Channel) Enter() error {
	c, err := ch.requireClient()
	if err != nil {
		return err
	}
	ctx, cancel := ch.callCtx()
	defer cancel()
	return c.EnterChannel(ctx, ch.ID)
}

func (ch *Channel) GetInfo() (*Channel, error) {
	c, err := ch.requireClient()
	if err != nil {
		return nil, err
	}
	ctx, cancel := ch.callCtx()
	defer cancel()
	info, err := c.GetChannel(ctx, ch.ID)
	if err != nil {
		return nil, err
	}
	if info != nil {
		info.client = c
		info.bot = ch.bot
	}
	return info, nil
}

func (ch *Channel) GetMembers() (*ChannelMembers, error) {
	c, err := ch.requireClient()
	if err != nil {
		return nil, err
	}
	ctx, cancel := ch.callCtx()
	defer cancel()
	return c.GetChannelMembers(ctx, ch.ID)
}

func (ch *Channel) GetMemberIDs() ([]int64, error) {
	m, err := ch.GetMembers()
	if err != nil {
		return nil, err
	}
	return m.ActiveMemberIDs, nil
}

func (ch *Channel) GetUser(userID int64) (*User, error) {
	c, err := ch.requireClient()
	if err != nil {
		return nil, err
	}
	ctx, cancel := ch.callCtx()
	defer cancel()
	return c.GetUser(ctx, ch.ID, userID)
}

func (ch *Channel) GetBot() (*User, error) {
	c, err := ch.requireClient()
	if err != nil {
		return nil, err
	}
	ctx, cancel := ch.callCtx()
	defer cancel()
	return c.GetBot(ctx, ch.ID)
}

func (ch *Channel) GetAot() (*Aot, error) {
	c, err := ch.requireClient()
	if err != nil {
		return nil, err
	}
	ctx, cancel := ch.callCtx()
	defer cancel()
	return c.GetAot(ctx)
}

func (ch *Channel) GetMessage(id int64) (*ChatContext, error) {
	c, err := ch.requireClient()
	if err != nil {
		return nil, err
	}
	ctx, cancel := ch.callCtx()
	defer cancel()
	m, err := c.GetMessage(ctx, ch.ID, id)
	if err != nil || m == nil {
		return nil, err
	}
	return newChatContext(context.Background(), c, ch.bot, m), nil
}

func (ch *Channel) GetRecentChats(count ...int) ([]*ChatContext, error) {
	c, err := ch.requireClient()
	if err != nil {
		return nil, err
	}
	n := 1
	if len(count) > 0 && count[0] > 0 {
		n = count[0]
	}
	ctx, cancel := ch.callCtx()
	defer cancel()
	rows, err := c.RawQuery(ctx,
		fmt.Sprintf("SELECT id FROM chat_logs WHERE chat_id = ? ORDER BY _id DESC LIMIT %d", n),
		ch.ID,
	)
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	ids := make([]int64, 0, len(rows))
	for i := len(rows) - 1; i >= 0; i-- {
		if id := anyToInt64(rows[i]["id"]); id != 0 {
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 {
		return nil, nil
	}
	msgs, err := c.GetMessages(ctx, ch.ID, ids)
	if err != nil {
		return nil, err
	}
	out := make([]*ChatContext, 0, len(msgs))
	for _, m := range msgs {
		out = append(out, newChatContext(context.Background(), c, ch.bot, m))
	}
	return out, nil
}

func (ch *Channel) GetReadMembers(messageID int64) ([]*User, error) {
	return ch.membersByWatermark(true, messageID)
}

func (ch *Channel) GetUnreadMembers(messageID int64) ([]*User, error) {
	return ch.membersByWatermark(false, messageID)
}

func (ch *Channel) membersByWatermark(wantRead bool, messageID int64) ([]*User, error) {
	c, err := ch.requireClient()
	if err != nil {
		return nil, err
	}
	ctx, cancel := ch.callCtx()
	defer cancel()
	rows, err := c.RawQuery(ctx,
		"SELECT active_member_ids, watermarks FROM chat_rooms WHERE id = ?",
		ch.ID,
	)
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	var memberIDs, watermarks []int64
	if s, ok := rows[0]["active_member_ids"].(string); ok && s != "" {
		_ = json.Unmarshal([]byte(s), &memberIDs)
	}
	if s, ok := rows[0]["watermarks"].(string); ok && s != "" {
		_ = json.Unmarshal([]byte(s), &watermarks)
	}
	var matched []int64
	for i, mid := range memberIDs {
		var wm int64
		if i < len(watermarks) {
			wm = watermarks[i]
		}
		if (wm >= messageID) == wantRead {
			matched = append(matched, mid)
		}
	}
	if len(matched) == 0 {
		return nil, nil
	}
	return c.GetUsers(ctx, ch.ID, matched)
}

func (ch *Channel) GetChatLog(sinceID int64, limit ...int) ([]*ChatContext, error) {
	c, err := ch.requireClient()
	if err != nil {
		return nil, err
	}
	lim := 200
	if len(limit) > 0 && limit[0] > 0 {
		lim = limit[0]
	}
	ctx, cancel := ch.callCtx()
	defer cancel()
	rows, err := c.RawQuery(ctx,
		fmt.Sprintf("SELECT id FROM chat_logs WHERE chat_id = ? AND id > ? ORDER BY _id ASC LIMIT %d", lim),
		ch.ID, sinceID,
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
	msgs, err := c.GetMessages(ctx, ch.ID, ids)
	if err != nil {
		return nil, err
	}
	out := make([]*ChatContext, 0, len(msgs))
	for _, m := range msgs {
		out = append(out, newChatContext(context.Background(), c, ch.bot, m))
	}
	return out, nil
}

func (ch *Channel) GetThreadChats(threadID int64) ([]*ChatContext, error) {
	c, err := ch.requireClient()
	if err != nil {
		return nil, err
	}
	if threadID == 0 {
		return nil, nil
	}
	ctx, cancel := ch.callCtx()
	defer cancel()
	rows, err := c.RawQuery(ctx,
		"SELECT id FROM chat_logs WHERE chat_id = ? AND thread_id = ? ORDER BY _id ASC",
		ch.ID, threadID,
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
	msgs, err := c.GetMessages(ctx, ch.ID, ids)
	if err != nil {
		return nil, err
	}
	out := make([]*ChatContext, 0, len(msgs))
	for _, m := range msgs {
		out = append(out, newChatContext(context.Background(), c, ch.bot, m))
	}
	return out, nil
}
