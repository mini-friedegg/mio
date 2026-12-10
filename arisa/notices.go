package arisa

import (
	"context"
	jsonv2 "encoding/json/v2"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	roomNoticeQuery       = "SELECT moim_meta FROM chat_rooms WHERE id = ?"
	roomPinnedNoticeQuery = "SELECT pins FROM db2.talk_board_notices WHERE chat_id = ?"
	roomNoticeKind        = 1
	moimPostBaseURL       = "https://talkmoim-api.kakao.com/posts/"
)

type Notice struct {
	ChannelID int64
	PostID    string
	Type      string
	Text      string
	JSONText  string
	OwnerID   int64
	SetterID  int64
	CreatedAt time.Time
	IsNotice  bool
	Thumbnail string
}

type PinnedNotice struct {
	ChannelID int64
	PinID     string
	Type      string
	Text      string
	WebLink   string
}

func (ch *Channel) GetNotices(ctx context.Context) ([]Notice, error) {
	return callChannel(orBackground(ctx), ch, func(ctx context.Context, c *Client) ([]Notice, error) {
		rows, err := c.rawQuery(ctx, roomNoticeQuery, 1, ch.ID)
		if err != nil || len(rows) == 0 {
			return nil, err
		}
		items := jsonArray(decodeJSONValue(rowString(rows[0], "moim_meta")))
		notices := make([]Notice, 0, len(items))
		for _, item := range items {
			entry := jsonObject(item)
			if entry == nil || toInt64(entry["t"]) != roomNoticeKind {
				continue
			}
			if notice, ok := roomNoticeOf(ch.ID, jsonString(entry["ct"])); ok {
				hydrateNotice(ctx, c, &notice)
				notices = append(notices, notice)
			}
		}
		return notices, nil
	})
}

func hydrateNotice(ctx context.Context, c *Client, n *Notice) {
	if c == nil || n == nil || n.PostID == "" {
		return
	}
	cred, err := c.GetCredential(ctx)
	if err != nil || cred == nil || cred.AccessToken == "" || cred.DeviceUUID == "" {
		return
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, moimPostBaseURL+url.PathEscape(n.PostID), nil)
	if err != nil {
		return
	}
	req.Header.Set("Authorization", cred.AccessToken+"-"+cred.DeviceUUID)
	req.Header.Set("A", "android/"+KakaoLinkTalkVersion+"/ko")
	req.Header.Set("User-Agent", "KT/"+KakaoLinkTalkVersion+" An/14 ko")

	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return
	}
	var post struct {
		Content string `json:"content"`
	}
	if err := jsonv2.Unmarshal(body, &post, jsonUnmarshalOptions); err != nil || post.Content == "" {
		return
	}
	n.JSONText = post.Content
	if full := pinnedText(decodeJSONValue(post.Content)); full != "" {
		n.Text = full
	}
}

func (ch *Channel) GetPinnedNotices(ctx context.Context) ([]PinnedNotice, error) {
	return callChannel(orBackground(ctx), ch, func(ctx context.Context, c *Client) ([]PinnedNotice, error) {
		rows, err := c.rawQuery(ctx, roomPinnedNoticeQuery, 1, ch.ID)
		if err != nil || len(rows) == 0 {
			return nil, err
		}
		var pins []PinnedNotice
		for _, row := range rows {
			for _, item := range jsonArray(decodeJSONValue(rowString(row, "pins"))) {
				entry := jsonObject(item)
				if entry == nil {
					continue
				}
				pins = append(pins, PinnedNotice{
					ChannelID: ch.ID,
					PinID:     jsonString(entry["pinId"]),
					Type:      jsonString(entry["type"]),
					Text:      pinnedText(entry["content"]),
					WebLink:   jsonString(entry["webLink"]),
				})
			}
		}
		return pins, nil
	})
}

func roomNoticeOf(channelID int64, encoded string) (Notice, bool) {
	board := jsonObject(decodeJSONValue(encoded))
	if board == nil {
		return Notice{}, false
	}
	return Notice{
		ChannelID: channelID,
		PostID:    jsonString(board["id"]),
		Type:      jsonString(board["type"]),
		Text:      jsonString(board["content"]),
		JSONText:  jsonString(board["json_content"]),
		OwnerID:   toInt64(board["owner_id"]),
		SetterID:  toInt64(board["notice_setter_id"]),
		CreatedAt: timeFromRFC3339(jsonString(board["created_at"])),
		IsNotice:  jsonBool(board["notice"]),
		Thumbnail: jsonString(board["thumbnail"]),
	}, true
}

func pinnedText(content any) string {
	parts := jsonArray(content)
	if len(parts) == 0 {
		return ""
	}
	var b strings.Builder
	for _, part := range parts {
		entry := jsonObject(part)
		if entry == nil {
			continue
		}
		text := jsonString(entry["text"])
		if text == "" {
			continue
		}
		if b.Len() > 0 {
			b.WriteByte(10)
		}
		b.WriteString(text)
	}
	return b.String()
}
