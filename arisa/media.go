package arisa

import (
	"context"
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

const maxMediaBytes = 64 << 20

type MediaOption func(*MediaFile)

func WithMediaName(name string) MediaOption {
	return func(m *MediaFile) { m.Name = name }
}

func WithMediaMIME(mimeType string) MediaOption {
	return func(m *MediaFile) { m.MIME = mimeType }
}

func PrepareMedia(source string, opts ...MediaOption) (MediaFile, error) {
	return prepareMedia(nil, source, opts...)
}

func prepareMedia(ctx context.Context, source string, opts ...MediaOption) (MediaFile, error) {
	var mf MediaFile
	if strings.HasPrefix(source, "http://") || strings.HasPrefix(source, "https://") {
		req, err := http.NewRequestWithContext(orBackground(ctx), http.MethodGet, source, nil)
		if err != nil {
			return MediaFile{}, fmt.Errorf("download media: %w", err)
		}
		resp, err := mediaHTTPClient.Do(req)
		if err != nil {
			return MediaFile{}, fmt.Errorf("download media: %w", err)
		}
		defer resp.Body.Close()
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			return MediaFile{}, fmt.Errorf("download media: HTTP %d %s", resp.StatusCode, resp.Status)
		}
		data, err := io.ReadAll(io.LimitReader(resp.Body, maxMediaBytes+1))
		if err != nil {
			return MediaFile{}, fmt.Errorf("read media response: %w", err)
		}
		if len(data) > maxMediaBytes {
			return MediaFile{}, fmt.Errorf("download media: file is larger than %d bytes", maxMediaBytes)
		}
		mf.Data = data
		if u, err := url.Parse(source); err == nil {
			if base := path.Base(u.Path); base != "" && base != "/" && base != "." {
				mf.Name = base
			}
		}
		if ct := resp.Header.Get("Content-Type"); ct != "" {
			if mediaType, _, err := mime.ParseMediaType(ct); err == nil {
				mf.MIME = mediaType
			}
		}
	} else {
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
		mf.Data = data
		mf.Name = filepath.Base(source)
	}

	for _, opt := range opts {
		if opt != nil {
			opt(&mf)
		}
	}
	mf.detectType()
	return mf, nil
}

func orBackground(ctx context.Context) context.Context {
	if ctx == nil {
		return context.Background()
	}
	return ctx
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

func (mf *MediaFile) detectType() {
	if mf.MIME == "" && mf.Name != "" {
		if t := mime.TypeByExtension(filepath.Ext(mf.Name)); t != "" {
			if mediaType, _, err := mime.ParseMediaType(t); err == nil {
				t = mediaType
			}
			mf.MIME = t
		}
	}
	if mf.MIME == "" {
		if len(mf.Data) > 0 {
			mf.MIME = http.DetectContentType(mf.Data)
		} else {
			mf.MIME = "application/octet-stream"
		}
	}
}
