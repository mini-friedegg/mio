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
	"time"
)

func defaultTGTClient() *http.Client {
	return &http.Client{Timeout: 10 * time.Second}
}

const (
	tgtEndpoint  = "https://api-account.kakao.com/v1/auth/tgt"
	tgtMaxBody   = 1 << 16
	tgtKeyType   = "talk_session_info"
	tgtReferer   = "talk"
	tgtAgent     = "android/" + KakaoLinkTalkVersion + "/ko"
	tgtUserAgent = "KT/" + KakaoLinkTalkVersion + " An/14 ko"
)

var ErrTGT = errors.New("cannot get tgt")

func (c *Client) getTGT(ctx context.Context) (string, error) {
	cred, err := c.GetCredential(ctx)
	if err != nil {
		return "", fmt.Errorf("%w: %w", ErrTGT, err)
	}
	if cred == nil || cred.AccessToken == "" || cred.DeviceUUID == "" {
		return "", fmt.Errorf("%w: credential is incomplete", ErrTGT)
	}
	return c.requestTGT(ctx, cred.AccessToken+"-"+cred.DeviceUUID)
}

func (c *Client) requestTGT(ctx context.Context, auth string) (string, error) {
	if strings.TrimSpace(auth) == "" {
		return "", fmt.Errorf("%w: empty authorization", ErrTGT)
	}
	form := url.Values{
		"key_type": {tgtKeyType},
		"key":      {auth},
		"referer":  {tgtReferer},
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, tgtEndpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return "", fmt.Errorf("%w: %w", ErrTGT, err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("A", tgtAgent)
	req.Header.Set("C", newUUID())
	req.Header.Set("Authorization", auth)
	req.Header.Set("User-Agent", tgtUserAgent)

	hc := c.webSession().tgtClient()
	if hc == nil {
		hc = defaultTGTClient()
	}
	resp, err := hc.Do(req)
	if err != nil {
		return "", fmt.Errorf("%w: %w", ErrTGT, err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, tgtMaxBody))
	if err != nil {
		return "", fmt.Errorf("%w: %w", ErrTGT, err)
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("%w: HTTP %d", ErrTGT, resp.StatusCode)
	}
	var res struct {
		Code    int    `json:"code"`
		Token   string `json:"token"`
		Message string `json:"message"`
	}
	if err := jsonv2.Unmarshal(body, &res, jsonUnmarshalOptions); err != nil {
		return "", fmt.Errorf("%w: decode response: %w", ErrTGT, err)
	}
	if res.Code != 0 || res.Token == "" {
		return "", fmt.Errorf("%w: code %d: %q", ErrTGT, res.Code, strings.TrimSpace(res.Message))
	}
	return res.Token, nil
}
