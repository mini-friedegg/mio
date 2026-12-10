package arisa

// 톡보드(게시판/공지) 글을 채팅방에 공유한다. 서버가 글 원문에서 카드를 만들어
// type=100 universal bubble 로 방에 넣는다. 클라이언트는 글 id 만 넘긴다.

import (
	"context"
	jsonv2 "encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

var (
	// 테스트에서 httptest 로 바꿔 끼울 수 있게 변수로 둔다.
	talkboardShareURL = "https://talkboard.kakao.com/web/chats/%d/posts/%s/share"
)

const (
	talkboardTimeout = 15 * time.Second
	talkboardMaxBody = 1 << 16
	talkboardAgent   = "android/" + KakaoLinkTalkVersion + "/ko"
	talkboardReferer = "https://talkboard.kakao.com/"

	// 쿠키나 TGT 가 거부될 때 서버가 주는 코드.
	codeTalkboardUnauthorized = 950
)

var (
	// ErrTalkboardShare 는 톡보드 공유 실패를 나타낸다.
	ErrTalkboardShare = errors.New("arisa: talkboard share failed")

	errTalkboardUnauthorized = errors.New("talkboard unauthorized")
)

// ShareNotice 는 톡보드 글(공지/게시글)을 이 채널에 공유한다.
// 쿠키 세션이 있으면 쿠키로 1호출, 없으면 TGT 를 ka-tgt 헤더로 실어 1호출(총 2호출)로 끝낸다.
func (ch *Channel) ShareNotice(ctx context.Context, postID string) error {
	postID = strings.TrimSpace(postID)
	if postID == "" {
		return fmt.Errorf("%w: post id is empty", ErrTalkboardShare)
	}
	_, err := callChannel(orBackground(ctx), ch, func(ctx context.Context, c *Client) (struct{}, error) {
		return struct{}{}, shareNotice(ctx, c, ch.ID, postID)
	})
	return err
}

func shareNotice(ctx context.Context, c *Client, chatID int64, postID string) error {
	// 1) 살아 있는 세션이 있으면 쿠키로 한 번에 보낸다.
	if c.hasWebSession() {
		err := shareTalkboard(ctx, c, chatID, postID, "")
		switch {
		case err == nil:
			return nil
		case errors.Is(err, errTalkboardUnauthorized):
			c.resetWebSession() // 죽은 쿠키는 버리고 아래 TGT 경로로
		default:
			return err
		}
	}

	// 2) TGT 는 1회용이라 경합·만료로 한 번 튕길 수 있다. 그때만 새로 발급해 한 번 더 쏜다.
	var lastErr error
	for attempt := 0; attempt < 2; attempt++ {
		tgt, err := c.getTGT(ctx)
		if err != nil {
			return fmt.Errorf("%w: %w", ErrTalkboardShare, err)
		}
		lastErr = shareTalkboard(ctx, c, chatID, postID, tgt)
		if lastErr == nil {
			return nil
		}
		if !errors.Is(lastErr, errTalkboardUnauthorized) || ctx.Err() != nil {
			return lastErr
		}
	}
	return lastErr
}

// shareTalkboard 는 본문 없이 글 id 만 넘겨 서버가 카드를 만들게 한다.
// tgt 가 있으면 ka-tgt 헤더로, 없으면 쿠키 jar 로 인증한다.
func shareTalkboard(ctx context.Context, c *Client, chatID int64, postID string, tgt string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		fmt.Sprintf(talkboardShareURL, chatID, url.PathEscape(postID)), nil)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrTalkboardShare, err)
	}
	if tgt != "" {
		req.Header.Set("ka-tgt", tgt)
	}
	req.Header.Set("talk-language", "ko")
	req.Header.Set("talk-agent", talkboardAgent)
	req.Header.Set("Referer", talkboardReferer)
	req.Header.Set("User-Agent", kakaoWebUserAgent)

	resp, err := c.webHTTP().Do(req)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrTalkboardShare, err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, talkboardMaxBody))
	if err != nil {
		return fmt.Errorf("%w: %w", ErrTalkboardShare, err)
	}
	if resp.StatusCode == http.StatusUnauthorized {
		return fmt.Errorf("%w: %w (status 401)", ErrTalkboardShare, errTalkboardUnauthorized)
	}
	if resp.StatusCode == http.StatusTooManyRequests {
		return fmt.Errorf("%w: rate limited (status 429)", ErrTalkboardShare)
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%w: status %d", ErrTalkboardShare, resp.StatusCode)
	}

	var res struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	}
	if err := jsonv2.Unmarshal(body, &res, jsonUnmarshalOptions); err != nil {
		return fmt.Errorf("%w: decode response", ErrTalkboardShare)
	}
	if res.Code == codeTalkboardUnauthorized {
		return fmt.Errorf("%w: %w (code %d)", ErrTalkboardShare, errTalkboardUnauthorized, res.Code)
	}
	if res.Code != 0 {
		return fmt.Errorf("%w: code %d %s", ErrTalkboardShare, res.Code, strings.TrimSpace(res.Message))
	}
	return nil
}
