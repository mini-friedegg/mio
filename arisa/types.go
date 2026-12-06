package arisa

import (
	"encoding/json"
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

	// Extra fields mirrored from DBManager's UserInfoType (.d.ts).
	// Only the values the Arisa server exposes through Member are populated.
	CustomName              string
	StatusMessage           string
	FullProfileImageURL     string
	OriginalProfileImageURL string
	Blocked                 bool
	UserType                int
	MemberType              int
	AccountID               string
	CreatedAt               string
	InvolvedChatIDs         []int64
	V                       map[string]any
	BoardV                  map[string]any
}

type Channel struct {
	client    *Client
	bot       *Bot
	lookupErr error

	ID          int64
	Type        string
	Name        string
	PrivateName string

	// Extra fields mirrored from DBManager's ChannelCommon (.d.ts).
	// Only the values the Arisa server exposes through Channel are populated.
	CustomName         string
	PrivateMeta        any
	LastLogID          int64
	LastMessage        string
	LastUpdatedAt      int64
	ActiveMemberIDs    []int64
	UnreadCount        int
	IsHint             bool
	LastReadLogID      int64
	ActiveMembersCount int
	Meta               []any
	LinkID             int64
	LastJoinedLogID    int64
	V                  map[string]any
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

	// Extra fields mirrored from DBManager's ChatType (.d.ts).
	// ChatID and UserID are filled from Channel and Author.
	ChatID     int64
	UserID     int64
	CreatedAt  string
	PrevID     int64
	DeletedAt  string
	Referer    int32
	Supplement any
	V          map[string]any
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

// AttachmentInt64 reads an int64-ish attachment field, accepting JSON numbers
// and numeric strings.
func (m *MessageEvent) AttachmentInt64(key string) int64 {
	if m == nil {
		return 0
	}
	return toInt64(m.Attachment[key])
}

func (m *MessageEvent) attachmentInto(dst any, keys ...string) bool {
	if m == nil || len(m.Attachment) == 0 {
		return false
	}
	var raw any
	if len(keys) == 0 {
		raw = m.Attachment
	} else {
		for _, key := range keys {
			if v, ok := m.Attachment[key]; ok && v != nil {
				raw = v
				break
			}
		}
	}
	if raw == nil {
		return false
	}
	b, err := json.Marshal(raw)
	if err != nil {
		return false
	}
	return json.Unmarshal(b, dst) == nil
}

func (m *MessageEvent) Photo() *PhotoAttachment {
	var out PhotoAttachment
	if !m.attachmentInto(&out, "photo", "attachment") {
		return nil
	}
	return &out
}

func (m *MessageEvent) MultiPhoto() *MultiPhotoAttachment {
	var out MultiPhotoAttachment
	if !m.attachmentInto(&out, "multiPhoto", "multi_photo", "attachment") {
		return nil
	}
	return &out
}

func (m *MessageEvent) Video() *VideoAttachment {
	var out VideoAttachment
	if !m.attachmentInto(&out, "video", "attachment") {
		return nil
	}
	return &out
}

func (m *MessageEvent) File() *FileAttachment {
	var out FileAttachment
	if !m.attachmentInto(&out, "file", "attachment") {
		return nil
	}
	return &out
}

func (m *MessageEvent) Audio() *AudioAttachment {
	var out AudioAttachment
	if !m.attachmentInto(&out, "audio", "attachment") {
		return nil
	}
	return &out
}

func (m *MessageEvent) Emoticon() *EmoticonAttachment {
	var out EmoticonAttachment
	if !m.attachmentInto(&out, "emoticon", "attachment") {
		return nil
	}
	return &out
}

func (m *MessageEvent) Map() *MapAttachment {
	var out MapAttachment
	if !m.attachmentInto(&out, "map", "attachment") {
		return nil
	}
	return &out
}

func (m *MessageEvent) Profile() *ProfileAttachment {
	var out ProfileAttachment
	if !m.attachmentInto(&out, "profile", "attachment") {
		return nil
	}
	return &out
}

func (m *MessageEvent) Reply() *ReplyAttachment {
	var out ReplyAttachment
	if !m.attachmentInto(&out, "reply", "attachment") {
		return nil
	}
	return &out
}

func (m *MessageEvent) Mentions() []MentionAttachment {
	var out struct {
		Mentions []MentionAttachment `json:"mentions"`
	}
	if !m.attachmentInto(&out) {
		return nil
	}
	return out.Mentions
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

// Attachment structs below mirror DBManager's attachment .d.ts definitions.

type PhotoAttachment struct {
	CS              string `json:"cs"`
	Height          int    `json:"h"`
	Key             string `json:"k"`
	MessageType     int    `json:"mt"`
	Size            int64  `json:"s"`
	ThumbnailHeight int    `json:"thumbnailHeight"`
	ThumbnailURL    string `json:"thumbnailUrl"`
	ThumbnailWidth  int    `json:"thumbnailWidth"`
	URL             string `json:"url"`
	Width           int    `json:"w"`
	Comment         string `json:"cmt"`
}

type MultiPhotoAttachment struct {
	CS               []string `json:"csl"`
	Heights          []int    `json:"hl"`
	ImageURLs        []string `json:"imageUrls"`
	Keys             []string `json:"kl"`
	MessageTypes     []string `json:"mtl"`
	Sizes            []int64  `json:"sl"`
	ThumbnailHeights []int    `json:"thumbnailHeights"`
	ThumbnailURLs    []string `json:"thumbnailUrls"`
	ThumbnailWidths  []int    `json:"thumbnailWidths"`
	Widths           []int    `json:"wl"`
	Comments         []string `json:"cmtl"`
}

type VideoAttachment struct {
	URL          string `json:"url"`
	Key          string `json:"tk"`
	CS           string `json:"cs"`
	Size         int64  `json:"s"`
	Duration     int    `json:"d"`
	Width        int    `json:"w"`
	Height       int    `json:"h"`
	URLHigh      string `json:"urlh"`
	KeyHigh      string `json:"tkh"`
	CSHigh       string `json:"csh"`
	SizeHigh     int64  `json:"sh"`
	DurationHigh int    `json:"dh"`
	WidthHigh    int    `json:"wh"`
	HeightHigh   int    `json:"hh"`
}

type FileAttachment struct {
	CS     string `json:"cs"`
	Expire int64  `json:"expire"`
	Key    string `json:"k"`
	Name   string `json:"name"`
	Size   int64  `json:"s"`
	Bytes  int64  `json:"size"`
	URL    string `json:"url"`
}

type AudioAttachment struct {
	URL      string `json:"url"`
	Duration int    `json:"d"`
	Size     int64  `json:"s"`
	Key      string `json:"k"`
	Expire   int64  `json:"expire"`
}

type EmoticonAttachment struct {
	Alt         string `json:"alt"`
	Name        string `json:"name"`
	Path        string `json:"path"`
	Type        string `json:"type"`
	Sound       string `json:"sound"`
	Width       int    `json:"width"`
	Height      int    `json:"height"`
	XconVersion string `json:"xconVersion"`
	Message     string `json:"msg"`
	MobileSize  string `json:"s"`
}

type MapAttachment struct {
	Latitude  float64 `json:"lat"`
	Longitude float64 `json:"lng"`
	Address   string  `json:"a"`
	Title     string  `json:"t"`
	Confirmed bool    `json:"c"`
}

type MentionAttachment struct {
	UserID string `json:"user_id"`
	At     []int  `json:"at"`
	Length string `json:"len"`
}

type ProfileAttachment struct {
	AccountID string `json:"accountId"`
	UserID    string `json:"userid"`
	NickName  string `json:"nickName"`
	UserType  int    `json:"userType"`
}

type ReplyAttachment struct {
	AttachOnly    bool     `json:"attach_only"`
	AttachType    int      `json:"attach_type"`
	SrcLinkID     int64    `json:"src_linkId"`
	SrcLogID      string   `json:"src_logId"`
	SrcMessage    string   `json:"src_message"`
	SrcType       int      `json:"src_type"`
	SrcUserID     int64    `json:"src_userId"`
	SrcMentions   []string `json:"src_mentions"`
	AttachContent any      `json:"attach_content"`
}
