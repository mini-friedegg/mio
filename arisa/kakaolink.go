package arisa

// KakaoLink support ported from huni-ee/nazu (src/kakaolink/kakaolink.ts),
// which in turn follows ye-seola/kakaolink-py and naijun0403/kakaolink.

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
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
)

const (
	// KakaoLinkTalkVersion is the KakaoTalk version sent with KakaoLink auth calls.
	KakaoLinkTalkVersion = "26.10.1"
	// KakaoLinkAndroidSDK is the Android SDK version sent with KakaoLink auth calls.
	KakaoLinkAndroidSDK = 34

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

// KakaoLinkSearchFrom limits where a receiver is searched.
type KakaoLinkSearchFrom string

const (
	KakaoLinkSearchAll       KakaoLinkSearchFrom = "ALL"
	KakaoLinkSearchFriends   KakaoLinkSearchFrom = "FRIENDS"
	KakaoLinkSearchChatRooms KakaoLinkSearchFrom = "CHATROOMS"
)

// KakaoLinkSearchRoomType limits the chat room types a receiver is searched in.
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

// KakaoLinkSendOption adjusts one KakaoLink send call.
type KakaoLinkSendOption func(*kakaoLinkSendConfig)

// WithKakaoLinkSearchExact chooses whether the receiver name must match exactly.
// The default is true.
func WithKakaoLinkSearchExact(exact bool) KakaoLinkSendOption {
	return func(c *kakaoLinkSendConfig) { c.searchExact = exact }
}

// WithKakaoLinkSearchFrom limits the search to friends, chat rooms, or both.
func WithKakaoLinkSearchFrom(from KakaoLinkSearchFrom) KakaoLinkSendOption {
	return func(c *kakaoLinkSendConfig) { c.searchFrom = from }
}

// WithKakaoLinkSearchRoomType limits the chat room types searched.
func WithKakaoLinkSearchRoomType(roomType KakaoLinkSearchRoomType) KakaoLinkSendOption {
	return func(c *kakaoLinkSendConfig) { c.searchRoomType = roomType }
}

// KakaoLink sends KakaoTalk message templates (KakaoLink) to a chat room or
// friend, using the credential of the connected Arisa client. Create it with
// Client.KakaoLink or Bot.KakaoLink, call Init once, then Send.
type KakaoLink struct {
	client *Client
	appKey string
	origin string

	mu     sync.Mutex
	sendMu sync.Mutex
	ready  bool
	http   *http.Client
}

// KakaoLink creates a KakaoLink sender for this client. appKey is the Kakao
// Developers JavaScript key and origin is the web platform domain registered
// for it.
func (c *Client) KakaoLink(appKey, origin string) *KakaoLink {
	k := &KakaoLink{client: c, appKey: appKey, origin: origin}
	k.resetSession()
	return k
}

// KakaoLink creates a KakaoLink sender bound to this bot's client.
func (b *Bot) KakaoLink(appKey, origin string) *KakaoLink {
	if b == nil {
		return nil
	}
	return b.client.KakaoLink(appKey, origin)
}

func (k *KakaoLink) resetSession() {
	jar, _ := cookiejar.New(nil)
	k.http = &http.Client{Jar: jar, Timeout: 60 * time.Second}
}

// Init logs in to KakaoLink with the Arisa credential. It is safe to call more
// than once.
func (k *KakaoLink) Init() error {
	return k.InitContext(context.Background())
}

// InitContext is Init with a caller-provided context.
func (k *KakaoLink) InitContext(ctx context.Context) error {
	if k == nil {
		return fmt.Errorf("arisa: kakaolink is nil")
	}
	if ctx == nil {
		ctx = context.Background()
	}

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

// Send sends the KakaoTalk template templateID with templateArgs to the room or
// friend named receiverName. Init must have completed first.
func (k *KakaoLink) Send(receiverName string, templateID int64, templateArgs map[string]any, opts ...KakaoLinkSendOption) error {
	return k.SendContext(context.Background(), receiverName, templateID, templateArgs, opts...)
}

// SendContext is Send with a caller-provided context.
func (k *KakaoLink) SendContext(ctx context.Context, receiverName string, templateID int64, templateArgs map[string]any, opts ...KakaoLinkSendOption) error {
	if k == nil {
		return fmt.Errorf("arisa: kakaolink is nil")
	}
	if ctx == nil {
		ctx = context.Background()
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
			opt(&cfg)
		}
	}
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

// SendKakaoLink sends a KakaoLink template to this channel's room. It logs in
// first when needed.
func (ch *Channel) SendKakaoLink(appKey, origin string, templateID int64, templateArgs map[string]any, opts ...KakaoLinkSendOption) error {
	if ch == nil {
		return fmt.Errorf("arisa: channel is nil")
	}
	if ch.client == nil {
		return fmt.Errorf("arisa: channel is not bound to a client")
	}
	k := ch.client.KakaoLink(appKey, origin)
	if err := k.Init(); err != nil {
		return err
	}
	return k.Send(ch.Name, templateID, templateArgs, opts...)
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
		return fmt.Errorf("%w: %v", ErrKakaoLinkLogin, err)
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
		return "", fmt.Errorf("%w: %v", ErrKakaoLinkLogin, err)
	}

	var res struct {
		Code  int    `json:"code"`
		Token string `json:"token"`
	}
	if err := json.Unmarshal(body, &res); err != nil {
		return "", fmt.Errorf("%w: decode tgt response: %v", ErrKakaoLinkLogin, err)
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
		return fmt.Errorf("%w: %v", ErrKakaoLinkLogin, err)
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
	validation, err := json.Marshal(map[string]any{
		"link_ver":      "4.0",
		"template_id":   templateID,
		"template_args": templateArgs,
	})
	if err != nil {
		return nil, fmt.Errorf("%w: encode validation params: %v", ErrKakaoLinkSend, err)
	}

	form := url.Values{}
	form.Set("app_key", appKey)
	form.Set("ka", ka)
	form.Set("validation_action", "custom")
	form.Set("validation_params", string(validation))

	body, finalURL, status, err := k.request(ctx, http.MethodPost, "https://sharer.kakao.com/picker/link", form, nil, k.webHeaders(), 20)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrKakaoLinkSend, err)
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
			return nil, fmt.Errorf("%w: %v", ErrKakaoLinkSend, err)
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
			return nil, fmt.Errorf("%w: %v", ErrKakaoLinkSend, err)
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
		return nil, fmt.Errorf("%w: decode server data: %v", ErrKakaoLinkSend, err)
	}

	var payload struct {
		Data kakaoLinkPickerData `json:"data"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return nil, fmt.Errorf("%w: decode picker data: %v", ErrKakaoLinkSend, err)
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
	if err := json.Unmarshal([]byte(strings.TrimSpace(rest[:end])), &next); err != nil {
		return "", fmt.Errorf("%w: decode next data: %v", ErrKakaoLink2FA, err)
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

	pollBody, err := json.Marshal(map[string]string{"_csrf": csrf, "token": token})
	if err != nil {
		return "", fmt.Errorf("%w: encode poll body: %v", ErrKakaoLink2FA, err)
	}
	data, _, status, err := k.request(ctx, http.MethodPost, "https://accounts.kakao.com/api/v2/talk_tms_auth/poll_from_service.json", nil, pollBody, k.webHeaders(), 0)
	if err != nil {
		return "", fmt.Errorf("%w: %v", ErrKakaoLink2FA, err)
	}
	if status >= 400 {
		return "", fmt.Errorf("%w: poll status %d", ErrKakaoLink2FA, status)
	}
	var poll struct {
		Status *int `json:"status"`
	}
	if err := json.Unmarshal(data, &poll); err != nil {
		return "", fmt.Errorf("%w: decode poll response: %v", ErrKakaoLink2FA, err)
	}
	if poll.Status != nil && *poll.Status != 0 {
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
		return fmt.Errorf("%w: %v", ErrKakaoLink2FA, err)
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
	if err := json.Unmarshal([]byte(options), &parsed); err != nil {
		return fmt.Errorf("%w: decode options: %v", ErrKakaoLink2FA, err)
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
		return fmt.Errorf("%w: %v", ErrKakaoLink2FA, err)
	}
	if status >= 400 {
		return fmt.Errorf("%w: confirm status %d", ErrKakaoLink2FA, status)
	}
	var confirmed struct {
		Status *int `json:"status"`
	}
	if err := json.Unmarshal(body, &confirmed); err != nil {
		return fmt.Errorf("%w: decode confirm response: %v", ErrKakaoLink2FA, err)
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
	receiverJSON, err := json.Marshal(receiver)
	if err != nil {
		return fmt.Errorf("%w: encode receiver: %v", ErrKakaoLinkSend, err)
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
		return fmt.Errorf("%w: %v", ErrKakaoLinkSend, err)
	}
	if status >= 400 {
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

	client := *k.http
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
