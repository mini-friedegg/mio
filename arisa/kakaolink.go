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
	ErrKakaoLinkLogin            = errors.New("kakaolink login failed")
	ErrKakaoLink2FA              = errors.New("kakaolink two-factor authentication failed")
	ErrKakaoLinkReceiverNotFound = errors.New("kakaolink receiver not found")
	ErrKakaoLinkSend             = errors.New("kakaolink send failed")
	ErrKakaoLinkUnauthorized     = errors.New("kakaolink unauthorized")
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

	sendMu     sync.Mutex
	sharerBase string
}

func (c *Client) KakaoLink(appKey, origin string) *KakaoLink {
	return &KakaoLink{client: c, appKey: appKey, origin: origin}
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

// hasSharerSession 은 Client.web jar 의 _kawlt 를 본다.
// 세션이 없을 때만 TGT 를 ka-tgt 로 붙여 picker/link 를 부르고,
// 그 응답의 Set-Cookie 가 같은 jar 에 심긴다(톡보드와 공유).
func (k *KakaoLink) hasSharerSession() bool {
	if k.client == nil {
		return false
	}
	session := k.client.webHTTP()
	if session == nil || session.Jar == nil {
		return false
	}
	u, _ := url.Parse("https://sharer.kakao.com/")
	for _, c := range session.Jar.Cookies(u) {
		if c.Name == "_kawlt" && c.Value != "" {
			return true
		}
	}
	return false
}

func kakaoLinkStatusOK(status int) bool {
	return status >= 200 && status < 400
}

func (k *KakaoLink) sharerURL(path string) string {
	if k != nil && k.sharerBase != "" {
		return strings.TrimRight(k.sharerBase, "/") + path
	}
	return "https://sharer.kakao.com" + path
}

func (k *KakaoLink) resetSession() {
	if k.client != nil {
		k.client.resetWebSession()
	}
}

func (k *KakaoLink) Send(ctx context.Context, receiverName string, templateID int64, templateArgs map[string]any, opts ...KakaoLinkSendOption) error {
	if k == nil {
		return fmt.Errorf("arisa: kakaolink is nil")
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
	ctx = orBackground(ctx)
	if strings.TrimSpace(receiverName) == "" {
		return fmt.Errorf("%w: receiver name is empty", ErrKakaoLinkReceiverNotFound)
	}

	k.sendMu.Lock()
	defer k.sendMu.Unlock()

	picker, err := k.getPickerData(ctx, k.appKey, k.getKa(k.origin), templateID, templateArgs)
	if errors.Is(err, ErrKakaoLinkUnauthorized) {
		// 세션이 죽었으면 한 번만 새로 만들고 재시도한다.
		k.resetSession()
		picker, err = k.getPickerData(ctx, k.appKey, k.getKa(k.origin), templateID, templateArgs)
	}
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

func (ch *Channel) SendKakaoLink(ctx context.Context, appKey, origin string, templateID int64, templateArgs map[string]any, opts ...KakaoLinkSendOption) error {
	if ch == nil {
		return ErrNilChannel
	}
	if ch.client == nil {
		return ErrChannelNoClient
	}
	ctx, cancel := context.WithTimeout(orBackground(ctx), kakaoLinkTimeout)
	defer cancel()
	k := ch.client.kakaoLink(appKey, origin)
	return k.Send(ctx, ch.Name, templateID, templateArgs, opts...)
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

	postHeaders := k.webHeaders()
	if !k.hasSharerSession() && k.client != nil && k.client.rpc != nil {
		if tgtToken, err := k.client.getTGT(ctx); err == nil && tgtToken != "" {
			postHeaders["ka-tgt"] = tgtToken
		}
	}

	body, finalURL, status, err := k.request(ctx, http.MethodPost, k.sharerURL("/picker/link"), form, nil, postHeaders, 20)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrKakaoLinkSend, err)
	}
	if status == http.StatusUnauthorized || status == http.StatusForbidden {
		return nil, fmt.Errorf("%w: %w (status %d)", ErrKakaoLinkSend, ErrKakaoLinkUnauthorized, status)
	}
	if status == http.StatusTooManyRequests {
		return nil, fmt.Errorf("%w: rate limited (status 429)", ErrKakaoLinkSend)
	}
	if !kakaoLinkStatusOK(status) {
		return nil, fmt.Errorf("%w: picker status %d", ErrKakaoLinkSend, status)
	}

	if strings.HasPrefix(finalURL.Path, "/login") {
		continueURL := finalURL.Query().Get("continue")
		if continueURL == "" {
			return nil, fmt.Errorf("%w: login redirect without continue url", ErrKakaoLinkLogin)
		}
		tgtToken, err := k.client.getTGT(ctx)
		if err != nil {
			return nil, fmt.Errorf("%w: %w", ErrKakaoLinkLogin, err)
		}
		k.resetSession()
		renderHeaders := k.webHeaders()
		renderHeaders["ka-tgt"] = tgtToken
		body, finalURL, status, err = k.request(ctx, http.MethodGet, continueURL, nil, nil, renderHeaders, 20)
		if err != nil {
			return nil, fmt.Errorf("%w: %w", ErrKakaoLinkSend, err)
		}
		if !kakaoLinkStatusOK(status) {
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
		if !kakaoLinkStatusOK(status) {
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
	if !kakaoLinkStatusOK(status) {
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
	if !kakaoLinkStatusOK(status) {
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

	body, _, status, err := k.request(ctx, http.MethodPost, k.sharerURL("/picker/send"), form, nil, k.webHeaders(), 0)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrKakaoLinkSend, err)
	}
	switch {
	case status == http.StatusUnauthorized || status == http.StatusForbidden:
		return fmt.Errorf("%w: %w (status %d)", ErrKakaoLinkSend, ErrKakaoLinkUnauthorized, status)
	case status == http.StatusTooManyRequests:
		return fmt.Errorf("%w: rate limited (status 429)", ErrKakaoLinkSend)
	case status < 200 || status >= 400:
		return fmt.Errorf("%w: picker send status %d", ErrKakaoLinkSend, status)
	}
	if strings.Contains(string(body), `"code":950`) {
		return fmt.Errorf("%w: %w (code 950)", ErrKakaoLinkSend, ErrKakaoLinkUnauthorized)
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
	if k.client != nil {
		shared := k.client.webHTTP()
		client = http.Client{Transport: shared.Transport, Jar: shared.Jar, Timeout: shared.Timeout}
	}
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
