package arisa

import (
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"
)

var mediaHTTPClient = &http.Client{Timeout: 30 * time.Second}

type MediaOption func(*MediaFile)

func WithMediaName(name string) MediaOption {
	return func(m *MediaFile) {
		m.Name = name
	}
}

func WithMediaMIME(mimeType string) MediaOption {
	return func(m *MediaFile) {
		m.MIME = mimeType
	}
}

func PrepareMedia(source string, opts ...MediaOption) (MediaFile, error) {
	var mf MediaFile
	if strings.HasPrefix(source, "http://") || strings.HasPrefix(source, "https://") {
		resp, err := mediaHTTPClient.Get(source)
		if err != nil {
			return MediaFile{}, fmt.Errorf("download media: %w", err)
		}
		defer resp.Body.Close()
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			return MediaFile{}, fmt.Errorf("download media: HTTP %d %s", resp.StatusCode, resp.Status)
		}
		data, err := io.ReadAll(resp.Body)
		if err != nil {
			return MediaFile{}, fmt.Errorf("read media response: %w", err)
		}
		mf.Data = data
		if u, err := url.Parse(source); err == nil {
			base := path.Base(u.Path)
			if base != "" && base != "/" && base != "." {
				mf.Name = base
			}
		}
		if ct := resp.Header.Get("Content-Type"); ct != "" {
			if mediaType, _, err := mime.ParseMediaType(ct); err == nil {
				mf.MIME = mediaType
			}
		}
	} else {
		data, err := os.ReadFile(source)
		if err != nil {
			return MediaFile{}, fmt.Errorf("read media file: %w", err)
		}
		mf.Data = data
		mf.Name = filepath.Base(source)
	}

	for _, opt := range opts {
		if opt != nil {
			opt(&mf)
		}
	}

	if mf.MIME == "" && mf.Name != "" {
		if detected := mime.TypeByExtension(filepath.Ext(mf.Name)); detected != "" {
			if mt, _, err := mime.ParseMediaType(detected); err == nil {
				mf.MIME = mt
			} else {
				mf.MIME = detected
			}
		}
	}
	if mf.MIME == "" {
		if detected := http.DetectContentType(mf.Data); detected != "" {
			mf.MIME = detected
		} else {
			mf.MIME = "application/octet-stream"
		}
	}
	return mf, nil
}

func PrepareMediaBytes(data []byte, opts ...MediaOption) MediaFile {
	mf := MediaFile{Data: data}
	for _, opt := range opts {
		if opt != nil {
			opt(&mf)
		}
	}
	if mf.MIME == "" && mf.Name != "" {
		if detected := mime.TypeByExtension(filepath.Ext(mf.Name)); detected != "" {
			if mt, _, err := mime.ParseMediaType(detected); err == nil {
				mf.MIME = mt
			} else {
				mf.MIME = detected
			}
		}
	}
	if mf.MIME == "" {
		if len(data) > 0 {
			mf.MIME = http.DetectContentType(data)
		} else {
			mf.MIME = "application/octet-stream"
		}
	}
	return mf
}
