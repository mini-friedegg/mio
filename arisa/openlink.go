package arisa

import (
	"context"
	"strings"
	"time"
)

const (
	roomOpenLinkQuery = `SELECT l.id, l.user_id, l.name, l.description, l.url, l.image_url, l.type, l.member_limit,
		l.direct_chat_limit, l.active, l.expired, l.searchable, l.created_at, l.v
		FROM db2.open_link AS l JOIN chat_rooms AS r ON l.id = r.link_id
		WHERE r.id = ?`
	openLinkTag = 2
)

type OpenLink struct {
	LinkID      int64
	OwnerID     int64
	Name        string
	Description string
	Tags        []string
	URL         string
	ImageURL    string
	Type        int
	MemberLimit int
	DirectLimit int
	Searchable  bool
	Active      bool
	Expired     bool
	CreatedAt   time.Time
}

func (ch *Channel) GetOpenLink(ctx context.Context) (*OpenLink, error) {
	return callChannel(orBackground(ctx), ch, func(ctx context.Context, c *Client) (*OpenLink, error) {
		rows, err := c.rawQuery(ctx, roomOpenLinkQuery, 1, ch.ID)
		if err != nil || len(rows) == 0 {
			return nil, err
		}
		return openLinkOf(rows[0]), nil
	})
}

func openLinkOf(row map[string]any) *OpenLink {
	return &OpenLink{
		LinkID:      rowInt64(row, "id"),
		OwnerID:     rowInt64(row, "user_id"),
		Name:        rowString(row, "name"),
		Description: rowString(row, "description"),
		Tags:        openLinkTags(rowString(row, "v")),
		URL:         rowString(row, "url"),
		ImageURL:    rowString(row, "image_url"),
		Type:        int(rowInt64(row, "type")),
		MemberLimit: int(rowInt64(row, "member_limit")),
		DirectLimit: int(rowInt64(row, "direct_chat_limit")),
		Searchable:  jsonBool(row["searchable"]),
		Active:      jsonBool(row["active"]),
		Expired:     jsonBool(row["expired"]),
		CreatedAt:   timeFromUnix(rowInt64(row, "created_at")),
	}
}

func openLinkTags(raw string) []string {
	link := jsonObject(decodeJSONValue(raw))
	if link == nil {
		return nil
	}
	meta := jsonObject(decodeJSONValue(jsonString(link["meta"])))
	if meta == nil {
		return nil
	}
	items := jsonArray(meta["tags"])
	tags := make([]string, 0, len(items))
	for _, item := range items {
		entry := jsonObject(item)
		if entry == nil || toInt64(entry["t"]) != openLinkTag {
			continue
		}
		if tag := strings.TrimSpace(jsonString(entry["c"])); tag != "" {
			tags = append(tags, tag)
		}
	}
	if len(tags) == 0 {
		return nil
	}
	return tags
}
