package arisa

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"
)

func resolveChannel(c *Client, b *Bot, target any) *Channel {
	if c == nil {
		return &Channel{bot: b, lookupErr: fmt.Errorf("arisa: client is not initialized")}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	var id int64
	switch v := target.(type) {
	case int64:
		id = v
	case int:
		id = int64(v)
	case int32:
		id = int64(v)
	case uint64:
		id = int64(v)
	case string:
		name := strings.TrimSpace(v)
		if name == "" {
			return &Channel{client: c, bot: b, lookupErr: fmt.Errorf("arisa: channel target is empty")}
		}
		foundID, err := findChannelIDByName(ctx, c, name)
		if err != nil {
			return &Channel{client: c, bot: b, lookupErr: err}
		}
		id = foundID
	default:
		return &Channel{client: c, bot: b, lookupErr: fmt.Errorf("arisa: unsupported channel target type %T", target)}
	}

	if id == 0 {
		return &Channel{client: c, bot: b, lookupErr: fmt.Errorf("arisa: invalid channel id 0")}
	}
	info, err := c.GetChannel(ctx, id)
	if err == nil && info != nil {
		info.client = c
		info.bot = b
		return info
	}
	return &Channel{client: c, bot: b, ID: id}
}

func findChannelIDByName(ctx context.Context, c *Client, name string) (int64, error) {
	openNames := map[int64]string{}
	if rows, err := c.RawQuery(ctx, "SELECT id, name FROM db2.open_link"); err == nil {
		for _, row := range rows {
			id := rowInt64(row, "id")
			if id != 0 {
				openNames[id] = strings.TrimSpace(rowString(row, "name"))
			}
		}
	}

	friendNames := map[int64]string{}
	if rows, err := c.RawQuery(ctx, "SELECT id, name FROM db2.friends"); err == nil {
		for _, row := range rows {
			id := rowInt64(row, "id")
			if id != 0 {
				friendNames[id] = strings.TrimSpace(rowString(row, "name"))
			}
		}
	}

	rooms, err := c.RawQuery(ctx, "SELECT id, type, meta, link_id, active_member_ids FROM chat_rooms")
	if err != nil {
		return 0, err
	}
	for _, row := range rooms {
		id := rowInt64(row, "id")
		if id == 0 {
			continue
		}
		linkID := rowInt64(row, "link_id")
		if linkID != 0 {
			if n, ok := openNames[linkID]; ok && n == name {
				return id, nil
			}
		}
		if metaStr := rowString(row, "meta"); metaStr != "" {
			var items []struct {
				Type    int    `json:"type"`
				Content string `json:"content"`
			}
			if json.Unmarshal([]byte(metaStr), &items) == nil {
				for _, item := range items {
					if item.Type == 3 && strings.TrimSpace(item.Content) == name {
						return id, nil
					}
				}
			}
		}
		if rowString(row, "type") == "DirectChat" {
			var memberIDs []int64
			if json.Unmarshal([]byte(rowString(row, "active_member_ids")), &memberIDs) == nil {
				for _, mid := range memberIDs {
					if n, ok := friendNames[mid]; ok && n == name {
						return id, nil
					}
				}
			}
		}
	}
	return 0, fmt.Errorf("arisa: channel not found: %s", name)
}

func rowInt64(row map[string]any, key string) int64 {
	switch v := row[key].(type) {
	case int64:
		return v
	case int:
		return int64(v)
	case float64:
		return int64(v)
	case string:
		s := strings.TrimSpace(v)
		if s == "" || s == "<nil>" || s == "null" {
			return 0
		}
		n, err := strconv.ParseInt(s, 10, 64)
		if err != nil {
			return 0
		}
		return n
	}
	return 0
}

func rowString(row map[string]any, key string) string {
	v, ok := row[key]
	if !ok || v == nil {
		return ""
	}
	s := fmt.Sprint(v)
	if s == "<nil>" || s == "null" {
		return ""
	}
	return s
}
