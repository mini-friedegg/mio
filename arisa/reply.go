package arisa

import (
	"context"
	"time"
)

const replyLookupTimeout = 15 * time.Second

func replyToChannel(ctx context.Context, c clientAPI, channelID int64, text string, threadID int64) error {
	if c == nil {
		return ErrNoClient
	}
	if channelID == 0 {
		return ErrInvalidChannelID
	}
	if ctx == nil {
		ctx = context.Background()
	}
	return c.Reply(ctx, channelID, text, threadID)
}

func botChannel[T Target](ctx context.Context, b *Bot, target T) (*Channel, error) {
	if b == nil {
		return nil, ErrNoClient
	}
	return resolveChannel(orBackground(ctx), b.client, b, target)
}
