package arisa

import (
	"context"
	"net/http"
	"sync"
	"time"
)

// A ChatContext or Channel talks to the device through these roles, not
// through the concrete Client. *Client is the production implementation.

type sender interface {
	Reply(ctx context.Context, channelID int64, message string, threadID ...int64) error
	SendMedia(ctx context.Context, channelID int64, files []MediaFile, mode ...MediaMode) error
	SendMediaByChunk(ctx context.Context, channelID int64, files []MediaFile, mode ...MediaMode) error
	MarkRead(ctx context.Context, channelID int64) error
	EnterChannel(ctx context.Context, channelID int64) error
}

type reader interface {
	GetUser(ctx context.Context, channelID, userID int64) (*User, error)
	GetUsers(ctx context.Context, channelID int64, userIDs []int64) ([]*User, error)
	GetChannel(ctx context.Context, channelID int64) (*Channel, error)
	GetMessage(ctx context.Context, channelID, messageID int64) (*MessageEvent, error)
	GetMessages(ctx context.Context, channelID int64, messageIDs []int64) ([]*MessageEvent, error)
	RawQuery(ctx context.Context, sql string, params ...any) ([]map[string]any, error)
	Decrypt(ctx context.Context, ciphertext string, enc uint32, userID ...int64) (string, error)
}

type clientAPI interface {
	sender
	reader

	ready() bool
	channelCallTimeout() time.Duration
	mediaHTTPClient() *http.Client
	adbSemaphore() chan struct{}

	GetBot(ctx context.Context, channelID ...int64) (*User, error)
	getMessagesOneByOne(ctx context.Context, channelID int64, messageIDs []int64) ([]*MessageEvent, error)
	fillLinkID(ctx context.Context, ch *Channel)
	profileLinkID(ctx context.Context, ch *Channel, user *User) int64
	kakaoLink(appKey, origin string) *KakaoLink
	longTextCache() *sync.Map

	ensureWebSession(ctx context.Context) error
	openChatMembers(ctx context.Context, channelID int64) ([]*Member, error)
	chatRoomMembers(ctx context.Context, ch *Channel) ([]*Member, error)
	profileImageURLInChannel(ctx context.Context, channelID, userID int64) (string, error)
	rawQuery(ctx context.Context, sql string, limit int, params ...any) ([]map[string]any, error)
	webHTTP() *http.Client
	hasWebSession() bool
	resetWebSession()
	getTGT(ctx context.Context) (string, error)
	talkboardURL() string
}

func (c *Client) adbSemaphore() chan struct{} {
	if c == nil {
		return nil
	}
	return c.adbSem
}

func (c *Client) mediaHTTPClient() *http.Client {
	if c == nil {
		return nil
	}
	return c.mediaHTTP
}
