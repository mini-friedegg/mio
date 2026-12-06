package arisa

import (
	"context"
	"encoding/json"
	"fmt"
	"time"
)

// replyLookupTimeout bounds a reply whose destination has to be looked up,
// for callers such as Bot.ReplyToID that have no context of their own.
const replyLookupTimeout = 15 * time.Second

// replyToDefault implements the overloaded Reply argument forms shared by
// ChatContext.Reply and Channel.Reply. channelID and threadID are the
// destination used when the call does not name one.
//
//	Reply("안녕")                     -> this chat
//	Reply("안녕", threadID)           -> this chat, as a thread reply
//	Reply(chatID, "안녕")             -> chatID
//	Reply("방이름", "안녕")            -> room named 방이름
//	Reply(chatID, "안녕", threadID)   -> chatID, as a thread reply
//	Reply("방이름", "안녕", threadID)  -> room named 방이름, as a thread reply
//
// A string first argument followed by an integer is always the legacy
// (message, threadID) form, so existing calls keep their meaning.
func replyToDefault(ctx context.Context, c *Client, b *Bot, channelID, threadID int64, first any, rest ...any) error {
	if c == nil {
		return fmt.Errorf("arisa: client is not initialized")
	}

	switch len(rest) {
	case 0:
		return replyToChannel(ctx, c, channelID, first, threadID)
	case 1:
		if _, ok := first.(string); ok {
			if tid, ok := replyInt64(rest[0]); ok {
				return replyToChannel(ctx, c, channelID, first, tid)
			}
		}
		if _, ok := replyInt64(first); ok {
			return replyToTarget(ctx, c, b, first, rest[0], 0)
		}
		if _, ok := first.(string); ok {
			return replyToTarget(ctx, c, b, first, rest[0], 0)
		}
		return fmt.Errorf("arisa: unsupported reply target type %T", first)
	case 2:
		tid, ok := replyInt64(rest[1])
		if !ok {
			return fmt.Errorf("arisa: reply thread id must be an integer, got %T", rest[1])
		}
		if _, ok := first.(string); !ok {
			if _, ok := replyInt64(first); !ok {
				return fmt.Errorf("arisa: unsupported reply target type %T", first)
			}
		}
		return replyToTarget(ctx, c, b, first, rest[0], tid)
	default:
		return fmt.Errorf("arisa: reply accepts at most 3 arguments, got %d", len(rest)+1)
	}
}

func replyToChannel(ctx context.Context, c *Client, channelID int64, message any, threadID int64) error {
	if channelID == 0 {
		return fmt.Errorf("arisa: reply channel id is 0")
	}
	text, err := replyMessageText(message)
	if err != nil {
		return err
	}
	if ctx == nil {
		ctx = context.Background()
	}
	return c.Reply(ctx, channelID, text, threadID)
}

func replyToTarget(ctx context.Context, c *Client, b *Bot, target any, message any, threadID int64) error {
	if c == nil {
		return fmt.Errorf("arisa: client is not initialized")
	}
	text, err := replyMessageText(message)
	if err != nil {
		return err
	}
	ch := resolveChannel(c, b, target)
	if err := ch.Err(); err != nil {
		return err
	}
	if ctx == nil {
		ctx = context.Background()
	}
	return c.Reply(ctx, ch.ID, text, threadID)
}

// replyMessageText turns a message value into the text a chat message carries.
func replyMessageText(message any) (string, error) {
	switch m := message.(type) {
	case string:
		return m, nil
	case []byte:
		return string(m), nil
	case fmt.Stringer:
		return m.String(), nil
	case nil:
		return "", fmt.Errorf("arisa: message is nil")
	default:
		return fmt.Sprint(m), nil
	}
}

// replyInt64 reads an integer argument such as a chat id or a thread id.
func replyInt64(v any) (int64, bool) {
	switch n := v.(type) {
	case int:
		return int64(n), true
	case int8:
		return int64(n), true
	case int16:
		return int64(n), true
	case int32:
		return int64(n), true
	case int64:
		return n, true
	case uint:
		return int64(n), true
	case uint8:
		return int64(n), true
	case uint16:
		return int64(n), true
	case uint32:
		return int64(n), true
	case uint64:
		return int64(n), true
	case json.Number:
		id, err := n.Int64()
		return id, err == nil
	default:
		return 0, false
	}
}
