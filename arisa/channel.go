package arisa

import (
	"context"
	"fmt"
	"slices"
	"time"
)

const channelCallTimeout = 15 * time.Second

func (ch *Channel) callCtx() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), channelCallTimeout)
}

func (ch *Channel) requireClient() (*Client, error) {
	if ch == nil {
		return nil, errNilChannel
	}
	if ch.lookupErr != nil {
		return nil, ch.lookupErr
	}
	if ch.client == nil {
		return nil, errChannelNoClient
	}
	return ch.client, nil
}

func (ch *Channel) call(fn func(context.Context, *Client) error) error {
	c, err := ch.requireClient()
	if err != nil {
		return err
	}
	ctx, cancel := ch.callCtx()
	defer cancel()
	return fn(ctx, c)
}

func callChannel[T any](ch *Channel, fn func(context.Context, *Client) (T, error)) (T, error) {
	var zero T
	c, err := ch.requireClient()
	if err != nil {
		return zero, err
	}
	ctx, cancel := ch.callCtx()
	defer cancel()
	return fn(ctx, c)
}

func (ch *Channel) Err() error {
	if ch == nil {
		return errNilChannel
	}
	return ch.lookupErr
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

func (ch *Channel) Reply(first any, rest ...any) error {
	if ch == nil {
		return errNilChannel
	}
	c, err := ch.requireClient()
	if err != nil {
		return err
	}
	ctx, cancel := ch.callCtx()
	defer cancel()
	return replyToDefault(ctx, c, ch.bot, ch.ID, 0, first, rest...)
}

func (ch *Channel) ReplyTo(target any, message any) error {
	if ch == nil {
		return errNilChannel
	}
	return replyTo(ch.client, ch.bot, target, message)
}

func (ch *Channel) GetChannel(target any) *Channel {
	if ch == nil {
		return &Channel{lookupErr: errNilChannel}
	}
	return resolveChannel(ch.client, ch.bot, target)
}

func (ch *Channel) GetChannels(target any) []*Channel {
	if ch == nil {
		return []*Channel{{lookupErr: errNilChannel}}
	}
	return resolveChannels(ch.client, ch.bot, target)
}

func (ch *Channel) Send(message string, threadID ...int64) error {
	return ch.call(func(ctx context.Context, c *Client) error {
		return c.Reply(ctx, ch.ID, message, threadID...)
	})
}

func (ch *Channel) SendMedia(input any, mode ...MediaMode) error {
	files, err := normalizeMediaInput(input)
	if err != nil {
		return err
	}
	return ch.call(func(ctx context.Context, c *Client) error {
		return sendMediaFiles(ctx, c, ch.ID, files, mode...)
	})
}

func (ch *Channel) SendImage(source string, opts ...MediaOption) error {
	mf, err := PrepareMedia(source, opts...)
	if err != nil {
		return err
	}
	return ch.SendMedia([]MediaFile{mf}, MediaSingle)
}

func (ch *Channel) MarkAsRead() error {
	return ch.call(func(ctx context.Context, c *Client) error {
		return c.MarkRead(ctx, ch.ID)
	})
}

func (ch *Channel) Enter() error {
	return ch.call(func(ctx context.Context, c *Client) error {
		return c.EnterChannel(ctx, ch.ID)
	})
}

func (ch *Channel) GetInfo() (*Channel, error) {
	info, err := callChannel(ch, func(ctx context.Context, c *Client) (*Channel, error) {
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
	return callChannel(ch, func(ctx context.Context, c *Client) (*ChannelMembers, error) {
		return c.GetChannelMembers(ctx, ch.ID)
	})
}

func (ch *Channel) GetMemberIDs() ([]int64, error) {
	m, err := ch.GetMembers()
	if err != nil {
		return nil, err
	}
	return m.ActiveMemberIDs, nil
}

func (ch *Channel) GetUser(userID int64) (*User, error) {
	return callChannel(ch, func(ctx context.Context, c *Client) (*User, error) {
		return c.GetUser(ctx, ch.ID, userID)
	})
}

func (ch *Channel) GetBot() (*User, error) {
	return callChannel(ch, func(ctx context.Context, c *Client) (*User, error) {
		return c.GetBot(ctx, ch.ID)
	})
}

func (ch *Channel) GetAot() (*Aot, error) {
	return callChannel(ch, func(ctx context.Context, c *Client) (*Aot, error) {
		return c.GetAot(ctx)
	})
}

func (ch *Channel) GetMessage(id int64) (*ChatContext, error) {
	m, err := callChannel(ch, func(ctx context.Context, c *Client) (*MessageEvent, error) {
		return c.GetMessage(ctx, ch.ID, id)
	})
	if err != nil || m == nil {
		return nil, err
	}
	return newChatContext(context.Background(), ch.client, ch.bot, m), nil
}

func (ch *Channel) GetRecentChats(count ...int) ([]*ChatContext, error) {
	n := 1
	if len(count) > 0 && count[0] > 0 {
		n = count[0]
	}
	return callChannel(ch, func(ctx context.Context, c *Client) ([]*ChatContext, error) {
		ids, err := queryIDs(ctx, c, fmt.Sprintf("SELECT id FROM chat_logs WHERE chat_id = ? ORDER BY _id DESC LIMIT %d", n), ch.ID)
		if err != nil || len(ids) == 0 {
			return nil, err
		}
		slices.Reverse(ids)
		return chatsByIDs(ctx, c, ch.bot, ch.ID, ids)
	})
}

func (ch *Channel) GetChatLog(sinceID int64, limit ...int) ([]*ChatContext, error) {
	lim := 200
	if len(limit) > 0 && limit[0] > 0 {
		lim = limit[0]
	}
	return callChannel(ch, func(ctx context.Context, c *Client) ([]*ChatContext, error) {
		ids, err := queryIDs(ctx, c, fmt.Sprintf("SELECT id FROM chat_logs WHERE chat_id = ? AND id > ? ORDER BY _id ASC LIMIT %d", lim), ch.ID, sinceID)
		if err != nil || len(ids) == 0 {
			return nil, err
		}
		return chatsByIDs(ctx, c, ch.bot, ch.ID, ids)
	})
}

func (ch *Channel) GetThreadChats(threadID int64) ([]*ChatContext, error) {
	if threadID == 0 {
		return nil, nil
	}
	return callChannel(ch, func(ctx context.Context, c *Client) ([]*ChatContext, error) {
		ids, err := queryIDs(ctx, c, "SELECT id FROM chat_logs WHERE chat_id = ? AND thread_id = ? ORDER BY _id ASC", ch.ID, threadID)
		if err != nil || len(ids) == 0 {
			return nil, err
		}
		return chatsByIDs(ctx, c, ch.bot, ch.ID, ids)
	})
}

func (ch *Channel) GetReadMembers(messageID int64) ([]*User, error) {
	return ch.membersByWatermark(true, messageID)
}

func (ch *Channel) GetUnreadMembers(messageID int64) ([]*User, error) {
	return ch.membersByWatermark(false, messageID)
}

func (ch *Channel) membersByWatermark(wantRead bool, messageID int64) ([]*User, error) {
	return callChannel(ch, func(ctx context.Context, c *Client) ([]*User, error) {
		return watermarkMembers(ctx, c, ch.ID, messageID, wantRead)
	})
}
