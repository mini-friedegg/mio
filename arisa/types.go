package arisa

import (
	"fmt"
	"mime"
	"path/filepath"
	"strings"

	arisav1 "github.com/mini-friedegg/mio/gen/arisa/v1"
)

const (
	MessageTypeText    int32 = 1
	MessageTypeImage   int32 = 2
	MessageTypeReply   int32 = 26
	MessageTypeFeed    int32 = 71
	MessageTypeFeedOld int32 = 78
)

type MediaMode int32

const (
	MediaSingle MediaMode = MediaMode(arisav1.MediaMode_MEDIA_MODE_SINGLE)

	MediaMultiple MediaMode = MediaMode(arisav1.MediaMode_MEDIA_MODE_MULTIPLE)
)

type MediaFile struct {
	Name string

	MIME string

	Data []byte
}

func (f MediaFile) withDefaults(index int) MediaFile {
	if f.Name == "" {
		f.Name = fmt.Sprintf("file_%d.bin", index)
	}
	if f.MIME == "" {
		f.MIME = inferMIME(f.Name)
	}
	return f
}

func inferMIME(name string) string {
	if t := mime.TypeByExtension(strings.ToLower(filepath.Ext(name))); t != "" {
		return t
	}
	return "application/octet-stream"
}

func resolveMode(mode []MediaMode) arisav1.MediaMode {
	if len(mode) > 0 {
		return arisav1.MediaMode(mode[0])
	}
	return arisav1.MediaMode_MEDIA_MODE_MULTIPLE
}

func toProtoFiles(files []MediaFile) []*arisav1.MediaFile {
	out := make([]*arisav1.MediaFile, 0, len(files))
	for i, f := range files {
		f = f.withDefaults(i)
		pf := &arisav1.MediaFile{Mime: f.MIME, Data: f.Data}
		if f.Name != "" {
			name := f.Name
			pf.Name = &name
		}
		out = append(out, pf)
	}
	return out
}

type User struct {
	ID              int64
	Name            string
	IsMine          bool
	ProfileImageURL string
	ProfileType     arisav1.ProfileType
	Type            string
	LinkID          int64
}

type Channel struct {
	client    *Client
	bot       *Bot
	lookupErr error

	ID          int64
	Type        string
	Name        string
	PrivateName string
}

type ChannelMembers struct {
	ChannelID       int64
	ActiveMemberIDs []int64
}

type Credential struct {
	AccessToken   string `json:"access_token"`
	RefreshToken  string `json:"refresh_token"`
	DeviceUUID    string `json:"device_uuid"`
	Authorization string `json:"authorization"`
}

type Aot struct {
	DeviceUUID  string `json:"deviceUUID"`
	AccessToken string `json:"accessToken"`
}

type Revision struct {
	Revision int64
	Message  string
}

type MessageEvent struct {
	ID       int64
	ThreadID int64
	Scope    string
	Type     int32
	Channel  *Channel
	Author   *User
	Text     string

	Attachment map[string]any

	AttachmentRaw string

	Revisions []Revision
}

func (m *MessageEvent) IsThread() bool { return m != nil && m.ThreadID != 0 }

func (m *MessageEvent) HasAttachment() bool { return m != nil && len(m.Attachment) > 0 }

func (m *MessageEvent) SourceID() int64 {
	if m == nil {
		return 0
	}
	if m.ThreadID != 0 {
		return m.ThreadID
	}
	if m.Type == MessageTypeReply {
		for _, key := range []string{"src_logId", "src_logid", "srcLogId"} {
			if id := toInt64(m.Attachment[key]); id != 0 {
				return id
			}
		}
	}
	return 0
}

func (m *MessageEvent) AttachmentString(key string) string {
	if m == nil {
		return ""
	}
	if v, ok := m.Attachment[key].(string); ok {
		return v
	}
	return ""
}

type FeedEvent struct {
	Channel *Channel
	Author  *User

	Type string

	Payload any
	Raw     *arisav1.FeedEvent
}

type Event struct {
	Message *MessageEvent
	Feed    *FeedEvent
}
