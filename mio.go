package mio

import (
	"net/http"
	"time"

	"google.golang.org/grpc"

	"github.com/mini-friedegg/mio/arisa"
)

const DefaultAddr = arisa.DefaultAddr

type (
	Client                   = arisa.Client
	ClientOption             = arisa.ClientOption
	EventStream              = arisa.EventStream
	Bot                      = arisa.Bot
	BotOption                = arisa.BotOption
	CallOption               = arisa.CallOption
	SendOption               = arisa.SendOption
	CommandOption            = arisa.CommandOption
	CommandInfo              = arisa.CommandInfo
	ChatContext              = arisa.ChatContext
	Chat                     = arisa.ChatContext
	Handler                  = arisa.Handler
	Middleware               = arisa.Middleware
	FeedHandler              = arisa.FeedHandler
	ChatFunc                 = arisa.ChatFunc
	FeedFunc                 = arisa.FeedFunc
	MiddlewareFunc           = arisa.MiddlewareFunc
	AnyHandler               = arisa.AnyHandler
	DeleteFunc               = arisa.DeleteFunc
	JoinFunc                 = arisa.JoinFunc
	LeaveFunc                = arisa.LeaveFunc
	KickFunc                 = arisa.KickFunc
	InviteFunc               = arisa.InviteFunc
	RevisedFunc              = arisa.RevisedFunc
	PanicFunc                = arisa.PanicFunc
	PanicHandler             = arisa.PanicHandler
	PanicInfo                = arisa.PanicInfo
	PanicError               = arisa.PanicError
	MediaFile                = arisa.MediaFile
	MediaMode                = arisa.MediaMode
	MediaOption              = arisa.MediaOption
	Attachment               = arisa.Attachment
	RichText                 = arisa.RichText
	Location                 = arisa.Location
	MiniEmoji                = arisa.MiniEmoji
	ProfileCard              = arisa.ProfileCard
	Contact                  = arisa.Contact
	Target                   = arisa.Target
	JSONNumber               = arisa.JSONNumber
	FlexInt64                = arisa.FlexInt64
	User                     = arisa.User
	OpenProfileChangeContext = arisa.OpenProfileChangeContext
	OpenProfileChangeHandler = arisa.OpenProfileChangeHandler
	OpenProfileChangeFunc    = arisa.OpenProfileChangeFunc
	OpenProfileOption        = arisa.OpenProfileOption
	ErrorInfo                = arisa.ErrorInfo
	ErrorFunc                = arisa.ErrorFunc
	Channel                  = arisa.Channel
	Member                   = arisa.Member
	Notice                   = arisa.Notice
	NoticeAuthor             = arisa.NoticeAuthor
	PinnedNotice             = arisa.PinnedNotice
	OpenLink                 = arisa.OpenLink
	MessageEvent             = arisa.MessageEvent
	FeedEvent                = arisa.FeedEvent
	Event                    = arisa.Event
	Revision                 = arisa.Revision
	Credential               = arisa.Credential
	Aot                      = arisa.Aot

	PhotoAttachment      = arisa.PhotoAttachment
	MultiPhotoAttachment = arisa.MultiPhotoAttachment
	VideoAttachment      = arisa.VideoAttachment
	FileAttachment       = arisa.FileAttachment
	AudioAttachment      = arisa.AudioAttachment
	EmoticonAttachment   = arisa.EmoticonAttachment
	MapAttachment        = arisa.MapAttachment
	ProfileAttachment    = arisa.ProfileAttachment
	ReplyAttachment      = arisa.ReplyAttachment
	MentionAttachment    = arisa.MentionAttachment

	DeleteContext  = arisa.DeleteContext
	JoinContext    = arisa.JoinContext
	LeaveContext   = arisa.LeaveContext
	KickContext    = arisa.KickContext
	InviteContext  = arisa.InviteContext
	RevisedContext = arisa.RevisedContext

	KakaoLink               = arisa.KakaoLink
	KakaoLinkSendOption     = arisa.KakaoLinkSendOption
	KakaoLinkSearchFrom     = arisa.KakaoLinkSearchFrom
	KakaoLinkSearchRoomType = arisa.KakaoLinkSearchRoomType
)

const (
	MediaSingle   = arisa.MediaSingle
	MediaMultiple = arisa.MediaMultiple

	MessageTypeText     = arisa.MessageTypeText
	MessageTypeImage    = arisa.MessageTypeImage
	MessageTypeVideo    = arisa.MessageTypeVideo
	MessageTypeAudio    = arisa.MessageTypeAudio
	MessageTypeContact  = arisa.MessageTypeContact
	MessageTypeLocation = arisa.MessageTypeLocation
	MessageTypeProfile  = arisa.MessageTypeProfile
	MessageTypeFile     = arisa.MessageTypeFile
	MessageTypeReply    = arisa.MessageTypeReply
	MessageTypeFeed     = arisa.MessageTypeFeed
	MessageTypeFeedOld  = arisa.MessageTypeFeedOld

	KakaoLinkSearchAll       = arisa.KakaoLinkSearchAll
	KakaoLinkSearchFriends   = arisa.KakaoLinkSearchFriends
	KakaoLinkSearchChatRooms = arisa.KakaoLinkSearchChatRooms

	KakaoLinkRoomAll           = arisa.KakaoLinkRoomAll
	KakaoLinkRoomOpenMultiChat = arisa.KakaoLinkRoomOpenMultiChat
	KakaoLinkRoomMultiChat     = arisa.KakaoLinkRoomMultiChat
	KakaoLinkRoomDirectChat    = arisa.KakaoLinkRoomDirectChat
)

var (
	ErrNoClient         = arisa.ErrNoClient
	ErrNilChannel       = arisa.ErrNilChannel
	ErrNilChat          = arisa.ErrNilChat
	ErrChannelNoClient  = arisa.ErrChannelNoClient
	ErrInvalidChannelID = arisa.ErrInvalidChannelID
	ErrEmptyTarget      = arisa.ErrEmptyTarget
	ErrChannelNotFound  = arisa.ErrChannelNotFound

	ErrKakaoLinkLogin            = arisa.ErrKakaoLinkLogin
	ErrKakaoLink2FA              = arisa.ErrKakaoLink2FA
	ErrKakaoLinkReceiverNotFound = arisa.ErrKakaoLinkReceiverNotFound
	ErrKakaoLinkSend             = arisa.ErrKakaoLinkSend
)

func Create(addr string, opts ...BotOption) (*Bot, error) {
	return arisa.NewBot(addr, opts...)
}

func NewBot(addr string, opts ...BotOption) (*Bot, error) {
	return arisa.NewBot(addr, opts...)
}

func NewClient(addr string, opts ...ClientOption) (*Client, error) {
	return arisa.NewClient(addr, opts...)
}

func NewChatContext(c *Client, m *MessageEvent) *ChatContext {
	return arisa.NewChatContext(c, m)
}

func WithDialOptions(opts ...grpc.DialOption) ClientOption {
	return arisa.WithDialOptions(opts...)
}

func WithConn(conn grpc.ClientConnInterface) ClientOption {
	return arisa.WithConn(conn)
}

func WithHTTPClient(hc *http.Client) ClientOption {
	return arisa.WithHTTPClient(hc)
}

func WithClient(c *Client) BotOption {
	return arisa.WithClient(c)
}

func WithCallTimeout(d time.Duration) ClientOption {
	return arisa.WithCallTimeout(d)
}

func WithUploadTimeout(d time.Duration) ClientOption {
	return arisa.WithUploadTimeout(d)
}

func WithChunkSize(n int) ClientOption {
	return arisa.WithChunkSize(n)
}

func WithPrefix(prefix string) BotOption {
	return arisa.WithPrefix(prefix)
}

func WithAutoRead(enabled bool) BotOption {
	return arisa.WithAutoRead(enabled)
}

func WithIgnoreMine(ignore bool) BotOption {
	return arisa.WithIgnoreMine(ignore)
}

func WithReconnectDelay(d time.Duration) BotOption {
	return arisa.WithReconnectDelay(d)
}

func WithHandlerTimeout(d time.Duration) BotOption {
	return arisa.WithHandlerTimeout(d)
}

func WithClientOptions(opts ...ClientOption) BotOption {
	return arisa.WithClientOptions(opts...)
}

func WithMaxConcurrent(n int) BotOption {
	return arisa.WithMaxConcurrent(n)
}

func WithPerRoomOrder(enabled bool) BotOption {
	return arisa.WithPerRoomOrder(enabled)
}

func WithDrainTimeout(d time.Duration) BotOption {
	return arisa.WithDrainTimeout(d)
}

func WithMaxRoomQueue(n int) BotOption {
	return arisa.WithMaxRoomQueue(n)
}

func WithADBSerial(serial string) BotOption {
	return arisa.WithADBSerial(serial)
}

func WithAliases(names ...string) CommandOption {
	return arisa.WithAliases(names...)
}

func WithDescription(desc string) CommandOption {
	return arisa.WithDescription(desc)
}

func WithRooms(channelIDs ...int64) CommandOption {
	return arisa.WithRooms(channelIDs...)
}

func WithCooldown(d time.Duration) CommandOption {
	return arisa.WithCooldown(d)
}

func PrepareMedia(source string, opts ...MediaOption) (MediaFile, error) {
	return arisa.PrepareMedia(source, opts...)
}

var (
	WithThread                  = arisa.WithThread
	WithMessageID               = arisa.WithMessageID
	WithCount                   = arisa.WithCount
	WithLimit                   = arisa.WithLimit
	WithOpenProfilePollRate     = arisa.WithOpenProfilePollRate
	WithOpenProfileSyncInterval = arisa.WithOpenProfileSyncInterval
	WithOpenProfileCooldown     = arisa.WithOpenProfileCooldown
	WithOpenProfileRooms        = arisa.WithOpenProfileRooms
)

func WithTarget[T Target](target T) SendOption {
	return arisa.WithTarget(target)
}

func PrepareMediaBytes(data []byte, opts ...MediaOption) MediaFile {
	return arisa.PrepareMediaBytes(data, opts...)
}

func WithMediaName(name string) MediaOption {
	return arisa.WithMediaName(name)
}

func WithMediaMIME(mimeType string) MediaOption {
	return arisa.WithMediaMIME(mimeType)
}

func WithKakaoLinkSearchExact(exact bool) KakaoLinkSendOption {
	return arisa.WithKakaoLinkSearchExact(exact)
}

func WithKakaoLinkSearchFrom(from KakaoLinkSearchFrom) KakaoLinkSendOption {
	return arisa.WithKakaoLinkSearchFrom(from)
}

func WithKakaoLinkSearchRoomType(roomType KakaoLinkSearchRoomType) KakaoLinkSendOption {
	return arisa.WithKakaoLinkSearchRoomType(roomType)
}
