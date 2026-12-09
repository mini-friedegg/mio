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

func (b *Bot) ReplyMedia[T Target, M MediaInput](ctx context.Context, target T, input M, opts ...SendOption) error {
	ch, err := botChannel(ctx, b, target)
	if err != nil {
		return err
	}
	return ch.SendMedia(ctx, input, opts...)
}

func (b *Bot) ReplyImage[T Target](ctx context.Context, target T, source string, opts ...MediaOption) error {
	ch, err := botChannel(ctx, b, target)
	if err != nil {
		return err
	}
	return ch.SendImage(ctx, source, opts...)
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
