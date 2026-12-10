package arisa

// 카카오 TGT(api-account 발급) 유틸. 카링 picker 와 톡보드 공유가 같이 쓴다.
//
// TGT 는 1회용이다. 같은 TGT 를 두 번 쓰면 두 번째부터 401 code 950 이 떨어진다.
// 그래서 캐시하지 않고 쓸 때마다 새로 발급한다.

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
	tgtEndpoint = "https://api-account.kakao.com/v1/auth/tgt"
	tgtHTTPClient = &http.Client{Timeout: tgtTimeout}
)

const (
	tgtTimeout   = 10 * time.Second
	tgtMaxBody   = 1 << 16
	tgtKeyType   = "talk_session_info"
	tgtReferer   = "talk"
	tgtAgent     = "android/" + KakaoLinkTalkVersion + "/ko"
	tgtUserAgent = "KT/" + KakaoLinkTalkVersion + " An/14 ko"
)

// ErrTGT 는 TGT 발급 실패를 나타낸다.
var ErrTGT = errors.New("arisa: tgt issue failed")

// getTGT 는 이 계정의 TGT 를 새로 발급한다. 카링·톡보드가 같이 쓰는 유일한 진입점이다.
func (c *Client) getTGT(ctx context.Context) (string, error) {
	if c == nil {
		return "", fmt.Errorf("%w: client is nil", ErrTGT)
	}
	cred, err := c.GetCredential(ctx)
	if err != nil {
		return "", fmt.Errorf("%w: %w", ErrTGT, err)
	}
	if cred == nil || cred.AccessToken == "" || cred.DeviceUUID == "" {
		return "", fmt.Errorf("%w: credential is incomplete", ErrTGT)
	}
	return c.requestTGT(ctx, cred.AccessToken+"-"+cred.DeviceUUID)
}

// requestTGT 는 자격증명 문자열만 받아 HTTP 로 TGT 를 발급한다.
func (c *Client) requestTGT(ctx context.Context, auth string) (string, error) {
	if strings.TrimSpace(auth) == "" {
		return "", fmt.Errorf("%w: authorization is empty", ErrTGT)
	}
	form := url.Values{}
	form.Set("key_type", tgtKeyType)
	form.Set("key", auth)
	form.Set("referer", tgtReferer)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, tgtEndpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return "", fmt.Errorf("%w: %w", ErrTGT, err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("A", tgtAgent)
	req.Header.Set("C", newUUID())
	req.Header.Set("Authorization", auth)
	req.Header.Set("User-Agent", tgtUserAgent)

	resp, err := tgtHTTPClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("%w: %w", ErrTGT, err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, tgtMaxBody))
	if err != nil {
		return "", fmt.Errorf("%w: %w", ErrTGT, err)
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("%w: status %d", ErrTGT, resp.StatusCode)
	}

	var res struct {
		Code    int    `json:"code"`
		Token   string `json:"token"`
		Message string `json:"message"`
	}
	if err := jsonv2.Unmarshal(body, &res, jsonUnmarshalOptions); err != nil {
		return "", fmt.Errorf("%w: decode response", ErrTGT)
	}
	if res.Code != 0 || res.Token == "" {
		return "", fmt.Errorf("%w: code %d %s", ErrTGT, res.Code, strings.TrimSpace(res.Message))
	}
	return res.Token, nil
}
