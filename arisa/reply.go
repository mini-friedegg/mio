package arisa

import (
	"context"
	"time"
)

const replyLookupTimeout = 15 * time.Second

func replyToChannel(ctx context.Context, c *Client, channelID int64, text string, threadID int64) error {
	if c == nil {
		return ErrNoClient
	}
	if channelID <= 0 {
		return ErrInvalidChannelID
	}
	if ctx == nil {
		ctx = context.Background()
	}
	return c.Reply(ctx, channelID, text, threadID)
}

func botChannelID[T Target](ctx context.Context, c *Client, b *Bot, cfg *sendConfig, target T) (int64, error) {
	if cfg.target != nil {
		return cfg.channel(ctx, c, b, 0)
	}
	ch, err := resolveChannel(ctx, c, b, target)
	if err != nil {
		return 0, err
	}
	return ch.ID, nil
}
