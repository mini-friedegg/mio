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

func firstThreadID(threadID []int64) int64 {
	if len(threadID) == 0 {
		return 0
	}
	return threadID[0]
}
