package arisa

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
	webSessionBootstrapURL = "https://sharer.kakao.com/picker/link"
	webSessionProbe        = mustParseURL("https://talkboard.kakao.com/")
)

const (
	webSessionTimeout = 20 * time.Second
	webSessionCookie  = "_kawlt"
	webSessionMaxBody = 1 << 16
	kakaoWebUserAgent = "Mozilla/5.0 (Linux; Android 14; SM-S908N Build/UP1A.231005.007; wv) " +
		"AppleWebKit/537.36 (KHTML, like Gecko) Version/4.0 Chrome/126.0.6478.134 Mobile Safari/537.36"
)

// ErrWebSession reports that no usable web session is available.
var ErrWebSession = errors.New("web session unavailable")

func (c *Client) webHTTP() *http.Client {
	c.webMu.Lock()
	defer c.webMu.Unlock()
	if c.web == nil {
		c.web = newWebClient()
	}
	return c.web
}

func (c *Client) resetWebSession() {
	c.webMu.Lock()
	c.web = newWebClient()
	c.webMu.Unlock()
}

func newWebClient() *http.Client {
	jar, _ := cookiejar.New(nil)
	return &http.Client{Jar: jar, Timeout: webSessionTimeout}
}

func (c *Client) hasWebSession() bool {
	jar := c.webHTTP().Jar
	if jar == nil {
		return false
	}
	for _, cookie := range jar.Cookies(webSessionProbe) {
		if cookie.Name == webSessionCookie && cookie.Value != "" {
			return true
		}
	}
	return false
}

func (c *Client) ensureWebSession(ctx context.Context) error {
	if c.hasWebSession() {
		return nil
	}
	tgt, err := c.getTGT(ctx)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrWebSession, err)
	}
	return c.bootstrapWebSession(ctx, tgt)
}

func (c *Client) bootstrapWebSession(ctx context.Context, tgt string) error {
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
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, webSessionMaxBody))
	resp.Body.Close()

	if !c.hasWebSession() {
		return fmt.Errorf("%w: no cookie after bootstrap (status %d)", ErrWebSession, resp.StatusCode)
	}
	return nil
}

// GetWebCookies returns the .kakao.com session cookies shared by kakaolink and talkboard.
func (b *Bot) GetWebCookies(ctx context.Context) ([]*http.Cookie, error) {
	if b == nil || b.client == nil {
		return nil, ErrNoClient
	}
	if err := b.client.ensureWebSession(ctx); err != nil {
		return nil, err
	}
	return b.client.webHTTP().Jar.Cookies(webSessionProbe), nil
}

func mustParseURL(raw string) *url.URL {
	u, err := url.Parse(raw)
	if err != nil {
		panic(err)
	}
	return u
}
