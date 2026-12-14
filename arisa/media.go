package arisa

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

func defaultMediaClient() *http.Client {
	return &http.Client{Timeout: 30 * time.Second, Transport: newMediaTransport()}
}

func newMediaTransport() *http.Transport {
	tr := http.DefaultTransport.(*http.Transport).Clone()
	tr.ForceAttemptHTTP2 = true
	tr.MaxConnsPerHost = 0
	tr.MaxIdleConns = mediaPrepareConcurrency * 4
	tr.MaxIdleConnsPerHost = 16
	tr.ReadBufferSize = 64 << 10
	tr.WriteBufferSize = 64 << 10
	tr.IdleConnTimeout = 90 * time.Second
	return tr
}

const (
	maxMediaBytes            = 64 << 20
	mediaPrepareConcurrency  = 30
	mediaBase64ParallelBytes = 64 << 10
)

type MediaOption func(*MediaFile)

func WithMediaName(name string) MediaOption {
	return func(m *MediaFile) { m.Name = name }
}

func WithMediaMIME(mimeType string) MediaOption {
	return func(m *MediaFile) { m.MIME = mimeType }
}

type mediaType struct {
	ext  string
	mime string
}

var mediaTypes = [...]mediaType{
	{"jpg", "image/jpeg"},
	{"jpeg", "image/jpeg"},
	{"png", "image/png"},
	{"gif", "image/gif"},
	{"bmp", "image/bmp"},
	{"webp", "image/webp"},
	{"tif", "image/tiff"},
	{"tiff", "image/tiff"},
	{"psd", "image/vnd.adobe.photoshop"},
	{"heic", "image/heic"},
	{"heif", "image/heif"},
	{"svg", "image/svg+xml"},
	{"ico", "image/x-icon"},

	{"mp4", "video/mp4"},
	{"m4v", "video/mp4"},
	{"mov", "video/quicktime"},
	{"mkv", "video/x-matroska"},
	{"webm", "video/webm"},
	{"avi", "video/x-msvideo"},
	{"wmv", "video/x-ms-wmv"},
	{"asf", "video/x-ms-asf"},
	{"flv", "video/x-flv"},
	{"mpg", "video/mpeg"},
	{"mpeg", "video/mpeg"},
	{"ts", "video/mp2t"},
	{"ogv", "video/ogg"},

	{"mp3", "audio/mpeg"},
	{"m4a", "audio/mp4"},
	{"wav", "audio/wav"},
	{"flac", "audio/flac"},
	{"aac", "audio/aac"},
	{"ogg", "audio/ogg"},
	{"wma", "audio/x-ms-wma"},

	{"pdf", "application/pdf"},
	{"hwp", "application/x-hwp"},
	{"rtf", "application/rtf"},
	{"doc", "application/msword"},
	{"docx", "application/vnd.openxmlformats-officedocument.wordprocessingml.document"},
	{"xls", "application/vnd.ms-excel"},
	{"xlsx", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"},
	{"ppt", "application/vnd.ms-powerpoint"},
	{"pptx", "application/vnd.openxmlformats-officedocument.presentationml.presentation"},
	{"odt", "application/vnd.oasis.opendocument.text"},
	{"ods", "application/vnd.oasis.opendocument.spreadsheet"},
	{"odp", "application/vnd.oasis.opendocument.presentation"},
	{"pages", "application/x-iwork-pages-sffpages"},
	{"key", "application/x-iwork-keynote-sffkey"},
	{"numbers", "application/x-iwork-numbers-sffnumbers"},
	{"ai", "application/postscript"},
	{"xps", "application/vnd.ms-xpsdocument"},
	{"txt", "text/plain"},
	{"md", "text/markdown"},
	{"csv", "text/csv"},
	{"tsv", "text/tab-separated-values"},
	{"xml", "application/xml"},
	{"json", "application/json"},
	{"html", "text/html"},

	{"zip", "application/zip"},
	{"gz", "application/gzip"},
	{"bz2", "application/x-bzip2"},
	{"rar", "application/x-rar-compressed"},
	{"7z", "application/x-7z-compressed"},
	{"lzh", "application/x-lzh"},
	{"alz", "application/x-alz-compressed"},
}

type mediaSignature struct {
	ext       string
	mime      string
	sig       []byte
	secondary []byte
	offset    int
	secOffset int
}

var (
	mediaTypeMIME map[string]string
	mediaMIMEExt  map[string]string
	mediaByFirst  [256][]mediaSignature
	mediaByOffset []mediaSignature
)

var mediaSignatures = [...]mediaSignature{
	{ext: "jpg", sig: []byte{0xFF, 0xD8, 0xFF}},
	{ext: "png", sig: []byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A}},
	{ext: "gif", sig: []byte("GIF8")},
	{ext: "bmp", sig: []byte("BM")},
	{ext: "tif", sig: []byte{'I', 'I', 0x2A, 0x00}},
	{ext: "tif", sig: []byte{'M', 'M', 0x00, 0x2A}},
	{ext: "psd", sig: []byte("8BPS")},
	{ext: "ico", sig: []byte{0x00, 0x00, 0x01, 0x00}},
	{ext: "pdf", sig: []byte("%PDF")},
	{ext: "ai", sig: []byte("%!")},
	{ext: "hwp", sig: []byte("HWP Document File")},
	{ext: "doc", sig: []byte{0xD0, 0xCF, 0x11, 0xE0, 0xA1, 0xB1, 0x1A, 0xE1}},
	{ext: "rtf", sig: []byte("{\\rtf1")},
	{ext: "zip", sig: []byte{'P', 'K', 0x03, 0x04}},
	{ext: "rar", sig: []byte("Rar!\x1a\x07")},
	{ext: "7z", sig: []byte{0x37, 0x7A, 0xBC, 0xAF, 0x27, 0x1C}},
	{ext: "gz", sig: []byte{0x1F, 0x8B}},
	{ext: "bz2", sig: []byte("BZh")},
	{ext: "alz", sig: []byte("ALZ\x01")},
	{ext: "mkv", sig: []byte{0x1A, 0x45, 0xDF, 0xA3}},
	{ext: "flv", sig: []byte("FLV")},
	{ext: "mpg", sig: []byte{0x00, 0x00, 0x01, 0xBA}},
	{ext: "ogg", sig: []byte("OggS")},
	{ext: "mp3", sig: []byte("ID3")},
	{ext: "mp3", sig: []byte{0xFF, 0xFB}},
	{ext: "mp3", sig: []byte{0xFF, 0xFA}},
	{ext: "mp3", sig: []byte{0xFF, 0xF3}},
	{ext: "mp3", sig: []byte{0xFF, 0xF2}},
	{ext: "aac", sig: []byte{0xFF, 0xF1}},
	{ext: "aac", sig: []byte{0xFF, 0xF9}},
	{ext: "flac", sig: []byte("fLaC")},
	{ext: "wmv", sig: []byte{0x30, 0x26, 0xB2, 0x75, 0x8E, 0x66, 0xCF, 0x11, 0xA6, 0xD9, 0x00, 0xAA, 0x00, 0x62, 0xCE, 0x6C}},
	{ext: "webp", sig: []byte("RIFF"), secondary: []byte("WEBP"), secOffset: 8},
	{ext: "avi", sig: []byte("RIFF"), secondary: []byte("AVI "), secOffset: 8},
	{ext: "wav", sig: []byte("RIFF"), secondary: []byte("WAVE"), secOffset: 8},
	{ext: "heic", offset: 8, sig: []byte("heic")},
	{ext: "heic", offset: 8, sig: []byte("heix")},
	{ext: "heic", offset: 8, sig: []byte("mif1")},
	{ext: "heic", offset: 8, sig: []byte("msf1")},
	{ext: "m4a", offset: 8, sig: []byte("M4A ")},
	{ext: "m4v", offset: 8, sig: []byte("M4V ")},
	{ext: "mov", offset: 8, sig: []byte("qt  ")},
	{ext: "mp4", offset: 4, sig: []byte("ftyp")},
	{ext: "lzh", offset: 2, sig: []byte("-lh")},
}

func init() {
	mediaTypeMIME = make(map[string]string, len(mediaTypes))
	mediaMIMEExt = make(map[string]string, len(mediaTypes))
	for _, t := range mediaTypes {
		mediaTypeMIME[t.ext] = t.mime
		if _, ok := mediaMIMEExt[t.mime]; !ok {
			mediaMIMEExt[t.mime] = t.ext
		}
	}
	for _, s := range mediaSignatures {
		if s.offset == 0 {
			mediaByFirst[s.sig[0]] = append(mediaByFirst[s.sig[0]], s)
			continue
		}
		mediaByOffset = append(mediaByOffset, s)
	}
}

func (s mediaSignature) match(data []byte) bool {
	if len(data) < s.offset+len(s.sig) || !bytes.Equal(data[s.offset:s.offset+len(s.sig)], s.sig) {
		return false
	}
	if s.secondary == nil {
		return true
	}
	return len(data) >= s.secOffset+len(s.secondary) &&
		bytes.Equal(data[s.secOffset:s.secOffset+len(s.secondary)], s.secondary)
}

func sniffMedia(data []byte) (ext, mimeType string, ok bool) {
	if len(data) == 0 {
		return "", "", false
	}
	for _, s := range mediaByFirst[data[0]] {
		if s.match(data) {
			return s.ext, mediaTypeMIME[s.ext], true
		}
	}
	for _, s := range mediaByOffset {
		if s.match(data) {
			return s.ext, mediaTypeMIME[s.ext], true
		}
	}
	return "", "", false
}

func extOf(name string) string {
	ext := filepath.Ext(name)
	if len(ext) < 2 {
		return ""
	}
	return strings.ToLower(ext[1:])
}

func mediaExtMIME(name string) string {
	return mediaTypeMIME[extOf(name)]
}

func mediaMIMEByName(name string) string {
	if name == "" {
		return ""
	}
	if t, ok := mediaTypeMIME[extOf(name)]; ok {
		return t
	}
	t, _, err := mime.ParseMediaType(mime.TypeByExtension(filepath.Ext(name)))
	if err != nil || t == "application/octet-stream" {
		return ""
	}
	return t
}

func mediaExtByMIME(mimeType string) string {
	if base, _, err := mime.ParseMediaType(mimeType); err == nil {
		mimeType = base
	}
	if ext, ok := mediaMIMEExt[mimeType]; ok {
		return ext
	}
	return "bin"
}

func mediaNameFromQuery(rawQuery string) string {
	for rawQuery != "" {
		var part string
		part, rawQuery, _ = strings.Cut(rawQuery, "&")
		_, value, ok := strings.Cut(part, "=")
		if !ok {
			continue
		}
		if name, err := url.QueryUnescape(value); err == nil {
			if base := path.Base(name); mediaExtMIME(base) != "" {
				return base
			}
		}
	}
	return ""
}

func mediaNameFromURL(u *url.URL) string {
	base := path.Base(u.Path)
	if mediaExtMIME(base) != "" {
		return base
	}
	if name := mediaNameFromQuery(u.RawQuery); name != "" {
		return name
	}
	if extOf(base) != "" {
		return base
	}
	return ""
}

func PrepareMedia(source string, opts ...MediaOption) (MediaFile, error) {
	return prepareMedia(nil, nil, source, opts...)
}

func prepareMedia(ctx context.Context, hc *http.Client, source string, opts ...MediaOption) (MediaFile, error) {
	if hc == nil {
		hc = defaultMediaClient()
	}
	var (
		mf  MediaFile
		err error
	)
	if strings.HasPrefix(source, "http://") || strings.HasPrefix(source, "https://") {
		mf, err = downloadMedia(ctx, hc, source)
	} else {
		mf, err = readMediaFile(source)
	}
	if err != nil {
		return MediaFile{}, err
	}
	for _, opt := range opts {
		if opt != nil {
			opt(&mf)
		}
	}
	mf.detectType()
	return mf, nil
}

func downloadMedia(ctx context.Context, hc *http.Client, source string) (MediaFile, error) {
	req, err := http.NewRequestWithContext(orBackground(ctx), http.MethodGet, source, nil)
	if err != nil {
		return MediaFile{}, fmt.Errorf("download media: %w", err)
	}
	resp, err := hc.Do(req)
	if err != nil {
		return MediaFile{}, fmt.Errorf("download media: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return MediaFile{}, fmt.Errorf("download media: HTTP %d %s", resp.StatusCode, resp.Status)
	}
	data, err := readMediaBody(resp)
	if err != nil {
		return MediaFile{}, err
	}
	mf := MediaFile{Name: mediaNameFromURL(req.URL), Data: data}
	if ct, _, err := mime.ParseMediaType(resp.Header.Get("Content-Type")); err == nil && ct != "application/octet-stream" {
		mf.MIME = ct
	}
	return mf, nil
}

func readMediaBody(resp *http.Response) ([]byte, error) {
	body := resp.Body
	if size := resp.ContentLength; size > 0 && size <= maxMediaBytes {
		data := make([]byte, size)
		if _, err := io.ReadFull(body, data); err != nil {
			return nil, fmt.Errorf("read media response: %w", err)
		}
		peek := make([]byte, 1)
		if n, err := body.Read(peek); n > 0 {
			return nil, fmt.Errorf("download media: response is longer than Content-Length %d", size)
		} else if err != nil && err != io.EOF {
			return nil, fmt.Errorf("read media response: %w", err)
		}
		return data, nil
	}
	data, err := io.ReadAll(io.LimitReader(body, maxMediaBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read media response: %w", err)
	}
	if len(data) > maxMediaBytes {
		return nil, fmt.Errorf("download media: file is larger than %d bytes", maxMediaBytes)
	}
	return data, nil
}

func readMediaFile(source string) (MediaFile, error) {
	f, err := os.Open(source)
	if err != nil {
		return MediaFile{}, fmt.Errorf("read media file: %w", err)
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return MediaFile{}, fmt.Errorf("read media file: %w", err)
	}
	if !info.Mode().IsRegular() {
		return MediaFile{}, fmt.Errorf("read media file: %s is not a regular file", source)
	}
	if info.Size() > maxMediaBytes {
		return MediaFile{}, fmt.Errorf("read media file: %s is larger than %d bytes", source, maxMediaBytes)
	}
	data, err := io.ReadAll(io.LimitReader(f, maxMediaBytes+1))
	if err != nil {
		return MediaFile{}, fmt.Errorf("read media file: %w", err)
	}
	if len(data) > maxMediaBytes {
		return MediaFile{}, fmt.Errorf("read media file: %s is larger than %d bytes", source, maxMediaBytes)
	}
	return MediaFile{Name: filepath.Base(source), Data: data}, nil
}

func mediaFromPaths(ctx context.Context, hc *http.Client, sources []string) ([]MediaFile, error) {
	files := make([]MediaFile, len(sources))
	ctx, cancel := context.WithCancel(orBackground(ctx))
	defer cancel()

	var (
		wg       sync.WaitGroup
		mu       sync.Mutex
		firstErr error
	)
	slots := make(chan struct{}, mediaPrepareConcurrency)
	for i, source := range sources {
		wg.Add(1)
		go func() {
			defer wg.Done()
			select {
			case <-ctx.Done():
				return
			default:
			}
			select {
			case slots <- struct{}{}:
			case <-ctx.Done():
				return
			}
			defer func() { <-slots }()
			mf, err := prepareMedia(ctx, hc, source)
			if err != nil {
				mu.Lock()
				if firstErr == nil {
					firstErr = err
					cancel()
				}
				mu.Unlock()
				return
			}
			files[i] = mf
		}()
	}
	wg.Wait()
	if firstErr != nil {
		return nil, firstErr
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return files, nil
}

func mediaFromBase64(encoded []string) ([]MediaFile, error) {
	files := make([]MediaFile, len(encoded))
	total := 0
	for _, item := range encoded {
		total += len(item)
	}
	if len(encoded) == 1 || total < mediaBase64ParallelBytes {
		for i, item := range encoded {
			mf, err := PrepareMediaBase64(item)
			if err != nil {
				return nil, err
			}
			files[i] = mf
		}
		return files, nil
	}

	var (
		wg       sync.WaitGroup
		mu       sync.Mutex
		firstErr error
	)
	slots := make(chan struct{}, mediaPrepareConcurrency)
	for i, item := range encoded {
		wg.Add(1)
		go func() {
			defer wg.Done()
			slots <- struct{}{}
			defer func() { <-slots }()
			mf, err := PrepareMediaBase64(item)
			if err != nil {
				mu.Lock()
				if firstErr == nil {
					firstErr = err
				}
				mu.Unlock()
				return
			}
			files[i] = mf
		}()
	}
	wg.Wait()
	if firstErr != nil {
		return nil, firstErr
	}
	return files, nil
}

func PrepareMediaBytes(data []byte, opts ...MediaOption) MediaFile {
	mf := MediaFile{Data: data}
	for _, opt := range opts {
		if opt != nil {
			opt(&mf)
		}
	}
	mf.detectType()
	return mf
}

func PrepareMediaBase64(encoded string, opts ...MediaOption) (MediaFile, error) {
	encoded = strings.TrimSpace(encoded)
	if encoded == "" {
		return MediaFile{}, fmt.Errorf("arisa: empty base64 media")
	}
	mimeType, payload := splitDataURI(encoded)
	data, err := decodeMediaBase64(payload)
	if err != nil {
		return MediaFile{}, fmt.Errorf("arisa: decode base64 media: %w", err)
	}
	mf := MediaFile{MIME: mimeType, Data: data}
	for _, opt := range opts {
		if opt != nil {
			opt(&mf)
		}
	}
	mf.detectType()
	return mf, nil
}

func splitDataURI(encoded string) (string, string) {
	if len(encoded) < 5 || !strings.EqualFold(encoded[:5], "data:") {
		return "", encoded
	}
	header, payload, ok := strings.Cut(encoded[5:], ",")
	if !ok || !strings.Contains(strings.ToLower(header), "base64") {
		return "", encoded
	}
	mimeType, _, _ := strings.Cut(header, ";")
	if mimeType == "text/plain" {
		mimeType = ""
	}
	return strings.TrimSpace(mimeType), payload
}

func decodeMediaBase64(s string) ([]byte, error) {
	if strings.ContainsAny(s, " \t\r\n") {
		s = stripBase64Space(s)
	}
	if s == "" {
		return nil, fmt.Errorf("empty base64 payload")
	}
	return base64Encoding(s).DecodeString(s)
}

func base64Encoding(s string) *base64.Encoding {
	urlSafe := strings.ContainsAny(s, "-_")
	if strings.HasSuffix(s, "=") || len(s)%4 == 0 {
		if urlSafe {
			return base64.URLEncoding
		}
		return base64.StdEncoding
	}
	if urlSafe {
		return base64.RawURLEncoding
	}
	return base64.RawStdEncoding
}

func stripBase64Space(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case ' ', '\t', '\r', '\n':
		default:
			b.WriteByte(s[i])
		}
	}
	return b.String()
}

func orBackground(ctx context.Context) context.Context {
	if ctx == nil {
		return context.Background()
	}
	return ctx
}

func imageMedia(name string, data []byte) []MediaFile {
	if name == "" {
		name = "image.png"
	}
	return []MediaFile{{Name: name, Data: data}}
}

func audioMedia(name string, data []byte) []MediaFile {
	if name == "" {
		name = "voice.m4a"
	}
	mf := PrepareMediaBytes(data, WithMediaName(name))
	if mf.MIME == "application/octet-stream" {
		mf.MIME = "audio/mp4"
	}
	return []MediaFile{mf}
}

func fileMedia(name string, data []byte) []MediaFile {
	if name == "" {
		name = "file.bin"
	}
	mf := PrepareMediaBytes(data, WithMediaName(name))
	if mf.MIME == "" {
		mf.MIME = "application/octet-stream"
	}
	return []MediaFile{mf}
}

func (mf *MediaFile) detectType() {
	if mf.MIME != "" && mf.MIME != "application/octet-stream" {
		return
	}
	if t := mediaMIMEByName(mf.Name); t != "" {
		mf.MIME = t
		return
	}
	if _, mimeType, ok := sniffMedia(mf.Data); ok {
		mf.MIME = mimeType
		return
	}
	if len(mf.Data) > 0 {
		mf.MIME = http.DetectContentType(mf.Data)
		return
	}
	mf.MIME = "application/octet-stream"
}
