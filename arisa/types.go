package arisa

import (
	"fmt"
	"mime"
	"path/filepath"
	"reflect"
	"slices"
	"strings"

	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"

	arisav1 "github.com/mini-friedegg/mio/gen/arisa/v1"
)

const (
	MessageTypeText     int32 = 1
	MessageTypeImage    int32 = 2
	MessageTypeVideo    int32 = 3
	MessageTypeContact  int32 = 4
	MessageTypeAudio    int32 = 5
	MessageTypeLocation int32 = 16
	MessageTypeProfile  int32 = 17
	MessageTypeFile     int32 = 18
	MessageTypeReply    int32 = 26
	MessageTypeFeed     int32 = 71
	MessageTypeFeedOld  int32 = 78
)

type MediaMode int32

const (
	MediaSingle   MediaMode = MediaMode(arisav1.MediaMode_MEDIA_MODE_SINGLE)
	MediaMultiple MediaMode = MediaMode(arisav1.MediaMode_MEDIA_MODE_MULTIPLE)
)

type Target interface {
	~int | ~int32 | ~int64 | ~string
}

type MediaInput interface {
	~string | ~[]byte | ~[]string | MediaFile | ~[]MediaFile
}

var mediaFileType = reflect.TypeFor[MediaFile]()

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
	client *Client
	bot    *Bot

	ID          int64
	Type        string
	Name        string
	PrivateName string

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

type Member struct {
	ID                      int64
	Nickname                string
	Type                    string
	LinkMemberType          int
	ProfileImageURL         string
	FullProfileImageURL     string
	OriginalProfileImageURL string
	LinkID                  int64
	RoomLinkID              int64
	Privilege               int
	Report                  int
	Active                  bool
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

type Attachment map[string]any

func (a Attachment) ToJSON(indent ...string) string {
	step := "  "
	if len(indent) > 0 {
		step = indent[0]
	}
	if len(a) == 0 {
		return "{}"
	}
	var (
		raw []byte
		err error
	)
	if step == "" {
		raw, err = jsonv2.Marshal(map[string]any(a), jsonMarshalOptions)
	} else {
		raw, err = jsonv2.Marshal(map[string]any(a), jsonMarshalOptions, jsontext.WithIndent(step))
	}
	if err != nil {
		return "{}"
	}
	return strings.TrimRight(string(raw), "\n")
}

type MessageEvent struct {
	ID       int64
	ThreadID int64
	Scope    string
	Type     int32
	Channel  *Channel
	Author   *User
	Text     string

	Attachment    Attachment
	AttachmentRaw string
	Revisions     []Revision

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
	for _, key := range []string{"src_logId", "src_logid", "srcLogId"} {
		if id := toInt64(m.Attachment[key]); id != 0 {
			return id
		}
	}
	return m.ThreadID
}

func (m *MessageEvent) AttachmentString(key string) string {
	if m == nil {
		return ""
	}
	s, _ := m.Attachment[key].(string)
	return s
}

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
	raw := any(m.Attachment)
	if len(keys) > 0 {
		raw = nil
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
	b, err := jsonv2.Marshal(raw, jsonMarshalOptions)
	if err != nil {
		return false
	}
	return jsonv2.Unmarshal(b, dst, jsonUnmarshalOptions) == nil
}

func attachmentOf[T any](m *MessageEvent, keys ...string) *T {
	var out T
	if !m.attachmentInto(&out, keys...) {
		return nil
	}
	return &out
}

func (m *MessageEvent) Photo() *PhotoAttachment {
	if photo := attachmentOf[PhotoAttachment](m, "photo", "attachment"); photo != nil {
		return photo
	}
	if !m.hasMediaType("image/") {
		return nil
	}
	return attachmentOf[PhotoAttachment](m)
}

func (m *MessageEvent) MultiPhoto() *MultiPhotoAttachment {
	if photos := attachmentOf[MultiPhotoAttachment](m, "multiPhoto", "multi_photo", "attachment"); photos != nil {
		return photos
	}
	if m == nil {
		return nil
	}
	if _, ok := m.Attachment["imageUrls"]; !ok {
		return nil
	}
	return attachmentOf[MultiPhotoAttachment](m)
}

func (m *MessageEvent) Video() *VideoAttachment {
	if video := attachmentOf[VideoAttachment](m, "video", "attachment"); video != nil {
		return video
	}
	if !m.hasMediaType("video/") {
		return nil
	}
	return attachmentOf[VideoAttachment](m)
}

func (m *MessageEvent) hasMediaType(prefix string) bool {
	if m == nil {
		return false
	}
	mediaType, _ := m.Attachment["mt"].(string)
	return strings.HasPrefix(mediaType, prefix)
}

func (m *MessageEvent) File() *FileAttachment {
	if file := attachmentOf[FileAttachment](m, "file", "attachment"); file != nil {
		return file
	}
	if !m.hasFlatKeys("name", "size") {
		return nil
	}
	return attachmentOf[FileAttachment](m)
}

func (m *MessageEvent) Audio() *AudioAttachment {
	if audio := attachmentOf[AudioAttachment](m, "audio", "attachment"); audio != nil {
		return audio
	}
	if !m.hasFlatKeys("k", "d", "url") {
		return nil
	}
	return attachmentOf[AudioAttachment](m)
}

func (m *MessageEvent) Emoticon() *EmoticonAttachment {
	if emoticon := attachmentOf[EmoticonAttachment](m, "emoticon", "attachment"); emoticon != nil {
		return emoticon
	}
	if !m.hasFlatKeys("path") {
		return nil
	}
	if !m.hasFlatKeys("alt") && !m.hasFlatKeys("name") {
		return nil
	}
	return attachmentOf[EmoticonAttachment](m)
}

func (m *MessageEvent) hasFlatKeys(keys ...string) bool {
	if m == nil || len(m.Attachment) == 0 {
		return false
	}
	for _, key := range keys {
		if v, ok := m.Attachment[key]; !ok || v == nil {
			return false
		}
	}
	return true
}

func (m *MessageEvent) Map() *MapAttachment {
	return attachmentOf[MapAttachment](m, "map", "attachment")
}

func (m *MessageEvent) Profile() *ProfileAttachment {
	return attachmentOf[ProfileAttachment](m, "profile", "attachment")
}

func (m *MessageEvent) Reply() *ReplyAttachment {
	if reply := attachmentOf[ReplyAttachment](m, "reply", "attachment"); reply != nil {
		return reply
	}
	if m == nil {
		return nil
	}
	if _, ok := m.Attachment["src_logId"]; !ok {
		return nil
	}
	return attachmentOf[ReplyAttachment](m)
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

func (m *MessageEvent) MentionIDs() []int64 {
	if m == nil || len(m.Attachment) == 0 {
		return nil
	}
	mentions, ok := m.Attachment["mentions"].([]any)
	if !ok || len(mentions) == 0 {
		return nil
	}
	ids := make([]int64, 0, len(mentions))
	for _, mention := range mentions {
		entry, ok := mention.(map[string]any)
		if !ok {
			continue
		}
		id := toInt64(entry["user_id"])
		if id == 0 {
			id = toInt64(entry["userId"])
		}
		if id == 0 || slices.Contains(ids, id) {
			continue
		}
		ids = append(ids, id)
	}
	if len(ids) == 0 {
		return nil
	}
	return ids
}

func (m *MessageEvent) IsMention() bool {
	if m == nil || len(m.Attachment) == 0 {
		return false
	}
	if attachmentBool(m.Attachment["all_mention"]) || attachmentBool(m.Attachment["allMention"]) {
		return true
	}
	return len(m.MentionIDs()) > 0
}

func attachmentBool(v any) bool {
	switch value := v.(type) {
	case bool:
		return value
	case string:
		return value == "true" || value == "1"
	case JSONNumber:
		n, err := value.Int64()
		return err == nil && n != 0
	}
	return false
}

type FeedEvent struct {
	Channel *Channel
	Author  *User

	Type    string
	Payload any
	Raw     *arisav1.FeedEvent
}

type Event struct {
	Message *MessageEvent
	Feed    *FeedEvent
}

type PhotoAttachment struct {
	CS              string `json:"cs"`
	Height          int    `json:"h"`
	Key             string `json:"k"`
	MessageType     string `json:"mt"`
	Size            int64  `json:"s"`
	ThumbnailHeight int    `json:"thumbnailHeight"`
	ThumbnailURL    string `json:"thumbnailUrl"`
	ThumbnailWidth  int    `json:"thumbnailWidth"`
	URL             string `json:"url"`
	Width           int    `json:"w"`
	Comment         string `json:"cmt"`
	Expire          int64  `json:"expire"`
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
	Kid         []int  `json:"kid"`
}

type MapAttachment struct {
	Latitude  float64 `json:"lat"`
	Longitude float64 `json:"lng"`
	Address   string  `json:"a"`
	Title     string  `json:"t"`
	Confirmed bool    `json:"c"`
}

type MentionAttachment struct {
	UserID FlexInt64 `json:"user_id"`
	At     []int     `json:"at"`
	Length FlexInt64 `json:"len"`
}

type ProfileAttachment struct {
	AccountID string `json:"accountId"`
	UserID    string `json:"userid"`
	NickName  string `json:"nickName"`
	UserType  int    `json:"userType"`
}

type ReplyAttachment struct {
	AttachOnly    bool                `json:"attach_only"`
	AttachType    int                 `json:"attach_type"`
	SrcLinkID     FlexInt64           `json:"src_linkId"`
	SrcLogID      FlexInt64           `json:"src_logId"`
	SrcMessage    string              `json:"src_message"`
	SrcType       FlexInt64           `json:"src_type"`
	SrcUserID     FlexInt64           `json:"src_userId"`
	SrcMentions   []MentionAttachment `json:"src_mentions"`
	SrcSpoilers   []string            `json:"src_spoilers"`
	AttachContent any                 `json:"attach_content"`
}
