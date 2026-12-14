package arisa

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
)

var ErrNoticeNotFound = errors.New("notice not found")

type NoticeAuthor struct {
	Text   string
	Author string
	Role   string
}

type Notice struct {
	ChannelID int64
	PostID    string
	Type      string
	Text      string
	JSONText  string
	Author    string
	PinnedBy  string
	CreatedAt time.Time
	Pinned    bool
}

type PinnedNotice struct {
	ChannelID int64
	PinID     string
	Type      string
	Text      string
	WebLink   string
}

func (ch *Channel) GetNotices(ctx context.Context) ([]Notice, error) {
	current, err := listTalkboardNotices(ctx, ch, talkboardNoticePath)
	if err != nil {
		return nil, err
	}
	seen := make(map[string]bool, len(current))
	for _, n := range current {
		seen[n.PostID] = true
	}
	last, err := listTalkboardNotices(ctx, ch, talkboardNoticeHistoryPath)
	if err != nil {
		return current, nil
	}
	for _, n := range last {
		if n.PostID != "" && seen[n.PostID] {
			continue
		}
		current = append(current, n)
	}
	return current, nil
}

func listTalkboardNotices(ctx context.Context, ch *Channel, path string) ([]Notice, error) {
	return callChannel(orBackground(ctx), ch, func(ctx context.Context, c clientAPI) ([]Notice, error) {
		if err := c.ensureWebSession(ctx); err != nil {
			return nil, err
		}
		notices, err := fetchNoticePins(ctx, c, ch.ID, path)
		if err != nil {
			return nil, err
		}
		fillNoticeText(ctx, c, ch.ID, notices)
		return notices, nil
	})
}

func fetchNoticePins(ctx context.Context, c clientAPI, chatID int64, path string) ([]Notice, error) {
	body, err := talkboardGet(ctx, c, fmt.Sprintf(path, chatID))
	if err != nil {
		return nil, err
	}
	root := jsonObject(decodeJSONValue(string(body)))
	if root == nil {
		return nil, nil
	}
	list := jsonArray(root["pins"])
	if list == nil {
		list = jsonArray(root["items"])
	}
	notices := make([]Notice, 0, len(list))
	for _, item := range list {
		entry := jsonObject(item)
		if entry == nil {
			continue
		}
		notice := Notice{
			ChannelID: chatID,
			PostID:    jsonString(entry["targetId"]),
			Type:      jsonString(entry["type"]),
			PinnedBy:  jsonString(jsonObject(entry["pinnedBy"])["nickname"]),
			Pinned:    path == talkboardNoticePath,
			CreatedAt: timeFromRFC3339(jsonString(entry["pinnedAt"])),
		}
		if bubble := jsonObject(entry["bubble"]); bubble != nil {
			notice.Text = jsonString(bubble["content"])
		}
		if notice.PostID == "" {
			notice.PostID = jsonString(entry["pinId"])
		}
		if notice.Type == "" {
			notice.Type = "POST"
		}
		notices = append(notices, notice)
	}
	return notices, nil
}

func fillNoticeText(ctx context.Context, c clientAPI, chatID int64, notices []Notice) {
	for i := range notices {
		n := &notices[i]
		if n.PostID == "" || n.Text != "" {
			continue
		}
		post, ok := talkboardPost(ctx, c, chatID, n.PostID)
		if !ok {
			continue
		}
		n.Text = post.Text
		n.JSONText = post.JSONText
		n.Author = post.Author
		if n.CreatedAt.IsZero() {
			n.CreatedAt = post.CreatedAt
		}
	}
}

func talkboardPost(ctx context.Context, c clientAPI, chatID int64, postID string) (Notice, bool) {
	body, err := talkboardGet(ctx, c, fmt.Sprintf("https://talkboard.kakao.com/web/chats/%d/posts/%s", chatID, postID))
	if err != nil {
		return Notice{}, false
	}
	root := jsonObject(decodeJSONValue(string(body)))
	if root == nil {
		return Notice{}, false
	}
	var b strings.Builder
	if title := jsonString(root["title"]); title != "" {
		b.WriteString(title)
	}
	var doc strings.Builder
	docText(jsonObject(root["body"]), &doc)
	if text := strings.TrimSpace(doc.String()); text != "" {
		if b.Len() > 0 {
			b.WriteByte(10)
		}
		b.WriteString(text)
	}
	return Notice{
		ChannelID: chatID,
		PostID:    postID,
		Type:      "POST",
		Text:      b.String(),
		JSONText:  string(body),
		Author:    jsonString(jsonObject(root["author"])["nickname"]),
		CreatedAt: timeFromRFC3339(jsonString(root["createdAt"])),
		Pinned:    jsonBool(root["notice"]),
	}, true
}

func docText(node map[string]any, b *strings.Builder) {
	if node == nil {
		return
	}
	if text := jsonString(node["text"]); text != "" {
		b.WriteString(text)
	}
	for _, child := range jsonArray(node["content"]) {
		docText(jsonObject(child), b)
	}
	if jsonString(node["type"]) == "paragraph" {
		b.WriteByte(10)
	}
}

func (ch *Channel) GetNotice(ctx context.Context, postID string) (*Notice, error) {
	return callChannel(orBackground(ctx), ch, func(ctx context.Context, c clientAPI) (*Notice, error) {
		if err := c.ensureWebSession(ctx); err != nil {
			return nil, err
		}
		if post, ok := talkboardPost(ctx, c, ch.ID, postID); ok {
			return &post, nil
		}
		for _, path := range []string{talkboardNoticePath, talkboardNoticeHistoryPath} {
			list, err := fetchNoticePins(ctx, c, ch.ID, path)
			if err != nil {
				continue
			}
			for i := range list {
				if list[i].PostID == postID {
					fillNoticeText(ctx, c, ch.ID, list[i:i+1])
					return &list[i], nil
				}
			}
		}
		return nil, fmt.Errorf("%w: %s", ErrNoticeNotFound, postID)
	})
}

func (ch *Channel) GetNoticeAuthors(ctx context.Context, postID string) ([]NoticeAuthor, error) {
	return callChannel(orBackground(ctx), ch, func(ctx context.Context, c clientAPI) ([]NoticeAuthor, error) {
		if err := c.ensureWebSession(ctx); err != nil {
			return nil, err
		}
		body, err := talkboardGet(ctx, c, fmt.Sprintf("https://talkboard.kakao.com/web/chats/%d/posts/%s", ch.ID, postID))
		if err != nil {
			for _, path := range []string{talkboardNoticePath, talkboardNoticeHistoryPath} {
				list, pinErr := fetchNoticePins(ctx, c, ch.ID, path)
				if pinErr != nil {
					continue
				}
				for i := range list {
					if list[i].PostID == postID {
						fillNoticeText(ctx, c, ch.ID, list[i:i+1])
						if list[i].Text == "" && list[i].PinnedBy == "" {
							return nil, nil
						}
						return []NoticeAuthor{{Text: list[i].Text, Author: list[i].PinnedBy}}, nil
					}
				}
			}
			return nil, fmt.Errorf("%w: %s", ErrNoticeNotFound, postID)
		}
		root := jsonObject(decodeJSONValue(string(body)))
		if root == nil {
			return nil, fmt.Errorf("%w: %s", ErrNoticeNotFound, postID)
		}
		type rawSpan struct {
			text string
			hash string
		}
		var raw []rawSpan
		var walk func(map[string]any)
		walk = func(node map[string]any) {
			if node == nil {
				return
			}
			if text := jsonString(node["text"]); text != "" {
				hash := ""
				for _, m := range jsonArray(node["marks"]) {
					mark := jsonObject(m)
					if jsonString(mark["type"]) == "author" {
						hash = jsonString(jsonObject(mark["attrs"])["userId"])
						break
					}
				}
				raw = append(raw, rawSpan{text: text, hash: hash})
			}
			for _, child := range jsonArray(node["content"]) {
				walk(jsonObject(child))
			}
			if jsonString(node["type"]) == "paragraph" && len(raw) > 0 {
				raw = append(raw, rawSpan{text: "\n", hash: raw[len(raw)-1].hash})
			}
		}
		walk(jsonObject(root["body"]))

		type userInfo struct {
			author string
			role   string
		}
		cache := make(map[string]userInfo)
		var spans []NoticeAuthor
		for _, r := range raw {
			var info userInfo
			if r.hash != "" {
				var ok bool
				info, ok = cache[r.hash]
				if !ok {
					u, err := talkboardGet(ctx, c, fmt.Sprintf("https://talkboard.kakao.com/web/chats/%d/users/%s", ch.ID, r.hash))
					if err != nil {
						return nil, fmt.Errorf("talkboard user: %w", err)
					}
					obj := jsonObject(decodeJSONValue(string(u)))
					info = userInfo{author: jsonString(obj["nickname"]), role: jsonString(obj["chatRole"])}
					cache[r.hash] = info
				}
			}
			if n := len(spans); n > 0 && spans[n-1].Author == info.author && spans[n-1].Role == info.role {
				spans[n-1].Text += r.text
				continue
			}
			spans = append(spans, NoticeAuthor{Text: r.text, Author: info.author, Role: info.role})
		}
		if n := len(spans); n > 0 {
			spans[n-1].Text = strings.TrimRight(spans[n-1].Text, "\n")
		}
		return spans, nil
	})
}

func (ch *Channel) GetPinnedNotices(ctx context.Context) ([]PinnedNotice, error) {
	notices, err := listTalkboardNotices(ctx, ch, talkboardNoticePath)
	if err != nil {
		return nil, err
	}
	pins := make([]PinnedNotice, len(notices))
	webLink := fmt.Sprintf("https://talkboard.kakao.com/notice?chatId=%d", ch.ID)
	for i, n := range notices {
		pins[i] = PinnedNotice{
			ChannelID: n.ChannelID,
			PinID:     n.PostID,
			Type:      n.Type,
			Text:      n.Text,
			WebLink:   webLink,
		}
	}
	return pins, nil
}

func (b *Bot) GetNotice(ctx context.Context, chatID int64, postID string) (*Notice, error) {
	ch, err := b.GetChannel(ctx, chatID)
	if err != nil {
		return nil, err
	}
	return ch.GetNotice(ctx, postID)
}

func (b *Bot) GetNoticeAuthors(ctx context.Context, chatID int64, postID string) ([]NoticeAuthor, error) {
	ch, err := b.GetChannel(ctx, chatID)
	if err != nil {
		return nil, err
	}
	return ch.GetNoticeAuthors(ctx, postID)
}

func (b *Bot) GetNotices[T Target](ctx context.Context, target T) ([]Notice, error) {
	ch, err := b.GetChannel(ctx, target)
	if err != nil {
		return nil, err
	}
	return ch.GetNotices(ctx)
}

func (b *Bot) GetPinnedNotices[T Target](ctx context.Context, target T) ([]PinnedNotice, error) {
	ch, err := b.GetChannel(ctx, target)
	if err != nil {
		return nil, err
	}
	return ch.GetPinnedNotices(ctx)
}
