package arisa

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"
)

const (
	channelCallTimeout = 15 * time.Second
	enterRoomAction    = "com.kakao.talk.intent.action.ENTER_CHAT_ROOM"
	enterRoomActivity  = "com.kakao.talk/.activity.SplashActivity"
)

func (c *Client) channelCallTimeout() time.Duration {
	if c != nil && c.cfg.callTimeoutSet {
		return c.cfg.callTimeout
	}
	return channelCallTimeout
}

func (ch *Channel) requireClient() (clientAPI, error) {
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

func (ch *Channel) call(ctx context.Context, fn func(context.Context, clientAPI) error) error {
	c, err := ch.requireClient()
	if err != nil {
		return err
	}
	ctx, cancel := withTimeout(ctx, c.channelCallTimeout())
	defer cancel()
	return fn(ctx, c)
}

func callChannel[T any](ctx context.Context, ch *Channel, fn func(context.Context, clientAPI) (T, error)) (T, error) {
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
	return ch != nil && (ch.Type == "TeamChat" || ch.Type == "TM" || ch.IsWarehouse)
}

func (ch *Channel) IsGroupChat() bool { return ch.IsMultiChat() || ch.IsTeamChat() }

func (ch *Channel) send(ctx context.Context, text string, opts ...SendOption) error {
	if _, err := ch.requireClient(); err != nil {
		return err
	}
	ctx = orBackground(ctx)
	cfg := newSendConfig(opts)
	channelID, err := cfg.channel(ctx, ch.client, ch.bot, ch.ID)
	if err != nil {
		return err
	}
	return ch.call(ctx, func(ctx context.Context, c clientAPI) error {
		return replyToChannel(ctx, c, channelID, text, cfg.threadID(0))
	})
}

func (ch *Channel) mediaClient() *http.Client {
	if ch == nil || ch.client == nil {
		return nil
	}
	return ch.client.webSession().mediaClient()
}

func (ch *Channel) sendMedia(ctx context.Context, files []MediaFile, mode MediaMode) error {
	return ch.call(orBackground(ctx), func(ctx context.Context, c clientAPI) error {
		return sendMediaFiles(ctx, c, ch.ID, files, mode)
	})
}

func (ch *Channel) sendMediaSource(ctx context.Context, source string, mode MediaMode, opts ...MediaOption) error {
	mf, err := prepareMedia(orBackground(ctx), ch.mediaClient(), source, opts...)
	if err != nil {
		return err
	}
	return ch.sendMedia(ctx, []MediaFile{mf}, mode)
}

func (ch *Channel) sendImage(ctx context.Context, source string, opts ...MediaOption) error {
	return ch.sendMediaSource(ctx, source, MediaSingle, opts...)
}

func (ch *Channel) sendFile(ctx context.Context, source string, opts ...MediaOption) error {
	return ch.sendMediaSource(ctx, source, MediaSingle, opts...)
}

func (ch *Channel) sendAudio(ctx context.Context, source string, opts ...MediaOption) error {
	mf, err := prepareMedia(orBackground(ctx), ch.mediaClient(), source, opts...)
	if err != nil {
		return err
	}
	if mf.MIME == "application/octet-stream" {
		mf.MIME = "audio/mp4"
	}
	return ch.sendMedia(ctx, []MediaFile{mf}, MediaSingle)
}

func (ch *Channel) MarkAsRead(ctx context.Context) error {
	return ch.call(orBackground(ctx), func(ctx context.Context, c clientAPI) error {
		return c.MarkRead(ctx, ch.ID)
	})
}

func (ch *Channel) Enter(ctx context.Context) error {
	if ch == nil {
		return ErrNilChannel
	}
	ctx = orBackground(ctx)
	if ch.enterRoom(ctx) == nil {
		return nil
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	return ch.call(ctx, func(ctx context.Context, c clientAPI) error {
		return c.EnterChannel(ctx, ch.ID)
	})
}

func (ch *Channel) enterRoom(ctx context.Context) error {
	path, serial, err := adbTarget(ctx, botADBSerial(ch.bot))
	if err != nil {
		return err
	}
	release, err := lockAdb(ctx, ch.client)
	if err != nil {
		return err
	}
	defer release()
	output, err := adbCommand(ctx, path, serial, "shell", "am", "start",
		"-a", enterRoomAction,
		"-n", enterRoomActivity,
		"--el", "chatRoomId", strconv.FormatInt(ch.ID, 10),
	)
	if err != nil {
		return err
	}
	if bytes.Contains(output, []byte("Error")) {
		return fmt.Errorf("arisa: enter %d: %s", ch.ID, strings.TrimSpace(string(output)))
	}
	return nil
}

func (ch *Channel) GetInfo(ctx context.Context) (*Channel, error) {
	info, err := callChannel(orBackground(ctx), ch, func(ctx context.Context, c clientAPI) (*Channel, error) {
		return c.GetChannel(ctx, ch.ID)
	})
	if err != nil || info == nil {
		return info, err
	}
	info.client = ch.client
	info.bot = ch.bot
	return info, nil
}

func (ch *Channel) GetMemberIDs(ctx context.Context) ([]int64, error) {
	return callChannel(orBackground(ctx), ch, func(ctx context.Context, c clientAPI) ([]int64, error) {
		rows, err := c.RawQuery(ctx, chatRoomMemberQuery, ch.ID)
		if err != nil || len(rows) == 0 {
			return nil, err
		}
		return parseJSONInt64Array(rows[0]["active_member_ids"]), nil
	})
}

func (ch *Channel) GetUser(ctx context.Context, userID int64) (*User, error) {
	return callChannel(orBackground(ctx), ch, func(ctx context.Context, c clientAPI) (*User, error) {
		return c.GetUser(ctx, ch.ID, userID)
	})
}

func (ch *Channel) GetBot(ctx context.Context) (*User, error) {
	return callChannel(orBackground(ctx), ch, func(ctx context.Context, c clientAPI) (*User, error) {
		return c.GetBot(ctx, ch.ID)
	})
}

func (ch *Channel) GetMessage(ctx context.Context, id int64) (*ChatContext, error) {
	ctx = orBackground(ctx)
	m, err := callChannel(ctx, ch, func(ctx context.Context, c clientAPI) (*MessageEvent, error) {
		return c.GetMessage(ctx, ch.ID, id)
	})
	if err != nil || m == nil {
		return nil, err
	}
	return newChatContext(ctx, ch.client, ch.bot, m), nil
}

func (ch *Channel) GetRecentChats(ctx context.Context, opts ...CallOption) ([]*ChatContext, error) {
	cfg := newCallConfig(opts)
	return callChannel(orBackground(ctx), ch, func(ctx context.Context, c clientAPI) ([]*ChatContext, error) {
		ids, err := queryIDs(ctx, c, fmt.Sprintf(recentChatIDsQuery, cfg.chatCount(1)), ch.ID)
		if err != nil || len(ids) == 0 {
			return nil, err
		}
		slices.Reverse(ids)
		return chatsByIDs(ctx, c, ch.bot, ch.ID, ids)
	})
}

func (ch *Channel) GetChatLog(ctx context.Context, sinceID int64, opts ...CallOption) ([]*ChatContext, error) {
	cfg := newCallConfig(opts)
	return callChannel(orBackground(ctx), ch, func(ctx context.Context, c clientAPI) ([]*ChatContext, error) {
		ids, err := queryIDs(ctx, c, fmt.Sprintf(chatIDsSinceQuery, cfg.chatLimit(200)), ch.ID, sinceID)
		if err != nil || len(ids) == 0 {
			return nil, err
		}
		return chatsByIDs(ctx, c, ch.bot, ch.ID, ids)
	})
}

func (ch *Channel) GetThreadChats(ctx context.Context, threadID int64) ([]*ChatContext, error) {
	if threadID == 0 {
		return nil, nil
	}
	return callChannel(orBackground(ctx), ch, func(ctx context.Context, c clientAPI) ([]*ChatContext, error) {
		ids, err := queryIDs(ctx, c, threadChatIDsQuery, ch.ID, threadID)
		if err != nil || len(ids) == 0 {
			return nil, err
		}
		return chatsByIDs(ctx, c, ch.bot, ch.ID, ids)
	})
}

func (ch *Channel) GetReadMembers(ctx context.Context, messageID int64) ([]*User, error) {
	return ch.membersByWatermark(orBackground(ctx), true, messageID)
}

func (ch *Channel) GetUnreadMembers(ctx context.Context, messageID int64) ([]*User, error) {
	return ch.membersByWatermark(orBackground(ctx), false, messageID)
}

func (ch *Channel) membersByWatermark(ctx context.Context, wantRead bool, messageID int64) ([]*User, error) {
	return callChannel(ctx, ch, func(ctx context.Context, c clientAPI) ([]*User, error) {
		return watermarkMembers(ctx, c, ch.ID, messageID, wantRead)
	})
}
