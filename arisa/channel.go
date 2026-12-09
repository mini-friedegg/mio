package arisa

import (
	"context"
	"fmt"
	"slices"
	"time"
)

const channelCallTimeout = 15 * time.Second

func (ch *Channel) requireClient() (*Client, error) {
	if ch == nil {
		return nil, ErrNilChannel
	}
	if ch.client == nil {
		return nil, ErrChannelNoClient
	}
	if !ch.client.ready() {
		return nil, ErrNoClient
	}
	return ch.client, nil
}

func (ch *Channel) call(ctx context.Context, fn func(context.Context, *Client) error) error {
	c, err := ch.requireClient()
	if err != nil {
		return err
	}
	ctx, cancel := withTimeout(ctx, channelCallTimeout)
	defer cancel()
	return fn(ctx, c)
}

func callChannel[T any](ctx context.Context, ch *Channel, fn func(context.Context, *Client) (T, error)) (T, error) {
	var zero T
	c, err := ch.requireClient()
	if err != nil {
		return zero, err
	}
	ctx, cancel := withTimeout(ctx, channelCallTimeout)
	defer cancel()
	return fn(ctx, c)
}

func (ch *Channel) IsDirectChat() bool { return ch != nil && ch.Type == "DirectChat" }

func (ch *Channel) IsMultiChat() bool { return ch != nil && ch.Type == "MultiChat" }

func (ch *Channel) IsOpenChat() bool {
	return ch.IsOpenMultiChat() || ch.IsOpenDirectChat()
}

func (ch *Channel) IsOpenMultiChat() bool { return ch != nil && ch.Type == "OM" }

func (ch *Channel) IsOpenDirectChat() bool { return ch != nil && ch.Type == "OD" }

func (ch *Channel) IsTeamChat() bool {
	return ch != nil && (ch.Type == "TeamChat" || ch.Type == "TM")
}

func (ch *Channel) IsGroupChat() bool { return ch.IsMultiChat() || ch.IsTeamChat() }

func (ch *Channel) Reply(text string, threadID ...int64) error {
	return ch.ReplyContext(context.Background(), text, threadID...)
}

func (ch *Channel) ReplyContext(ctx context.Context, text string, threadID ...int64) error {
	c, err := ch.requireClient()
	if err != nil {
		return err
	}
	return replyToChannel(ctx, c, ch.ID, text, firstThreadID(threadID))
}

func (ch *Channel) ReplyTo[T Target](target T, text string, threadID ...int64) error {
	return ch.ReplyToContext(context.Background(), target, text, threadID...)
}

func (ch *Channel) ReplyToContext[T Target](ctx context.Context, target T, text string, threadID ...int64) error {
	if _, err := ch.requireClient(); err != nil {
		return err
	}
	return replyToTarget(ctx, ch.client, ch.bot, target, text, firstThreadID(threadID))
}

func (ch *Channel) Send(message string, threadID ...int64) error {
	return ch.SendContext(context.Background(), message, threadID...)
}

func (ch *Channel) SendContext(ctx context.Context, message string, threadID ...int64) error {
	return ch.call(ctx, func(ctx context.Context, c *Client) error {
		return c.Reply(ctx, ch.ID, message, threadID...)
	})
}

func (ch *Channel) SendMedia[M MediaInput](input M, mode ...MediaMode) error {
	return ch.SendMediaContext(context.Background(), input, mode...)
}

func (ch *Channel) SendMediaContext[M MediaInput](ctx context.Context, input M, mode ...MediaMode) error {
	files, err := normalizeMedia(ctx, input)
	if err != nil {
		return err
	}
	return ch.call(ctx, func(ctx context.Context, c *Client) error {
		return sendMediaFiles(ctx, c, ch.ID, files, mode...)
	})
}

func (ch *Channel) SendImage(source string, opts ...MediaOption) error {
	return ch.SendImageContext(context.Background(), source, opts...)
}

func (ch *Channel) SendImageContext(ctx context.Context, source string, opts ...MediaOption) error {
	mf, err := PrepareMediaContext(ctx, source, opts...)
	if err != nil {
		return err
	}
	return ch.SendMediaContext(ctx, []MediaFile{mf}, MediaSingle)
}

func (ch *Channel) MarkAsRead() error {
	return ch.MarkAsReadContext(context.Background())
}

func (ch *Channel) MarkAsReadContext(ctx context.Context) error {
	return ch.call(ctx, func(ctx context.Context, c *Client) error {
		return c.MarkRead(ctx, ch.ID)
	})
}

func (ch *Channel) Enter() error {
	return ch.EnterContext(context.Background())
}

func (ch *Channel) EnterContext(ctx context.Context) error {
	return ch.call(ctx, func(ctx context.Context, c *Client) error {
		return c.EnterChannel(ctx, ch.ID)
	})
}

func (ch *Channel) GetInfo() (*Channel, error) {
	return ch.GetInfoContext(context.Background())
}

func (ch *Channel) GetInfoContext(ctx context.Context) (*Channel, error) {
	info, err := callChannel(ctx, ch, func(ctx context.Context, c *Client) (*Channel, error) {
		return c.GetChannel(ctx, ch.ID)
	})
	if err != nil || info == nil {
		return info, err
	}
	info.client = ch.client
	info.bot = ch.bot
	return info, nil
}

func (ch *Channel) GetMembers() (*ChannelMembers, error) {
	return ch.GetMembersContext(context.Background())
}

func (ch *Channel) GetMembersContext(ctx context.Context) (*ChannelMembers, error) {
	return callChannel(ctx, ch, func(ctx context.Context, c *Client) (*ChannelMembers, error) {
		return c.GetChannelMembers(ctx, ch.ID)
	})
}

func (ch *Channel) GetMemberIDs() ([]int64, error) {
	return ch.GetMemberIDsContext(context.Background())
}

func (ch *Channel) GetMemberIDsContext(ctx context.Context) ([]int64, error) {
	m, err := ch.GetMembersContext(ctx)
	if err != nil {
		return nil, err
	}
	return m.ActiveMemberIDs, nil
}

func (ch *Channel) GetUser(userID int64) (*User, error) {
	return ch.GetUserContext(context.Background(), userID)
}

func (ch *Channel) GetUserContext(ctx context.Context, userID int64) (*User, error) {
	return callChannel(ctx, ch, func(ctx context.Context, c *Client) (*User, error) {
		return c.GetUser(ctx, ch.ID, userID)
	})
}

func (ch *Channel) GetBot() (*User, error) {
	return ch.GetBotContext(context.Background())
}

func (ch *Channel) GetBotContext(ctx context.Context) (*User, error) {
	return callChannel(ctx, ch, func(ctx context.Context, c *Client) (*User, error) {
		return c.GetBot(ctx, ch.ID)
	})
}

func (ch *Channel) GetMessage(id int64) (*ChatContext, error) {
	return ch.GetMessageContext(context.Background(), id)
}

func (ch *Channel) GetMessageContext(ctx context.Context, id int64) (*ChatContext, error) {
	m, err := callChannel(ctx, ch, func(ctx context.Context, c *Client) (*MessageEvent, error) {
		return c.GetMessage(ctx, ch.ID, id)
	})
	if err != nil || m == nil {
		return nil, err
	}
	return newChatContext(ctx, ch.client, ch.bot, m), nil
}

func (ch *Channel) GetRecentChats(count ...int) ([]*ChatContext, error) {
	return ch.GetRecentChatsContext(context.Background(), count...)
}

func (ch *Channel) GetRecentChatsContext(ctx context.Context, count ...int) ([]*ChatContext, error) {
	n := 1
	if len(count) > 0 && count[0] > 0 {
		n = count[0]
	}
	return callChannel(ctx, ch, func(ctx context.Context, c *Client) ([]*ChatContext, error) {
		ids, err := queryIDs(ctx, c, fmt.Sprintf("SELECT id FROM chat_logs WHERE chat_id = ? ORDER BY _id DESC LIMIT %d", n), ch.ID)
		if err != nil || len(ids) == 0 {
			return nil, err
		}
		slices.Reverse(ids)
		return chatsByIDs(ctx, c, ch.bot, ch.ID, ids)
	})
}

func (ch *Channel) GetChatLog(sinceID int64, limit ...int) ([]*ChatContext, error) {
	return ch.GetChatLogContext(context.Background(), sinceID, limit...)
}

func (ch *Channel) GetChatLogContext(ctx context.Context, sinceID int64, limit ...int) ([]*ChatContext, error) {
	lim := 200
	if len(limit) > 0 && limit[0] > 0 {
		lim = limit[0]
	}
	return callChannel(ctx, ch, func(ctx context.Context, c *Client) ([]*ChatContext, error) {
		ids, err := queryIDs(ctx, c, fmt.Sprintf("SELECT id FROM chat_logs WHERE chat_id = ? AND id > ? ORDER BY _id ASC LIMIT %d", lim), ch.ID, sinceID)
		if err != nil || len(ids) == 0 {
			return nil, err
		}
		return chatsByIDs(ctx, c, ch.bot, ch.ID, ids)
	})
}

func (ch *Channel) GetThreadChats(threadID int64) ([]*ChatContext, error) {
	return ch.GetThreadChatsContext(context.Background(), threadID)
}

func (ch *Channel) GetThreadChatsContext(ctx context.Context, threadID int64) ([]*ChatContext, error) {
	if threadID == 0 {
		return nil, nil
	}
	return callChannel(ctx, ch, func(ctx context.Context, c *Client) ([]*ChatContext, error) {
		ids, err := queryIDs(ctx, c, "SELECT id FROM chat_logs WHERE chat_id = ? AND thread_id = ? ORDER BY _id ASC", ch.ID, threadID)
		if err != nil || len(ids) == 0 {
			return nil, err
		}
		return chatsByIDs(ctx, c, ch.bot, ch.ID, ids)
	})
}

func (ch *Channel) GetReadMembers(messageID int64) ([]*User, error) {
	return ch.GetReadMembersContext(context.Background(), messageID)
}

func (ch *Channel) GetReadMembersContext(ctx context.Context, messageID int64) ([]*User, error) {
	return ch.membersByWatermark(ctx, true, messageID)
}

func (ch *Channel) GetUnreadMembers(messageID int64) ([]*User, error) {
	return ch.GetUnreadMembersContext(context.Background(), messageID)
}

func (ch *Channel) GetUnreadMembersContext(ctx context.Context, messageID int64) ([]*User, error) {
	return ch.membersByWatermark(ctx, false, messageID)
}

func (ch *Channel) membersByWatermark(ctx context.Context, wantRead bool, messageID int64) ([]*User, error) {
	return callChannel(ctx, ch, func(ctx context.Context, c *Client) ([]*User, error) {
		return watermarkMembers(ctx, c, ch.ID, messageID, wantRead)
	})
}
