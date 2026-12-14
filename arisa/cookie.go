package arisa

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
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

var ErrWebSession = errors.New("web session unavailable")

func (c *Client) ensureWebSession(ctx context.Context) error {
	if c.webSession().hasSession() {
		return nil
	}
	tgt, err := c.getTGT(ctx)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrWebSession, err)
	}
	return c.webSession().bootstrapWebSession(ctx, tgt)
}

func (w *webClient) bootstrapWebSession(ctx context.Context, tgt string) error {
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

	resp, err := w.httpClient().Do(req)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrWebSession, err)
	}
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, webSessionMaxBody))
	resp.Body.Close()

	if !w.hasSession() {
		return fmt.Errorf("%w: no cookie after bootstrap (status %d)", ErrWebSession, resp.StatusCode)
	}
	return nil
}

func (b *Bot) GetWebCookies(ctx context.Context) ([]*http.Cookie, error) {
	if b == nil || b.client == nil {
		return nil, ErrNoClient
	}
	if err := b.client.ensureWebSession(ctx); err != nil {
		return nil, err
	}
	return b.client.webSession().httpClient().Jar.Cookies(webSessionProbe), nil
}

func mustParseURL(raw string) *url.URL {
	u, err := url.Parse(raw)
	if err != nil {
		panic(err)
	}
	return u
}
