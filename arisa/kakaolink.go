package arisa

// KakaoLink client implemented referencing https://github.com/huni-ee/nazu

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	jsonv2 "encoding/json/v2"
)

const (
	KakaoLinkTalkVersion = "26.10.1"
	KakaoLinkAndroidSDK  = 34

	kakaoLinkTimeout = 2 * time.Minute

	kakaoLinkWebViewUA = "Mozilla/5.0 (Linux; Android 14; SM-S908N Build/UP1A.231005.007; wv) " +
		"AppleWebKit/537.36 (KHTML, like Gecko) Version/4.0 " +
		"Chrome/126.0.6478.134 Mobile Safari/537.36"
)

var (
	ErrKakaoLinkNotInitialized   = errors.New("arisa: kakaolink is not initialized")
	ErrKakaoLinkLogin            = errors.New("arisa: kakaolink login failed")
	ErrKakaoLink2FA              = errors.New("arisa: kakaolink two-factor authentication failed")
	ErrKakaoLinkReceiverNotFound = errors.New("arisa: kakaolink receiver not found")
	ErrKakaoLinkSend             = errors.New("arisa: kakaolink send failed")
)

type KakaoLinkSearchFrom string

const (
	KakaoLinkSearchAll       KakaoLinkSearchFrom = "ALL"
	KakaoLinkSearchFriends   KakaoLinkSearchFrom = "FRIENDS"
	KakaoLinkSearchChatRooms KakaoLinkSearchFrom = "CHATROOMS"
)

type KakaoLinkSearchRoomType string

const (
	KakaoLinkRoomAll           KakaoLinkSearchRoomType = "ALL"
	KakaoLinkRoomOpenMultiChat KakaoLinkSearchRoomType = "OpenMultiChat"
	KakaoLinkRoomMultiChat     KakaoLinkSearchRoomType = "MultiChat"
	KakaoLinkRoomDirectChat    KakaoLinkSearchRoomType = "DirectChat"
)

type kakaoLinkSendConfig struct {
	ctx            context.Context
	searchExact    bool
	searchFrom     KakaoLinkSearchFrom
	searchRoomType KakaoLinkSearchRoomType
}

type KakaoLinkSendOption interface {
	applyKakaoLinkSend(*kakaoLinkSendConfig)
}

type kakaoLinkSearchExactOption bool

func (o kakaoLinkSearchExactOption) applyKakaoLinkSend(c *kakaoLinkSendConfig) {
	c.searchExact = bool(o)
}

func WithKakaoLinkSearchExact(exact bool) KakaoLinkSendOption {
	return kakaoLinkSearchExactOption(exact)
}

type kakaoLinkSearchFromOption KakaoLinkSearchFrom

func (o kakaoLinkSearchFromOption) applyKakaoLinkSend(c *kakaoLinkSendConfig) {
	c.searchFrom = KakaoLinkSearchFrom(o)
}

func WithKakaoLinkSearchFrom(from KakaoLinkSearchFrom) KakaoLinkSendOption {
	return kakaoLinkSearchFromOption(from)
}

type kakaoLinkSearchRoomTypeOption KakaoLinkSearchRoomType

func (o kakaoLinkSearchRoomTypeOption) applyKakaoLinkSend(c *kakaoLinkSendConfig) {
	c.searchRoomType = KakaoLinkSearchRoomType(o)
}

func WithKakaoLinkSearchRoomType(roomType KakaoLinkSearchRoomType) KakaoLinkSendOption {
	return kakaoLinkSearchRoomTypeOption(roomType)
}

type KakaoLink struct {
	client *Client
	appKey string
	origin string

	mu        sync.Mutex
	sendMu    sync.Mutex
	sessionMu sync.RWMutex
	ready     bool
	http      *http.Client
}

func (c *Client) KakaoLink(appKey, origin string) *KakaoLink {
	k := &KakaoLink{client: c, appKey: appKey, origin: origin}
	k.resetSession()
	return k
}

func (b *Bot) KakaoLink(appKey, origin string) *KakaoLink {
	if b == nil {
		return nil
	}
	return b.client.KakaoLink(appKey, origin)
}

func (c *Client) kakaoLink(appKey, origin string) *KakaoLink {
	key := appKey + "\x00" + origin
	c.kakaoMu.Lock()
	defer c.kakaoMu.Unlock()
	if c.kakao == nil {
		c.kakao = make(map[string]*KakaoLink)
	}
	if k := c.kakao[key]; k != nil {
		return k
	}
	k := c.KakaoLink(appKey, origin)
	c.kakao[key] = k
	return k
}

func (k *KakaoLink) resetSession() {
	jar, _ := cookiejar.New(nil)
	session := &http.Client{Jar: jar, Timeout: 60 * time.Second}
	k.sessionMu.Lock()
	k.http = session
	k.sessionMu.Unlock()
}

func (k *KakaoLink) Init(opts ...CallOption) error {
	if k == nil {
		return fmt.Errorf("arisa: kakaolink is nil")
	}
	cfg := newCallConfig(opts)
	ctx := cfg.context(nil)

	k.mu.Lock()
	defer k.mu.Unlock()
	if k.ready {
		return nil
	}
	if err := k.login(ctx); err != nil {
		return err
	}
	k.ready = true
	return nil
}

func (k *KakaoLink) Send(receiverName string, templateID int64, templateArgs map[string]any, opts ...KakaoLinkSendOption) error {
	if k == nil {
		return fmt.Errorf("arisa: kakaolink is nil")
	}

	k.mu.Lock()
	ready := k.ready
	k.mu.Unlock()
	if !ready {
		return ErrKakaoLinkNotInitialized
	}

	cfg := kakaoLinkSendConfig{
		searchExact:    true,
		searchFrom:     KakaoLinkSearchAll,
		searchRoomType: KakaoLinkRoomAll,
	}
	for _, opt := range opts {
		if opt != nil {
			opt.applyKakaoLinkSend(&cfg)
		}
	}
	ctx := orBackground(cfg.ctx)
	if strings.TrimSpace(receiverName) == "" {
		return fmt.Errorf("%w: receiver name is empty", ErrKakaoLinkReceiverNotFound)
	}

	k.sendMu.Lock()
	defer k.sendMu.Unlock()

	picker, err := k.getPickerData(ctx, k.appKey, k.getKa(k.origin), templateID, templateArgs)
	if err != nil {
		return err
	}
	if picker.Checksum == "" || picker.CSRFToken == "" || picker.ShortKey == "" {
		return fmt.Errorf("%w: picker data is incomplete", ErrKakaoLinkSend)
	}

	receiver, err := findKakaoLinkReceiver(receiverName, picker, cfg)
	if err != nil {
		return err
	}
	return k.sendPicker(ctx, k.appKey, picker.ShortKey, picker.Checksum, picker.CSRFToken, receiver)
}

func (ch *Channel) SendKakaoLink(appKey, origin string, templateID int64, templateArgs map[string]any, opts ...KakaoLinkSendOption) error {
	if ch == nil {
		return ErrNilChannel
	}
	if ch.client == nil {
		return ErrChannelNoClient
	}
	ctx, cancel := context.WithTimeout(context.Background(), kakaoLinkTimeout)
	defer cancel()
	k := ch.client.kakaoLink(appKey, origin)
	if err := k.Init(WithContext(ctx)); err != nil {
		return err
	}
	return k.Send(ch.Name, templateID, templateArgs, append(opts, WithContext(ctx))...)
}

type kakaoLinkPickerData struct {
	Checksum  string           `json:"checksum"`
	CSRFToken string           `json:"csrfToken"`
	ShortKey  string           `json:"shortKey"`
	Chats     []map[string]any `json:"chats"`
	Friends   []map[string]any `json:"friends"`
}

func findKakaoLinkReceiver(name string, picker *kakaoLinkPickerData, cfg kakaoLinkSendConfig) (map[string]any, error) {
	receivers := make([]map[string]any, 0, len(picker.Chats)+len(picker.Friends))
	if cfg.searchFrom == KakaoLinkSearchAll || cfg.searchFrom == KakaoLinkSearchChatRooms {
		receivers = append(receivers, picker.Chats...)
	}
	if cfg.searchFrom == KakaoLinkSearchAll || cfg.searchFrom == KakaoLinkSearchFriends {
		receivers = append(receivers, picker.Friends...)
	}

	for _, receiver := range receivers {
		chatType, _ := receiver["chat_room_type"].(string)
		if chatType != "" && cfg.searchRoomType != KakaoLinkRoomAll && string(cfg.searchRoomType) != chatType {
			continue
		}
		title, _ := receiver["title"].(string)
		if title == "" {
			title, _ = receiver["profile_nickname"].(string)
		}
		if cfg.searchExact {
			if title == name {
				return receiver, nil
			}
		} else if strings.Contains(title, name) {
			return receiver, nil
		}
	}
	return nil, fmt.Errorf("%w: %s", ErrKakaoLinkReceiverNotFound, name)
}

func (k *KakaoLink) login(ctx context.Context) error {
	if k.client == nil {
		return fmt.Errorf("%w: arisa client is not initialized", ErrKakaoLinkLogin)
	}
	cred, err := k.client.GetCredential(ctx)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrKakaoLinkLogin, err)
	}
	authorization := cred.Authorization
	if authorization == "" {
		authorization = cred.AccessToken + "-" + cred.DeviceUUID
	}

	k.resetSession()
	tgtToken, err := k.getTgtToken(ctx, authorization)
	if err != nil {
		return err
	}
	return k.submitTgtToken(ctx, tgtToken)
}

func (k *KakaoLink) getTgtToken(ctx context.Context, authorization string) (string, error) {
	form := url.Values{}
	form.Set("key_type", "talk_session_info")
	form.Set("key", authorization)
	form.Set("referer", "talk")

	headers := map[string]string{
		"A":             "android/" + KakaoLinkTalkVersion + "/ko",
		"C":             newUUID(),
		"User-Agent":    "KT/" + KakaoLinkTalkVersion + " An/14 ko",
		"Authorization": authorization,
	}

	body, _, _, err := k.request(ctx, http.MethodPost, "https://api-account.kakao.com/v1/auth/tgt", form, nil, headers, 0)
	if err != nil {
		return "", fmt.Errorf("%w: %w", ErrKakaoLinkLogin, err)
	}

	var res struct {
		Code  int    `json:"code"`
		Token string `json:"token"`
	}
	if err := jsonv2.Unmarshal(body, &res, jsonUnmarshalOptions); err != nil {
		return "", fmt.Errorf("%w: decode tgt response: %w", ErrKakaoLinkLogin, err)
	}
	if res.Code != 0 || res.Token == "" {
		return "", fmt.Errorf("%w: tgt code %d", ErrKakaoLinkLogin, res.Code)
	}
	return res.Token, nil
}

func (k *KakaoLink) submitTgtToken(ctx context.Context, tgtToken string) error {
	headers := k.webHeaders()
	headers["ka-tgt"] = tgtToken

	_, _, status, err := k.request(ctx, http.MethodGet, "https://e.kakao.com", nil, nil, headers, 10)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrKakaoLinkLogin, err)
	}
	if status < 200 || status >= 300 {
		return fmt.Errorf("%w: tgt submit status %d", ErrKakaoLinkLogin, status)
	}
	return nil
}

func (k *KakaoLink) getPickerData(ctx context.Context, appKey, ka string, templateID int64, templateArgs map[string]any) (*kakaoLinkPickerData, error) {
	if templateArgs == nil {
		templateArgs = map[string]any{}
	}
	validation, err := jsonv2.Marshal(map[string]any{
		"link_ver":      "4.0",
		"template_id":   templateID,
		"template_args": templateArgs,
	}, jsonMarshalOptions)
	if err != nil {
		return nil, fmt.Errorf("%w: encode validation params: %w", ErrKakaoLinkSend, err)
	}

	form := url.Values{}
	form.Set("app_key", appKey)
	form.Set("ka", ka)
	form.Set("validation_action", "custom")
	form.Set("validation_params", string(validation))

	body, finalURL, status, err := k.request(ctx, http.MethodPost, "https://sharer.kakao.com/picker/link", form, nil, k.webHeaders(), 20)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrKakaoLinkSend, err)
	}
	if status >= 400 {
		return nil, fmt.Errorf("%w: picker status %d", ErrKakaoLinkSend, status)
	}

	if strings.HasPrefix(finalURL.Path, "/login") {
		continueURL := finalURL.Query().Get("continue")
		if continueURL == "" {
			return nil, fmt.Errorf("%w: login redirect without continue url", ErrKakaoLinkLogin)
		}
		if err := k.login(ctx); err != nil {
			return nil, err
		}
		body, finalURL, status, err = k.request(ctx, http.MethodGet, continueURL, nil, nil, k.webHeaders(), 20)
		if err != nil {
			return nil, fmt.Errorf("%w: %w", ErrKakaoLinkSend, err)
		}
		if status >= 400 {
			return nil, fmt.Errorf("%w: picker status %d", ErrKakaoLinkSend, status)
		}
	}

	if strings.HasPrefix(finalURL.Path, "/talk_tms_auth/service") {
		continueURL, err := k.solveTwoFactorAuth(ctx, string(body))
		if err != nil {
			return nil, err
		}
		body, finalURL, status, err = k.request(ctx, http.MethodGet, continueURL, nil, nil, k.webHeaders(), 20)
		if err != nil {
			return nil, fmt.Errorf("%w: %w", ErrKakaoLinkSend, err)
		}
		if status >= 400 {
			return nil, fmt.Errorf("%w: picker status %d", ErrKakaoLinkSend, status)
		}
	}

	encoded, err := extractKakaoLinkServerData(string(body))
	if err != nil {
		return nil, err
	}
	raw, err := base64.RawURLEncoding.DecodeString(strings.TrimRight(encoded, "="))
	if err != nil {
		return nil, fmt.Errorf("%w: decode server data: %w", ErrKakaoLinkSend, err)
	}

	var payload struct {
		Data kakaoLinkPickerData `json:"data"`
	}
	if err := jsonv2.Unmarshal(raw, &payload, jsonUnmarshalOptions); err != nil {
		return nil, fmt.Errorf("%w: decode picker data: %w", ErrKakaoLinkSend, err)
	}
	return &payload.Data, nil
}

func extractKakaoLinkServerData(html string) (string, error) {
	markers := []string{
		`window.serverData = "`,
		`window.serverData="`,
		`window.serverData = '`,
		`window.serverData='`,
	}
	for _, marker := range markers {
		idx := strings.Index(html, marker)
		if idx < 0 {
			continue
		}
		quote := marker[len(marker)-1]
		rest := html[idx+len(marker):]
		if end := strings.IndexByte(rest, quote); end >= 0 {
			return rest[:end], nil
		}
	}
	return "", fmt.Errorf("%w: server data not found", ErrKakaoLinkSend)
}

func (k *KakaoLink) solveTwoFactorAuth(ctx context.Context, html string) (string, error) {
	const nextMarker = `<script id="__NEXT_DATA__" type="application/json">`
	idx := strings.Index(html, nextMarker)
	if idx < 0 {
		return "", fmt.Errorf("%w: next data not found", ErrKakaoLink2FA)
	}
	rest := html[idx+len(nextMarker):]
	end := strings.Index(rest, "</script>")
	if end < 0 {
		return "", fmt.Errorf("%w: next data is not closed", ErrKakaoLink2FA)
	}

	var next struct {
		Props struct {
			PageProps struct {
				PageContext struct {
					Context struct {
						Token       string `json:"token"`
						ContinueURL string `json:"continueUrl"`
					} `json:"context"`
					CommonContext struct {
						CSRF string `json:"_csrf"`
					} `json:"commonContext"`
				} `json:"pageContext"`
			} `json:"pageProps"`
		} `json:"props"`
	}
	if err := jsonv2.Unmarshal([]byte(strings.TrimSpace(rest[:end])), &next, jsonUnmarshalOptions); err != nil {
		return "", fmt.Errorf("%w: decode next data: %w", ErrKakaoLink2FA, err)
	}

	pageContext := next.Props.PageProps.PageContext
	token := pageContext.Context.Token
	continueURL := pageContext.Context.ContinueURL
	csrf := pageContext.CommonContext.CSRF
	if token == "" || continueURL == "" || csrf == "" {
		return "", fmt.Errorf("%w: missing token, continue url, or csrf", ErrKakaoLink2FA)
	}

	if err := k.confirmToken(ctx, token); err != nil {
		return "", err
	}

	pollBody, err := jsonv2.Marshal(map[string]string{"_csrf": csrf, "token": token}, jsonMarshalOptions)
	if err != nil {
		return "", fmt.Errorf("%w: encode poll body: %w", ErrKakaoLink2FA, err)
	}
	data, _, status, err := k.request(ctx, http.MethodPost, "https://accounts.kakao.com/api/v2/talk_tms_auth/poll_from_service.json", nil, pollBody, k.webHeaders(), 0)
	if err != nil {
		return "", fmt.Errorf("%w: %w", ErrKakaoLink2FA, err)
	}
	if status >= 400 {
		return "", fmt.Errorf("%w: poll status %d", ErrKakaoLink2FA, status)
	}
	var poll struct {
		Status *int `json:"status"`
	}
	if err := jsonv2.Unmarshal(data, &poll, jsonUnmarshalOptions); err != nil {
		return "", fmt.Errorf("%w: decode poll response: %w", ErrKakaoLink2FA, err)
	}
	if poll.Status == nil {
		return "", fmt.Errorf("%w: poll status missing", ErrKakaoLink2FA)
	}
	if *poll.Status != 0 {
		return "", fmt.Errorf("%w: poll status %d", ErrKakaoLink2FA, *poll.Status)
	}
	return continueURL, nil
}

func (k *KakaoLink) confirmToken(ctx context.Context, twoFactorToken string) error {
	query := url.Values{}
	query.Set("os", "android")
	query.Set("country_iso", "KR")
	query.Set("lang", "ko")
	query.Set("v", KakaoLinkTalkVersion)
	query.Set("os_version", strconv.Itoa(KakaoLinkAndroidSDK))
	query.Set("page", "additional_auth_with_token")
	query.Set("additional_auth_token", twoFactorToken)
	query.Set("close_on_completion", "true")
	query.Set("talk_tms_auth_type", "from_service")

	data, _, _, err := k.request(ctx, http.MethodGet, "https://auth.kakao.com/fa/main.html?"+query.Encode(), nil, nil, k.webHeaders(), 10)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrKakaoLink2FA, err)
	}
	html := string(data)

	csrf, ok := betweenKakaoLink(html, `<meta name="csrf-token" content="`, `"`)
	if !ok {
		return fmt.Errorf("%w: csrf not found", ErrKakaoLink2FA)
	}
	options, ok := betweenKakaoLink(html, "var options =", "new PageBuilder()")
	if !ok {
		return fmt.Errorf("%w: options not found", ErrKakaoLink2FA)
	}
	options = strings.Trim(strings.TrimSpace(options), "; \t\r\n")

	var parsed struct {
		ClientID            string `json:"client_id"`
		AdditionalAuthToken string `json:"additionalAuthToken"`
	}
	if err := jsonv2.Unmarshal([]byte(options), &parsed, jsonUnmarshalOptions); err != nil {
		return fmt.Errorf("%w: decode options: %w", ErrKakaoLink2FA, err)
	}

	form := url.Values{}
	form.Set("client_id", parsed.ClientID)
	form.Set("lang", "ko")
	form.Set("os", "android")
	form.Set("v", KakaoLinkTalkVersion)
	form.Set("webview_v", "2")
	form.Set("token", parsed.AdditionalAuthToken)
	form.Set("talk_tms_auth_type", "from_service")
	form.Set("authenticity_token", csrf)

	body, _, status, err := k.request(ctx, http.MethodPost, "https://auth.kakao.com/talk_tms_auth/confirm_token.json", form, nil, k.webHeaders(), 0)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrKakaoLink2FA, err)
	}
	if status >= 400 {
		return fmt.Errorf("%w: confirm status %d", ErrKakaoLink2FA, status)
	}
	var confirmed struct {
		Status *int `json:"status"`
	}
	if err := jsonv2.Unmarshal(body, &confirmed, jsonUnmarshalOptions); err != nil {
		return fmt.Errorf("%w: decode confirm response: %w", ErrKakaoLink2FA, err)
	}
	if confirmed.Status != nil && *confirmed.Status != 0 {
		return fmt.Errorf("%w: confirm status %d", ErrKakaoLink2FA, *confirmed.Status)
	}
	return nil
}

func betweenKakaoLink(s, start, end string) (string, bool) {
	i := strings.Index(s, start)
	if i < 0 {
		return "", false
	}
	rest := s[i+len(start):]
	j := strings.Index(rest, end)
	if j < 0 {
		return "", false
	}
	return rest[:j], true
}

func (k *KakaoLink) sendPicker(ctx context.Context, appKey, shortKey, checksum, csrf string, receiver map[string]any) error {
	receiverJSON, err := jsonv2.Marshal(receiver, jsonMarshalOptions)
	if err != nil {
		return fmt.Errorf("%w: encode receiver: %w", ErrKakaoLinkSend, err)
	}
	encoded := base64.RawURLEncoding.EncodeToString(receiverJSON)
	if pad := (4 - len(encoded)%4) % 4; pad > 0 {
		encoded += strings.Repeat("=", pad)
	}

	form := url.Values{}
	form.Set("app_key", appKey)
	form.Set("short_key", shortKey)
	form.Set("checksum", checksum)
	form.Set("_csrf", csrf)
	form.Set("receiver", encoded)

	_, _, status, err := k.request(ctx, http.MethodPost, "https://sharer.kakao.com/picker/send", form, nil, k.webHeaders(), 0)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrKakaoLinkSend, err)
	}
	if status < 200 || status >= 300 {
		return fmt.Errorf("%w: status %d", ErrKakaoLinkSend, status)
	}
	return nil
}

func (k *KakaoLink) request(ctx context.Context, method, rawURL string, form url.Values, jsonBody []byte, headers map[string]string, maxRedirects int) ([]byte, *url.URL, int, error) {
	var body io.Reader
	switch {
	case form != nil:
		body = strings.NewReader(form.Encode())
	case jsonBody != nil:
		body = strings.NewReader(string(jsonBody))
	}

	req, err := http.NewRequestWithContext(ctx, method, rawURL, body)
	if err != nil {
		return nil, nil, 0, err
	}
	if form != nil {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	if jsonBody != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for key, value := range headers {
		req.Header.Set(key, value)
	}

	client := http.Client{Timeout: 60 * time.Second}
	k.sessionMu.RLock()
	if k.http != nil {
		client = *k.http
	}
	k.sessionMu.RUnlock()
	finalURL := req.URL
	client.CheckRedirect = func(r *http.Request, via []*http.Request) error {
		finalURL = r.URL
		if len(via) >= maxRedirects {
			return http.ErrUseLastResponse
		}
		return nil
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, finalURL, 0, err
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(io.LimitReader(resp.Body, 16<<20))
	if err != nil {
		return nil, finalURL, resp.StatusCode, err
	}
	return data, finalURL, resp.StatusCode, nil
}

func (k *KakaoLink) getKa(origin string) string {
	return "sdk/2.8.3 os/javascript sdk_type/javascript lang/ko-KR device/Linux_x86_64 origin/" + quoteKakaoLink(origin)
}

func (k *KakaoLink) webHeaders() map[string]string {
	return map[string]string{
		"User-Agent":       kakaoLinkWebViewUA + " KAKAOTALK/" + KakaoLinkTalkVersion + " (INAPP)",
		"X-Requested-With": "com.kakao.talk",
	}
}

func quoteKakaoLink(value string) string {
	quoted := url.QueryEscape(value)
	quoted = strings.ReplaceAll(quoted, "+", "%20")
	quoted = strings.ReplaceAll(quoted, "%2F", "/")
	return quoted
}

func newUUID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "00000000-0000-4000-8000-000000000000"
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}
