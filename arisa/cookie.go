package arisa

// 카카오 웹 세션(.kakao.com 쿠키) 유틸.
//
// 규칙: 세션 jar 는 Client.web 하나이고 카링·톡보드가 같이 쓴다.
// 부트스트랩 URL 도 카링과 같은 sharer.kakao.com/picker/link 하나만 쓴다.
//   - 카링은 자기 picker/link 요청이 Set-Cookie 를 심으므로 ensureWebSession 을 부르지 않는다.
//     (부르면 요청이 한 번 더 붙어 콜드가 4호출이 된다)
//   - 톡보드는 공유 API 가 쿠키를 주지 않으므로, 세션이 없을 때만 ensureWebSession 으로
//     같은 URL 을 한 번 때려 쿠키를 만든다. 이 요청은 파라미터가 없어 401 이지만 쿠키는 온다.
// TGT 는 1회용(tgt.go)이라 캐시하지 않고, 여기서는 쿠키만 재사용한다.
//
// 흐름을 코드로 옮기면 이렇다.
//
//	// 카링 (세션이 없을 때만 TGT 를 붙인다)
//	if !k.hasSharerSession() {
//	    tgt, _ := c.getTGT(ctx)
//	    headers["ka-tgt"] = tgt
//	}
//	k.request(ctx, POST, "/picker/link", ...) // 응답 Set-Cookie → Client.web jar
//	k.request(ctx, POST, "/picker/send", ...)
//
//	// 톡보드 (세션이 없을 때만 부트스트랩) — 카링과 같은 URL·같은 POST
//	if !c.hasWebSession() {
//	    tgt, _ := c.getTGT(ctx)
//	    c.bootstrapWebSession(ctx, tgt) // ka-tgt 붙여 picker/link 1회, 401 이어도 쿠키는 옴
//	}
//	shareTalkboard(ctx, c, chatID, postID) // 공유 1호출

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"strings"
	"time"
)

var (
	// 카링과 같은 URL. 첫 요청의 응답이 .kakao.com 쿠키(_kawlt 등)를 심는다.
	// 파라미터 없이 보내면 401 이지만 Set-Cookie 는 정상으로 온다.
	webSessionBootstrapURL = "https://sharer.kakao.com/picker/link"
	// 쿠키 확인에 쓰는 URL. 테스트에서 바꿔 끼운다.
	webSessionProbe = "https://talkboard.kakao.com/"
)



const (
	kakaoWebUserAgent = "Mozilla/5.0 (Linux; Android 14; SM-S908N Build/UP1A.231005.007; wv) " +
		"AppleWebKit/537.36 (KHTML, like Gecko) Version/4.0 Chrome/126.0.6478.134 Mobile Safari/537.36"

	webSessionTimeout = 20 * time.Second
	webSessionCookie  = "_kawlt"
)

// ErrWebSession 은 웹 세션 확보 실패를 나타낸다.
var ErrWebSession = errors.New("arisa: web session unavailable")

// webHTTP 는 .kakao.com 쿠키를 들고 있는 공용 웹 클라이언트를 돌려준다.
func (c *Client) webHTTP() *http.Client {
	c.webMu.Lock()
	defer c.webMu.Unlock()
	if c.web == nil {
		jar, _ := cookiejar.New(nil)
		c.web = &http.Client{Jar: jar, Timeout: webSessionTimeout}
	}
	return c.web
}

// resetWebSession 은 들고 있던 웹 쿠키를 버린다.
func (c *Client) resetWebSession() {
	c.webMu.Lock()
	defer c.webMu.Unlock()
	jar, _ := cookiejar.New(nil)
	c.web = &http.Client{Jar: jar, Timeout: webSessionTimeout}
}

// hasWebSession 은 .kakao.com 쿠키에 _kawlt 가 있는지 본다.
func (c *Client) hasWebSession() bool {
	client := c.webHTTP()
	if client == nil || client.Jar == nil {
		return false
	}
	u, err := url.Parse(webSessionProbe)
	if err != nil {
		return false
	}
	for _, cookie := range client.Jar.Cookies(u) {
		if cookie.Name == webSessionCookie && cookie.Value != "" {
			return true
		}
	}
	return false
}

// ensureWebSession 은 웹 쿠키가 없으면 TGT 로 한 번 부트스트랩한다.
func (c *Client) ensureWebSession(ctx context.Context) error {
	if c == nil {
		return fmt.Errorf("%w: client is nil", ErrWebSession)
	}
	if c.hasWebSession() {
		return nil
	}
	tgt, err := c.getTGT(ctx)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrWebSession, err)
	}
	return c.bootstrapWebSession(ctx, tgt)
}

// bootstrapWebSession 은 TGT 를 ka-tgt 로 실어 웹 쿠키를 받아 온다.
func (c *Client) bootstrapWebSession(ctx context.Context, tgt string) error {
	if c == nil {
		return fmt.Errorf("%w: client is nil", ErrWebSession)
	}
	if strings.TrimSpace(tgt) == "" {
		return fmt.Errorf("%w: tgt is empty", ErrWebSession)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, webSessionBootstrapURL, nil)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrWebSession, err)
	}
	req.Header.Set("ka-tgt", tgt)
	req.Header.Set("A", tgtAgent)
	req.Header.Set("User-Agent", kakaoWebUserAgent)

	resp, err := c.webHTTP().Do(req)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrWebSession, err)
	}
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, tgtMaxBody))
	resp.Body.Close()

	if !c.hasWebSession() {
		return fmt.Errorf("%w: no cookie after bootstrap (status %d)", ErrWebSession, resp.StatusCode)
	}
	return nil
}

// GetWebCookies 는 .kakao.com 웹 세션 쿠키를 돌려준다. 세션이 없으면 먼저 만든다.
// 카링(sharer)과 톡보드가 같이 쓰는 공용 jar 라서 이름에 특정 서비스를 넣지 않는다.
func (b *Bot) GetWebCookies(ctx context.Context) ([]*http.Cookie, error) {
	if b == nil || b.client == nil {
		return nil, ErrNoClient
	}
	if err := b.client.ensureWebSession(ctx); err != nil {
		return nil, err
	}
	u, err := url.Parse(webSessionProbe)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrWebSession, err)
	}
	return b.client.webHTTP().Jar.Cookies(u), nil
}
