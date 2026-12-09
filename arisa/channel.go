package arisa

import (
	"context"
	"fmt"
	"slices"
	"time"
)

const channelCallTimeout = 15 * time.Second

func (c *Client) channelCallTimeout() time.Duration {
	if c != nil && c.cfg.callTimeoutSet {
		return c.cfg.callTimeout
	}
	return channelCallTimeout
}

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
	ctx, cancel := withTimeout(ctx, c.channelCallTimeout())
	defer cancel()
	return fn(ctx, c)
}

func callChannel[T any](ctx context.Context, ch *Channel, fn func(context.Context, *Client) (T, error)) (T, error) {
	var zero T
	c, err := ch.requireClient()
	if err != nil {
		return zero, err
	}
	ctx, cancel := withTimeout(ctx, c.channelCallTimeout())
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

func (ch *Channel) Send(text string, opts ...SendOption) error {
	if _, err := ch.requireClient(); err != nil {
		return err
	}
	cfg := newSendConfig(opts)
	ctx := cfg.context(nil)
	channelID, err := cfg.channel(ctx, ch.client, ch.bot, ch.ID)
	if err != nil {
		return err
	}
	return ch.call(ctx, func(ctx context.Context, c *Client) error {
		return replyToChannel(ctx, c, channelID, text, cfg.threadID(0))
	})
}

func (ch *Channel) SendMedia[M MediaInput](input M, opts ...SendOption) error {
	if _, err := ch.requireClient(); err != nil {
		return err
	}
	cfg := newSendConfig(opts)
	ctx := cfg.context(nil)
	channelID, err := cfg.channel(ctx, ch.client, ch.bot, ch.ID)
	if err != nil {
		return err
	}
	files, err := normalizeMedia(ctx, input)
	if err != nil {
		return err
	}
	return ch.call(ctx, func(ctx context.Context, c *Client) error {
		return sendMediaFiles(ctx, c, channelID, files, cfg.modes()...)
	})
}

func (ch *Channel) SendImage(source string, opts ...MediaOption) error {
	mf, err := prepareMedia(nil, source, opts...)
	if err != nil {
		return err
	}
	return ch.SendMedia([]MediaFile{mf}, WithMediaMode(MediaSingle))
}

func (ch *Channel) MarkAsRead(opts ...CallOption) error {
	cfg := newCallConfig(opts)
	return ch.call(cfg.context(nil), func(ctx context.Context, c *Client) error {
		return c.MarkRead(ctx, ch.ID)
	})
}

func (ch *Channel) Enter(opts ...CallOption) error {
	cfg := newCallConfig(opts)
	return ch.call(cfg.context(nil), func(ctx context.Context, c *Client) error {
		return c.EnterChannel(ctx, ch.ID)
	})
}

func (ch *Channel) GetInfo(opts ...CallOption) (*Channel, error) {
	cfg := newCallConfig(opts)
	info, err := callChannel(cfg.context(nil), ch, func(ctx context.Context, c *Client) (*Channel, error) {
		return c.GetChannel(ctx, ch.ID)
	})
	if err != nil || info == nil {
		return info, err
	}
	info.client = ch.client
	info.bot = ch.bot
	return info, nil
}

func (ch *Channel) GetMembers(opts ...CallOption) (*ChannelMembers, error) {
	cfg := newCallConfig(opts)
	return callChannel(cfg.context(nil), ch, func(ctx context.Context, c *Client) (*ChannelMembers, error) {
		return c.GetChannelMembers(ctx, ch.ID)
	})
}

func (ch *Channel) GetMemberIDs(opts ...CallOption) ([]int64, error) {
	m, err := ch.GetMembers(opts...)
	if err != nil {
		return nil, err
	}
	return m.ActiveMemberIDs, nil
}

func (ch *Channel) GetUser(userID int64, opts ...CallOption) (*User, error) {
	cfg := newCallConfig(opts)
	return callChannel(cfg.context(nil), ch, func(ctx context.Context, c *Client) (*User, error) {
		return c.GetUser(ctx, ch.ID, userID)
	})
}

func (ch *Channel) GetBot(opts ...CallOption) (*User, error) {
	cfg := newCallConfig(opts)
	return callChannel(cfg.context(nil), ch, func(ctx context.Context, c *Client) (*User, error) {
		return c.GetBot(ctx, ch.ID)
	})
}

func (ch *Channel) GetMessage(id int64, opts ...CallOption) (*ChatContext, error) {
	cfg := newCallConfig(opts)
	ctx := cfg.context(nil)
	m, err := callChannel(ctx, ch, func(ctx context.Context, c *Client) (*MessageEvent, error) {
		return c.GetMessage(ctx, ch.ID, id)
	})
	if err != nil || m == nil {
		return nil, err
	}
	return newChatContext(ctx, ch.client, ch.bot, m), nil
}

func (ch *Channel) GetRecentChats(opts ...CallOption) ([]*ChatContext, error) {
	cfg := newCallConfig(opts)
	return callChannel(cfg.context(nil), ch, func(ctx context.Context, c *Client) ([]*ChatContext, error) {
		ids, err := queryIDs(ctx, c, fmt.Sprintf("SELECT id FROM chat_logs WHERE chat_id = ? ORDER BY _id DESC LIMIT %d", cfg.chatCount(1)), ch.ID)
		if err != nil || len(ids) == 0 {
			return nil, err
		}
		slices.Reverse(ids)
		return chatsByIDs(ctx, c, ch.bot, ch.ID, ids)
	})
}

func (ch *Channel) GetChatLog(sinceID int64, opts ...CallOption) ([]*ChatContext, error) {
	cfg := newCallConfig(opts)
	return callChannel(cfg.context(nil), ch, func(ctx context.Context, c *Client) ([]*ChatContext, error) {
		ids, err := queryIDs(ctx, c, fmt.Sprintf("SELECT id FROM chat_logs WHERE chat_id = ? AND id > ? ORDER BY _id ASC LIMIT %d", cfg.chatLimit(200)), ch.ID, sinceID)
		if err != nil || len(ids) == 0 {
			return nil, err
		}
		return chatsByIDs(ctx, c, ch.bot, ch.ID, ids)
	})
}

func (ch *Channel) GetThreadChats(threadID int64, opts ...CallOption) ([]*ChatContext, error) {
	if threadID == 0 {
		return nil, nil
	}
	cfg := newCallConfig(opts)
	return callChannel(cfg.context(nil), ch, func(ctx context.Context, c *Client) ([]*ChatContext, error) {
		ids, err := queryIDs(ctx, c, "SELECT id FROM chat_logs WHERE chat_id = ? AND thread_id = ? ORDER BY _id ASC", ch.ID, threadID)
		if err != nil || len(ids) == 0 {
			return nil, err
		}
		return chatsByIDs(ctx, c, ch.bot, ch.ID, ids)
	})
}

func (ch *Channel) GetReadMembers(messageID int64, opts ...CallOption) ([]*User, error) {
	cfg := newCallConfig(opts)
	return ch.membersByWatermark(cfg.context(nil), true, messageID)
}

func (ch *Channel) GetUnreadMembers(messageID int64, opts ...CallOption) ([]*User, error) {
	cfg := newCallConfig(opts)
	return ch.membersByWatermark(cfg.context(nil), false, messageID)
}

func (ch *Channel) membersByWatermark(ctx context.Context, wantRead bool, messageID int64) ([]*User, error) {
	return callChannel(ctx, ch, func(ctx context.Context, c *Client) ([]*User, error) {
		return watermarkMembers(ctx, c, ch.ID, messageID, wantRead)
	})
}
