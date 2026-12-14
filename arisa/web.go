package arisa

import (
	"net/http"
	"net/http/cookiejar"
	"sync"
)

type webClient struct {
	mu       sync.Mutex
	session  *http.Client
	media    *http.Client
	tgt      *http.Client
	shareURL string
}

func newWebClient(cfg clientConfig) *webClient {
	w := &webClient{
		media:    cfg.httpClient,
		tgt:      cfg.httpClient,
		shareURL: defaultTalkboardShareURL,
	}
	if w.media == nil {
		w.media = defaultMediaClient()
	}
	if w.tgt == nil {
		w.tgt = defaultTGTClient()
	}
	return w
}

func newSessionClient() *http.Client {
	jar, err := cookiejar.New(nil)
	if err != nil {
		return &http.Client{Timeout: webSessionTimeout}
	}
	return &http.Client{Jar: jar, Timeout: webSessionTimeout}
}

func (w *webClient) httpClient() *http.Client {
	if w == nil {
		return nil
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.session == nil {
		w.session = newSessionClient()
	}
	return w.session
}

func (w *webClient) resetSession() {
	if w == nil {
		return
	}
	w.mu.Lock()
	w.session = newSessionClient()
	w.mu.Unlock()
}

func (w *webClient) mediaClient() *http.Client {
	if w == nil {
		return nil
	}
	return w.media
}

func (w *webClient) tgtClient() *http.Client {
	if w == nil {
		return nil
	}
	return w.tgt
}

func (w *webClient) boardShareURL() string {
	if w == nil {
		return ""
	}
	return w.shareURL
}

func (w *webClient) hasSession() bool {
	client := w.httpClient()
	if client == nil || client.Jar == nil {
		return false
	}
	for _, cookie := range client.Jar.Cookies(webSessionProbe) {
		if cookie.Name == webSessionCookie && cookie.Value != "" {
			return true
		}
	}
	return false
}
