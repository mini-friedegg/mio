package arisa

import (
	"cmp"
	"context"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"sync"
)

const (
	allChannelsPageSize    = 200
	allChannelsBatch       = 200
	chatRoomColumns        = "id, type, link_id, last_log_id, last_updated_at, unread_count, last_read_log_id, last_joined_log_id, active_members_count, active_member_ids, meta, private_meta, v, is_hint"
	chatRoomWarehouseQuery = "SELECT meta, v FROM chat_rooms WHERE id = ?"
	warehouseMetaType      = 15
)

func (b *Bot) GetAllChannels(ctx context.Context) ([]*Channel, error) {
	if b == nil || b.client == nil {
		return nil, ErrNoClient
	}
	ctx, cancel := withTimeout(orBackground(ctx), replyLookupTimeout)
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

	fields := make([]chatRowFields, len(rows))
	var linkIDs, displayIDs []int64
	linkSeen := make(map[int64]struct{}, len(rows))
	userSeen := make(map[int64]struct{}, len(rows)*2)
	for i, row := range rows {
		fields[i] = chatRowFieldsOf(row)
		if id := fields[i].linkID; id != 0 {
			if _, ok := linkSeen[id]; !ok {
				linkSeen[id] = struct{}{}
				linkIDs = append(linkIDs, id)
			}
		}
		for _, id := range fields[i].displayIDs {
			if _, ok := userSeen[id]; !ok {
				userSeen[id] = struct{}{}
				displayIDs = append(displayIDs, id)
			}
		}
	}

	openNames := c.openLinkNames(ctx, linkIDs)
	nicknames := c.userNicknames(ctx, displayIDs)

	channels := make([]*Channel, 0, len(rows))
	for i, row := range rows {
		ch := c.channelFromFields(fields[i], row, openNames, nicknames)
		c.fillLinkID(ctx, ch)
		channels = append(channels, ch)
	}
	return channels, nil
}

func (c *Client) channelsByIDs(ctx context.Context, ids []int64) ([]*Channel, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	sql := fmt.Sprintf("SELECT %s FROM chat_rooms WHERE id IN (%s)", chatRoomColumns, idPlaceholders(len(ids)))
	rows, err := c.rawQuery(ctx, sql, len(ids), int64Params(ids)...)
	if err != nil || len(rows) == 0 {
		return nil, err
	}

	fields := make([]chatRowFields, len(rows))
	var linkIDs, displayIDs []int64
	for i, row := range rows {
		fields[i] = chatRowFieldsOf(row)
		linkIDs = appendUniqueID(linkIDs, fields[i].linkID)
		for _, id := range fields[i].displayIDs {
			displayIDs = appendUniqueID(displayIDs, id)
		}
	}

	openNames := c.openLinkNames(ctx, linkIDs)
	nicknames := c.userNicknames(ctx, displayIDs)

	byID := make(map[int64]*Channel, len(rows))
	for i, row := range rows {
		ch := c.channelFromFields(fields[i], row, openNames, nicknames)
		c.fillLinkID(ctx, ch)
		byID[ch.ID] = ch
	}
	channels := make([]*Channel, 0, len(byID))
	for _, id := range ids {
		if ch := byID[id]; ch != nil {
			channels = append(channels, ch)
		}
	}
	return channels, nil
}

func (c *Client) chatRoomRows(ctx context.Context) ([]map[string]any, error) {
	var out []map[string]any
	lastID := int64(math.MinInt64)
	for {
		sql := fmt.Sprintf(
			"SELECT %s FROM chat_rooms WHERE id > ? ORDER BY id ASC LIMIT %d",
			chatRoomColumns, allChannelsPageSize,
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

type chatRowFields struct {
	linkID      int64
	warehouse   bool
	displayIDs  []int64
	meta        []any
	v           map[string]any
	privateMeta any
}

func chatRowFieldsOf(row map[string]any) chatRowFields {
	v := jsonObject(decodeJSONValue(rowString(row, "v")))
	meta := jsonArray(decodeJSONValue(rowString(row, "meta")))
	return chatRowFields{
		linkID:      rowInt64(row, "link_id"),
		warehouse:   metaWarehouse(meta, v),
		displayIDs:  displayUserIDs(v),
		meta:        meta,
		v:           v,
		privateMeta: decodeJSONValue(rowString(row, "private_meta")),
	}
}

func metaWarehouse(meta []any, v map[string]any) bool {
	if jsonBool(v["warehouse"]) {
		return true
	}
	for _, item := range meta {
		entry := jsonObject(item)
		if entry == nil || toInt64(entry["type"]) != warehouseMetaType {
			continue
		}
		if jsonBool(jsonObject(decodeJSONValue(jsonString(entry["content"])))["warehouse"]) {
			return true
		}
	}
	return false
}

func (c *Client) fillWarehouse(ctx context.Context, ch *Channel) {
	if c == nil || ch == nil || ch.IsWarehouse || !ch.IsMultiChat() {
		return
	}
	rows, err := c.rawQuery(ctx, chatRoomWarehouseQuery, 1, ch.ID)
	if err != nil || len(rows) == 0 {
		return
	}
	meta := jsonArray(decodeJSONValue(rowString(rows[0], "meta")))
	v := jsonObject(decodeJSONValue(rowString(rows[0], "v")))
	ch.IsWarehouse = metaWarehouse(meta, v)
}

func (c *Client) channelFromRow(row map[string]any, openNames, nicknames map[int64]string) *Channel {
	return c.channelFromFields(chatRowFieldsOf(row), row, openNames, nicknames)
}

func (c *Client) channelFromFields(fields chatRowFields, row map[string]any, openNames, nicknames map[int64]string) *Channel {
	id := rowInt64(row, "id")
	privateName := privateNameOf(fields.privateMeta)

	name := strings.TrimSpace(openNames[fields.linkID])
	if name == "" {
		name = metaName(fields.meta)
	}
	if name == "" {
		name = nicknameJoin(fields.displayIDs, nicknames)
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
		PrivateMeta:        fields.privateMeta,
		LastLogID:          rowInt64(row, "last_log_id"),
		LastUpdatedAt:      rowInt64(row, "last_updated_at"),
		ActiveMemberIDs:    parseJSONInt64Array(row["active_member_ids"]),
		UnreadCount:        int(rowInt64(row, "unread_count")),
		LastReadLogID:      rowInt64(row, "last_read_log_id"),
		LastJoinedLogID:    rowInt64(row, "last_joined_log_id"),
		ActiveMembersCount: int(rowInt64(row, "active_members_count")),
		IsHint:             rowInt64(row, "is_hint") != 0,
		IsWarehouse:        fields.warehouse,
		Meta:               fields.meta,
		LinkID:             fields.linkID,
		V:                  fields.v,
	}
}

func decodeJSONValue(raw string) any {
	raw = strings.TrimSpace(raw)
	if raw == "" || raw == "null" {
		return nil
	}
	value, err := decodeJSONString(raw)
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
		return parseInt64List(value)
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

func parseInt64List(value string) []int64 {
	if value == "" {
		return nil
	}
	ids := make([]int64, 0, strings.Count(value, ",")+1)
	start := 0
	for i := 0; i <= len(value); i++ {
		if i < len(value) && value[i] != ',' {
			continue
		}
		part := strings.TrimSpace(value[start:i])
		start = i + 1
		if part == "" || part == "null" || part == "<nil>" {
			continue
		}
		if id, err := strconv.ParseInt(part, 10, 64); err == nil && id != 0 {
			ids = append(ids, id)
		}
	}
	return ids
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

func appendUniqueID(ids []int64, id int64) []int64 {
	if id == 0 || slices.Contains(ids, id) {
		return ids
	}
	return append(ids, id)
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

var idPlaceholdersCache sync.Map

func idPlaceholders(n int) string {
	if n <= 0 {
		return ""
	}
	if cached, ok := idPlaceholdersCache.Load(n); ok {
		return cached.(string)
	}
	placeholders := strings.TrimSuffix(strings.Repeat("?,", n), ",")
	idPlaceholdersCache.Store(n, placeholders)
	return placeholders
}

func int64Params(ids []int64) []any {
	params := make([]any, len(ids))
	for i, id := range ids {
		params[i] = id
	}
	return params
}
