package arisa

import (
	"context"
	jsonv2 "encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

const defaultTalkboardShareURL = "https://talkboard.kakao.com/web/chats/%d/posts/%s/share"

const (
	talkboardNoticePath        = "https://talkboard.kakao.com/web/chats/%d/notices"
	talkboardNoticeHistoryPath = "https://talkboard.kakao.com/web/chats/%d/notices/histories"
	talkboardMaxBody           = 1 << 16
	talkboardReferer           = "https://talkboard.kakao.com/"
	codeTalkboardUnauthorized  = 950
)

var (
	ErrTalkboardShare        = errors.New("share failed")
	ErrTalkboardUnauthorized = fmt.Errorf("%w: unauthorized", ErrTalkboardShare)
)

func talkboardDo(ctx context.Context, c clientAPI, method, rawURL, tgt string) (int, []byte, error) {
	req, err := http.NewRequestWithContext(ctx, method, rawURL, nil)
	if err != nil {
		return 0, nil, fmt.Errorf("new request: %w", err)
	}
	if tgt != "" {
		req.Header.Set("ka-tgt", tgt)
	}
	req.Header.Set("talk-language", "ko")
	req.Header.Set("talk-agent", tgtAgent)
	req.Header.Set("Referer", talkboardReferer)
	req.Header.Set("User-Agent", kakaoWebUserAgent)

	resp, err := c.webSession().httpClient().Do(req)
	if err != nil {
		return 0, nil, fmt.Errorf("do request: %w", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, talkboardMaxBody))
	if err != nil {
		return 0, nil, fmt.Errorf("read response: %w", err)
	}
	return resp.StatusCode, body, nil
}

func talkboardGet(ctx context.Context, c clientAPI, rawURL string) ([]byte, error) {
	status, body, err := talkboardDo(ctx, c, http.MethodGet, rawURL, "")
	if err != nil {
		return nil, err
	}
	if status != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d", status)
	}
	return body, nil
}

func (ch *Channel) ShareNotice(ctx context.Context, postID string) error {
	postID = strings.TrimSpace(postID)
	if postID == "" {
		return fmt.Errorf("%w: chat %d: empty post id", ErrTalkboardShare, ch.ID)
	}
	_, err := callChannel(orBackground(ctx), ch, func(ctx context.Context, c clientAPI) (struct{}, error) {
		if c.webSession().hasSession() {
			err := shareTalkboard(ctx, c, ch.ID, postID, "")
			if err == nil || !errors.Is(err, ErrTalkboardUnauthorized) {
				return struct{}{}, err
			}
			c.webSession().resetSession()
		}
		var lastErr error
		for attempt := 0; attempt < 2; attempt++ {
			tgt, err := c.getTGT(ctx)
			if err != nil {
				return struct{}{}, err
			}
			lastErr = shareTalkboard(ctx, c, ch.ID, postID, tgt)
			if lastErr == nil || !errors.Is(lastErr, ErrTalkboardUnauthorized) || ctx.Err() != nil {
				return struct{}{}, lastErr
			}
		}
		return struct{}{}, lastErr
	})
	if err != nil {
		return fmt.Errorf("talkboard share chat %d: %w", ch.ID, err)
	}
	return nil
}

func shareTalkboard(ctx context.Context, c clientAPI, chatID int64, postID, tgt string) error {
	shareURL := c.webSession().boardShareURL()
	if shareURL == "" {
		shareURL = defaultTalkboardShareURL
	}
	status, body, err := talkboardDo(ctx, c, http.MethodPost,
		fmt.Sprintf(shareURL, chatID, url.PathEscape(postID)), tgt)
	if err != nil {
		return err
	}
	switch status {
	case http.StatusOK:
	case http.StatusUnauthorized, http.StatusForbidden:
		return fmt.Errorf("%w: HTTP %d", ErrTalkboardUnauthorized, status)
	default:
		return fmt.Errorf("%w: HTTP %d", ErrTalkboardShare, status)
	}
	var res struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	}
	if err := jsonv2.Unmarshal(body, &res, jsonUnmarshalOptions); err != nil {
		return fmt.Errorf("%w: decode response: %w", ErrTalkboardShare, err)
	}
	switch {
	case res.Code == codeTalkboardUnauthorized:
		return fmt.Errorf("%w: code %d", ErrTalkboardUnauthorized, res.Code)
	case res.Code != 0:
		return fmt.Errorf("%w: code %d: %s", ErrTalkboardShare, res.Code, strings.TrimSpace(res.Message))
	}
	return nil
}
