package arisa

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

const (
	allChannelsPageSize = 200
	allChannelsBatch    = 200
)

func (b *Bot) GetAllChannels() ([]*Channel, error) {
	return b.GetAllChannelsContext(context.Background())
}

func (b *Bot) GetAllChannelsContext(ctx context.Context) ([]*Channel, error) {
	if b == nil || b.client == nil {
		return nil, ErrNoClient
	}
	ctx, cancel := withTimeout(ctx, replyLookupTimeout)
	defer cancel()
	channels, err := b.client.GetAllChannels(ctx)
	if err != nil {
		return nil, err
	}
	for _, ch := range channels {
		ch.bot = b
	}
	return channels, nil
}

func (c *Client) GetAllChannels(ctx context.Context) ([]*Channel, error) {
	if c == nil {
		return nil, ErrNoClient
	}
	rows, err := c.chatRoomRows(ctx)
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, nil
	}

	var linkIDs, displayIDs []int64
	linkSeen := make(map[int64]struct{}, len(rows))
	userSeen := make(map[int64]struct{}, len(rows)*2)
	for _, row := range rows {
		if id := rowInt64(row, "link_id"); id != 0 {
			if _, ok := linkSeen[id]; !ok {
				linkSeen[id] = struct{}{}
				linkIDs = append(linkIDs, id)
			}
		}
		for _, id := range displayUserIDs(jsonObject(decodeJSONValue(rowString(row, "v")))) {
			if _, ok := userSeen[id]; !ok {
				userSeen[id] = struct{}{}
				displayIDs = append(displayIDs, id)
			}
		}
	}

	openNames := c.openLinkNames(ctx, linkIDs)
	nicknames := c.userNicknames(ctx, displayIDs)

	channels := make([]*Channel, 0, len(rows))
	for _, row := range rows {
		channels = append(channels, c.channelFromRow(row, openNames, nicknames))
	}
	return channels, nil
}

func (c *Client) chatRoomRows(ctx context.Context) ([]map[string]any, error) {
	var out []map[string]any
	var lastID int64
	for {
		sql := fmt.Sprintf(
			"SELECT id, type, link_id, last_log_id, last_updated_at, unread_count, last_read_log_id, last_joined_log_id, active_members_count, active_member_ids, meta, private_meta, v, is_hint FROM chat_rooms WHERE id > ? ORDER BY id ASC LIMIT %d",
			allChannelsPageSize,
		)
		rows, err := c.rawQuery(ctx, sql, allChannelsPageSize, lastID)
		if err != nil {
			return nil, err
		}
		out = append(out, rows...)
		if len(rows) < allChannelsPageSize {
			break
		}
		next := rowInt64(rows[len(rows)-1], "id")
		if next == 0 || next == lastID {
			break
		}
		lastID = next
	}
	slices.SortStableFunc(out, func(a, b map[string]any) int {
		if av, bv := rowInt64(a, "last_updated_at"), rowInt64(b, "last_updated_at"); av != bv {
			return cmp.Compare(bv, av)
		}
		return cmp.Compare(rowInt64(b, "id"), rowInt64(a, "id"))
	})
	return out, nil
}

func (c *Client) openLinkNames(ctx context.Context, ids []int64) map[int64]string {
	names := make(map[int64]string, len(ids))
	for _, batch := range idBatches(ids, allChannelsBatch) {
		sql := fmt.Sprintf("SELECT id, name FROM db2.open_link WHERE id IN (%s)", idPlaceholders(len(batch)))
		rows, err := c.rawQuery(ctx, sql, len(batch), int64Params(batch)...)
		if err != nil {
			continue
		}
		for _, row := range rows {
			id := rowInt64(row, "id")
			name := strings.TrimSpace(rowString(row, "name"))
			if id != 0 && name != "" {
				names[id] = name
			}
		}
	}
	return names
}

func (c *Client) userNicknames(ctx context.Context, ids []int64) map[int64]string {
	names := make(map[int64]string, len(ids))
	for _, batch := range idBatches(ids, allChannelsBatch) {
		sql := fmt.Sprintf("SELECT id, nickname FROM user.user WHERE id IN (%s)", idPlaceholders(len(batch)))
		rows, err := c.rawQuery(ctx, sql, len(batch), int64Params(batch)...)
		if err != nil {
			continue
		}
		for _, row := range rows {
			id := rowInt64(row, "id")
			name := strings.TrimSpace(rowString(row, "nickname"))
			if id != 0 && name != "" {
				names[id] = name
			}
		}
	}
	return names
}

func (c *Client) channelFromRow(row map[string]any, openNames, nicknames map[int64]string) *Channel {
	id := rowInt64(row, "id")
	linkID := rowInt64(row, "link_id")
	privateMeta := decodeJSONValue(rowString(row, "private_meta"))
	meta := jsonArray(decodeJSONValue(rowString(row, "meta")))
	v := jsonObject(decodeJSONValue(rowString(row, "v")))
	privateName := privateNameOf(privateMeta)

	name := strings.TrimSpace(openNames[linkID])
	if name == "" {
		name = metaName(meta)
	}
	if name == "" {
		name = nicknameJoin(displayUserIDs(v), nicknames)
	}
	if name == "" {
		name = privateName
	}
	if name == "" {
		name = strconv.FormatInt(id, 10)
	}

	return &Channel{
		client:             c,
		ID:                 id,
		Type:               rowString(row, "type"),
		Name:               name,
		PrivateName:        privateName,
		PrivateMeta:        privateMeta,
		LastLogID:          rowInt64(row, "last_log_id"),
		LastUpdatedAt:      rowInt64(row, "last_updated_at"),
		ActiveMemberIDs:    parseJSONInt64Array(row["active_member_ids"]),
		UnreadCount:        int(rowInt64(row, "unread_count")),
		LastReadLogID:      rowInt64(row, "last_read_log_id"),
		LastJoinedLogID:    rowInt64(row, "last_joined_log_id"),
		ActiveMembersCount: int(rowInt64(row, "active_members_count")),
		IsHint:             rowInt64(row, "is_hint") != 0,
		Meta:               meta,
		LinkID:             linkID,
		V:                  v,
	}
}

func decodeJSONValue(raw string) any {
	raw = strings.TrimSpace(raw)
	if raw == "" || raw == "null" {
		return nil
	}
	value, err := decodeJSON([]byte(raw))
	if err != nil {
		return nil
	}
	return value
}

func jsonObject(value any) map[string]any {
	m, _ := value.(map[string]any)
	return m
}

func jsonArray(value any) []any {
	a, _ := value.([]any)
	return a
}

func jsonString(value any) string {
	switch v := value.(type) {
	case string:
		return v
	case nil:
		return ""
	default:
		return fmt.Sprint(v)
	}
}

func metaName(items []any) string {
	for _, item := range items {
		m := jsonObject(item)
		if m == nil || toInt64(m["type"]) != 3 {
			continue
		}
		if name := strings.TrimSpace(jsonString(m["content"])); name != "" {
			return name
		}
	}
	return ""
}

func privateNameOf(value any) string {
	m := jsonObject(value)
	if m == nil {
		return ""
	}
	return strings.TrimSpace(jsonString(m["name"]))
}

func displayUserIDs(v map[string]any) []int64 {
	if v == nil {
		return nil
	}
	switch value := v["display_user_ids"].(type) {
	case string:
		parts := strings.Split(value, ",")
		ids := make([]int64, 0, len(parts))
		for _, part := range parts {
			if id := toInt64(strings.TrimSpace(part)); id != 0 {
				ids = append(ids, id)
			}
		}
		return ids
	case []any:
		ids := make([]int64, 0, len(value))
		for _, item := range value {
			if id := toInt64(item); id != 0 {
				ids = append(ids, id)
			}
		}
		return ids
	default:
		return nil
	}
}

func nicknameJoin(ids []int64, nicknames map[int64]string) string {
	names := make([]string, 0, len(ids))
	for _, id := range ids {
		if name := strings.TrimSpace(nicknames[id]); name != "" {
			names = append(names, name)
		}
	}
	return strings.Join(names, ", ")
}

func idBatches(ids []int64, size int) [][]int64 {
	var batches [][]int64
	for len(ids) > size {
		batches = append(batches, ids[:size])
		ids = ids[size:]
	}
	if len(ids) > 0 {
		batches = append(batches, ids)
	}
	return batches
}

func idPlaceholders(n int) string {
	return strings.TrimSuffix(strings.Repeat("?,", n), ",")
}

func int64Params(ids []int64) []any {
	params := make([]any, len(ids))
	for i, id := range ids {
		params[i] = id
	}
	return params
}
