package arisa

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	jsonv2 "encoding/json/v2"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/keepalive"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"

	arisav1 "github.com/mini-friedegg/mio/gen/arisa/v1"
)

const (
	DefaultAddr = "127.0.0.1:3005"

	DefaultCallTimeout = 10 * time.Second

	DefaultUploadTimeout = 5 * time.Minute

	DefaultChunkSize = 64 << 10

	DefaultKeepaliveTime = 30 * time.Second

	DefaultKeepaliveTimeout = 10 * time.Second
)

type ClientOption func(*clientConfig)

type clientConfig struct {
	conn           grpc.ClientConnInterface
	dialOptions    []grpc.DialOption
	httpClient     *http.Client
	callTimeout    time.Duration
	callTimeoutSet bool
	uploadTimeout  time.Duration
	chunkSize      int
}

func WithDialOptions(opts ...grpc.DialOption) ClientOption {
	return func(c *clientConfig) { c.dialOptions = append(c.dialOptions, opts...) }
}

func WithConn(conn grpc.ClientConnInterface) ClientOption {
	return func(c *clientConfig) { c.conn = conn }
}

func WithHTTPClient(hc *http.Client) ClientOption {
	return func(c *clientConfig) { c.httpClient = hc }
}

func WithCallTimeout(d time.Duration) ClientOption {
	return func(c *clientConfig) {
		c.callTimeout = d
		c.callTimeoutSet = true
	}
}

func WithUploadTimeout(d time.Duration) ClientOption {
	return func(c *clientConfig) { c.uploadTimeout = d }
}

func WithChunkSize(n int) ClientOption {
	return func(c *clientConfig) {
		if n > 0 {
			c.chunkSize = n
		}
	}
}

type transport struct {
	addr string
	conn grpc.ClientConnInterface
	rpc  arisav1.ArisaClient
	cfg  clientConfig
}

type Client struct {
	tr *transport

	webMu sync.Mutex
	web   *webClient

	autoReadMu sync.Mutex
	autoRead   bool
	autoReadAt map[int64]time.Time

	adbSerial string

	botIDMu sync.Mutex
	botID   int64

	adbSem        chan struct{}
	longTextPaths sync.Map

	kakaoMu sync.Mutex
	kakao   map[string]*KakaoLink

	linkIDs      linkIDCache[int64]
	profileLinks linkIDCache[[2]int64]
}

func (c *Client) webSession() *webClient {
	if c == nil {
		return nil
	}
	c.webMu.Lock()
	defer c.webMu.Unlock()
	if c.web == nil {
		cfg := clientConfig{}
		if c.tr != nil {
			cfg = c.tr.cfg
		}
		c.web = newWebClient(cfg)
	}
	return c.web
}

func defaultDialOptions() []grpc.DialOption {
	return []grpc.DialOption{
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithKeepaliveParams(keepalive.ClientParameters{
			Time:                DefaultKeepaliveTime,
			Timeout:             DefaultKeepaliveTimeout,
			PermitWithoutStream: true,
		}),
	}
}

func NewClient(addr string, opts ...ClientOption) (*Client, error) {
	if addr == "" {
		addr = DefaultAddr
	}
	cfg := clientConfig{
		dialOptions:   defaultDialOptions(),
		callTimeout:   DefaultCallTimeout,
		uploadTimeout: DefaultUploadTimeout,
		chunkSize:     DefaultChunkSize,
	}
	for _, opt := range opts {
		opt(&cfg)
	}

	conn := cfg.conn
	if conn == nil {
		dialed, err := grpc.NewClient(addr, cfg.dialOptions...)
		if err != nil {
			return nil, fmt.Errorf("arisa: dial %s: %w", addr, err)
		}
		conn = dialed
	}
	c := &Client{
		tr: &transport{
			addr: addr,
			conn: conn,
			rpc:  arisav1.NewArisaClient(conn),
			cfg:  cfg,
		},
		adbSem: make(chan struct{}, 1),
		web:    newWebClient(cfg),
	}
	return c, nil
}

func (c *Client) adbSemaphore() chan struct{} {
	if c == nil {
		return nil
	}
	return c.adbSem
}

func (c *Client) ready() bool {
	return c != nil && c.tr != nil && c.tr.rpc != nil
}

func (c *Client) Addr() string {
	if c == nil || c.tr == nil {
		return ""
	}
	return c.tr.addr
}

func (c *Client) Close() error {
	if c == nil || c.tr == nil || c.tr.conn == nil {
		return nil
	}
	closer, ok := c.tr.conn.(io.Closer)
	if !ok {
		return nil
	}
	return closer.Close()
}

func (c *Client) callCtx(ctx context.Context, d time.Duration) (context.Context, context.CancelFunc) {
	return withTimeout(ctx, d)
}

func withTimeout(parent context.Context, d time.Duration) (context.Context, context.CancelFunc) {
	if parent == nil {
		parent = context.Background()
	}
	if d <= 0 {
		return parent, func() {}
	}
	if _, ok := parent.Deadline(); ok {
		return parent, func() {}
	}
	return context.WithTimeout(parent, d)
}

func uploadCtx(parent context.Context, d time.Duration) (context.Context, context.CancelFunc) {
	if parent == nil {
		parent = context.Background()
	}
	base := context.WithoutCancel(parent)
	var (
		ctx    context.Context
		cancel context.CancelFunc
	)
	if d > 0 {
		ctx, cancel = context.WithTimeout(base, d)
	} else {
		ctx, cancel = context.WithCancel(base)
	}
	stop := context.AfterFunc(parent, cancel)
	return ctx, func() {
		stop()
		cancel()
	}
}

func (c *Client) HealthCheck(ctx context.Context) error {
	if !c.ready() {
		return ErrNoClient
	}

	ctx, cancel := c.callCtx(ctx, c.tr.cfg.callTimeout)
	defer cancel()
	if _, err := c.tr.rpc.HealthCheck(ctx, &emptypb.Empty{}); err != nil {
		return fmt.Errorf("arisa: health check: %w", err)
	}
	return nil
}

func (c *Client) Reply(ctx context.Context, channelID int64, message string, threadID ...int64) error {
	if !c.ready() {
		return ErrNoClient
	}

	req := &arisav1.ReplyRequest{ChannelId: channelID, Message: message}
	if len(threadID) > 0 && threadID[0] != 0 {
		tid := threadID[0]
		req.ThreadId = &tid
	}

	ctx, cancel := c.callCtx(ctx, c.tr.cfg.callTimeout)
	defer cancel()
	if _, err := c.tr.rpc.Reply(ctx, req); err != nil {
		return fmt.Errorf("arisa: reply to %d: %w", channelID, err)
	}
	c.markReadAfterReply(channelID)
	return nil
}

func (c *Client) setAutoRead(enabled bool) {
	c.autoReadMu.Lock()
	c.autoRead = enabled
	c.autoReadMu.Unlock()
}

func (c *Client) autoReadEnabled() bool {
	c.autoReadMu.Lock()
	defer c.autoReadMu.Unlock()
	return c.autoRead
}

func (c *Client) markReadAfterReply(channelID int64) {
	if channelID == 0 || !c.autoReadEnabled() {
		return
	}
	c.autoReadMu.Lock()
	if c.autoReadAt == nil {
		c.autoReadAt = make(map[int64]time.Time)
	}
	if last, ok := c.autoReadAt[channelID]; ok && time.Since(last) < autoReadWindow {
		c.autoReadMu.Unlock()
		return
	}
	c.autoReadAt[channelID] = time.Now()
	c.autoReadMu.Unlock()
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		time.Sleep(400 * time.Millisecond)
		if !c.hasUnread(ctx, channelID) {
			return
		}
		if c.markReadViaGateway(ctx, channelID) {
			return
		}
		_ = c.MarkRead(ctx, channelID)
		if !c.hasUnread(ctx, channelID) {
			return
		}
		_ = c.EnterChannel(ctx, channelID)
	}()
}

func (c *Client) ReadChannel(ctx context.Context, channelID int64) error {
	if !c.ready() {
		return ErrNoClient
	}
	if err := c.EnterChannel(ctx, channelID); err != nil {
		return err
	}
	return c.MarkRead(ctx, channelID)
}

func (c *Client) MarkRead(ctx context.Context, channelID int64) error {
	if !c.ready() {
		return ErrNoClient
	}

	ctx, cancel := c.callCtx(ctx, c.tr.cfg.callTimeout)
	defer cancel()
	if _, err := c.tr.rpc.MarkRead(ctx, &arisav1.MarkReadRequest{ChannelId: channelID}); err != nil {
		return fmt.Errorf("arisa: mark read %d: %w", channelID, err)
	}
	return nil
}

func (c *Client) EnterChannel(ctx context.Context, channelID int64) error {
	if !c.ready() {
		return ErrNoClient
	}

	ctx, cancel := c.callCtx(ctx, c.tr.cfg.callTimeout)
	defer cancel()
	if _, err := c.tr.rpc.EnterChannel(ctx, &arisav1.EnterChannelRequest{ChannelId: channelID}); err != nil {
		return fmt.Errorf("arisa: enter channel %d: %w", channelID, err)
	}
	return nil
}

func sendMediaFiles(ctx context.Context, c *Client, channelID int64, files []MediaFile, mode ...MediaMode) error {
	var total int
	for _, f := range files {
		total += len(f.Data)
	}
	if total > 1<<20 {
		return c.SendMediaByChunk(ctx, channelID, files, mode...)
	}
	return c.SendMedia(ctx, channelID, files, mode...)
}

func (c *Client) SendMedia(ctx context.Context, channelID int64, files []MediaFile, mode ...MediaMode) error {
	if !c.ready() {
		return ErrNoClient
	}
	if channelID == 0 {
		return ErrInvalidChannelID
	}

	if len(files) == 0 {
		return fmt.Errorf("arisa: send media: no files")
	}

	ctx, cancel := c.callCtx(ctx, c.tr.cfg.callTimeout)
	defer cancel()
	req := &arisav1.SendMediaRequest{
		ChannelId: channelID,
		Mode:      resolveMode(mode),
		Files:     toProtoFiles(files),
	}
	if _, err := c.tr.rpc.SendMedia(ctx, req); err != nil {
		return fmt.Errorf("arisa: send media to %d: %w", channelID, err)
	}
	c.markReadAfterReply(channelID)
	return nil
}

func (c *Client) SendMediaByChunk(ctx context.Context, channelID int64, files []MediaFile, mode ...MediaMode) error {
	if !c.ready() {
		return ErrNoClient
	}
	if channelID == 0 {
		return ErrInvalidChannelID
	}

	if len(files) == 0 {
		return fmt.Errorf("arisa: send media: no files")
	}

	ctx, cancel := uploadCtx(ctx, c.tr.cfg.uploadTimeout)
	defer cancel()
	stream, err := c.tr.rpc.SendMediaByChunk(ctx)
	if err != nil {
		return fmt.Errorf("arisa: send media stream: %w", err)
	}

	err = stream.Send(&arisav1.SendMediaByChunkRequest{
		Payload: &arisav1.SendMediaByChunkRequest_Metadata{
			Metadata: &arisav1.SendMediaByChunkMetadata{
				ChannelId: channelID,
				FileCount: uint32(len(files)),
				Mode:      resolveMode(mode),
			},
		},
	})
	if err != nil {
		return fmt.Errorf("arisa: send media metadata: %w", err)
	}

	for i, f := range files {
		f = f.withDefaults(i)
		if err := stream.Send(&arisav1.SendMediaByChunkRequest{
			Payload: &arisav1.SendMediaByChunkRequest_FileMetadata{
				FileMetadata: &arisav1.MediaFileMetadata{
					FileName:    f.Name,
					FileSize:    uint64(len(f.Data)),
					ContentType: f.MIME,
				},
			},
		}); err != nil {
			return fmt.Errorf("arisa: send file metadata %q: %w", f.Name, err)
		}
		for off := 0; off < len(f.Data); off += c.tr.cfg.chunkSize {
			end := min(off+c.tr.cfg.chunkSize, len(f.Data))
			if err := stream.Send(&arisav1.SendMediaByChunkRequest{
				Payload: &arisav1.SendMediaByChunkRequest_Chunk{Chunk: f.Data[off:end]},
			}); err != nil {
				return fmt.Errorf("arisa: send chunk %d of %q: %w", off, f.Name, err)
			}
		}
	}

	if err := stream.CloseSend(); err != nil {
		return fmt.Errorf("arisa: finish media upload: %w", err)
	}
	if _, err := stream.CloseAndRecv(); err != nil {
		return fmt.Errorf("arisa: media upload failed: %w", err)
	}
	c.markReadAfterReply(channelID)
	return nil
}

func (c *Client) GetUser(ctx context.Context, channelID, userID int64) (*User, error) {
	if !c.ready() {
		return nil, ErrNoClient
	}

	ctx, cancel := c.callCtx(ctx, c.tr.cfg.callTimeout)
	defer cancel()
	res, err := c.tr.rpc.GetUser(ctx, &arisav1.GetUserRequest{ChannelId: channelID, UserId: userID})
	if err != nil {
		return nil, fmt.Errorf("arisa: get user %d: %w", userID, err)
	}
	return userFromProto(res), nil
}

func (c *Client) GetUsers(ctx context.Context, channelID int64, userIDs []int64) ([]*User, error) {
	if !c.ready() {
		return nil, ErrNoClient
	}

	ctx, cancel := c.callCtx(ctx, c.tr.cfg.callTimeout)
	defer cancel()
	res, err := c.tr.rpc.GetUsers(ctx, &arisav1.GetUsersRequest{ChannelId: channelID, UserIds: userIDs})
	if err != nil {
		return nil, fmt.Errorf("arisa: get users: %w", err)
	}
	users := make([]*User, 0, len(res.GetMembers()))
	for _, m := range res.GetMembers() {
		users = append(users, userFromProto(m))
	}
	return users, nil
}

func (c *Client) GetChannel(ctx context.Context, channelID int64) (*Channel, error) {
	if !c.ready() {
		return nil, ErrNoClient
	}

	ctx, cancel := c.callCtx(ctx, c.tr.cfg.callTimeout)
	defer cancel()
	res, err := c.tr.rpc.GetChannel(ctx, &arisav1.GetChannelRequest{ChannelId: channelID})
	if err != nil {
		return nil, fmt.Errorf("arisa: get channel %d: %w", channelID, err)
	}
	ch := channelFromProto(res)
	c.fillLinkID(ctx, ch)
	c.fillWarehouse(ctx, ch)
	return ch, nil
}

func (c *Client) GetMessage(ctx context.Context, channelID, messageID int64) (*MessageEvent, error) {
	if !c.ready() {
		return nil, ErrNoClient
	}

	ctx, cancel := c.callCtx(ctx, c.tr.cfg.callTimeout)
	defer cancel()
	res, err := c.tr.rpc.GetMessage(ctx, &arisav1.GetMessageRequest{ChannelId: channelID, MessageId: messageID})
	if err != nil {
		return nil, fmt.Errorf("arisa: get message %d: %w", messageID, err)
	}
	return messageFromProto(res.GetMessage()), nil
}

func (c *Client) GetMessages(ctx context.Context, channelID int64, messageIDs []int64) ([]*MessageEvent, error) {
	if !c.ready() {
		return nil, ErrNoClient
	}

	ctx, cancel := c.callCtx(ctx, c.tr.cfg.callTimeout)
	defer cancel()
	res, err := c.tr.rpc.GetMessages(ctx, &arisav1.GetMessagesRequest{ChannelId: channelID, MessageIds: messageIDs})
	if err != nil {
		return nil, fmt.Errorf("arisa: get messages: %w", err)
	}
	out := make([]*MessageEvent, 0, len(res.GetEvents()))
	for _, ev := range res.GetEvents() {
		if m := messageFromProto(ev.GetMessage()); m != nil {
			out = append(out, m)
		}
	}
	return out, nil
}

func (c *Client) getMessagesOneByOne(ctx context.Context, channelID int64, messageIDs []int64) ([]*MessageEvent, error) {
	out := make([]*MessageEvent, 0, len(messageIDs))
	var firstErr error
	for _, id := range messageIDs {
		m, err := c.GetMessage(ctx, channelID, id)
		if err != nil {
			if firstErr == nil {
				firstErr = err
			}
			if isTransportError(err) {
				break
			}
			continue
		}
		if m != nil {
			out = append(out, m)
		}
	}
	if len(out) == 0 && firstErr != nil {
		return nil, firstErr
	}
	return out, nil
}

func isTransportError(err error) bool {
	switch status.Code(err) {
	case codes.Unavailable, codes.DeadlineExceeded, codes.Canceled, codes.ResourceExhausted:
		return true
	default:
		return false
	}
}

func (c *Client) RawQuery(ctx context.Context, sql string, params ...any) ([]map[string]any, error) {
	return c.rawQuery(ctx, sql, 0, params...)
}

func (c *Client) rawQuery(ctx context.Context, sql string, limit int, params ...any) ([]map[string]any, error) {
	if !c.ready() {
		return nil, ErrNoClient
	}

	paramsJSON := "[]"
	if len(params) > 0 {
		encoded, err := marshalQueryParams(params)
		if err != nil {
			return nil, fmt.Errorf("arisa: marshal query params: %w", err)
		}
		paramsJSON = encoded
	}

	req := &arisav1.RawQueryRequest{Sql: sql, ParamsJson: paramsJSON}
	if limit > 0 {
		n := uint32(limit)
		req.Limit = &n
	}

	ctx, cancel := c.callCtx(ctx, c.tr.cfg.callTimeout)
	defer cancel()
	res, err := c.tr.rpc.RawQuery(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("arisa: raw query: %w", err)
	}

	rows := make([]map[string]any, 0, len(res.GetRowsJson()))
	for i, raw := range res.GetRowsJson() {
		value, err := decodeJSONString(raw)
		if err != nil {
			return nil, fmt.Errorf("arisa: decode row %d: %w", i, err)
		}
		row, ok := value.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("arisa: decode row %d: not a JSON object", i)
		}
		rows = append(rows, row)
	}
	return rows, nil
}

func marshalQueryParams(params []any) (string, error) {
	if !queryParamsPlain(params) {
		raw, err := jsonv2.Marshal(params, jsonMarshalOptions)
		if err != nil {
			return "", err
		}
		return string(raw), nil
	}
	out := make([]byte, 0, 2+len(params)*8)
	out = append(out, '[')
	for i, param := range params {
		if i > 0 {
			out = append(out, ',')
		}
		switch value := param.(type) {
		case int64:
			out = strconv.AppendInt(out, value, 10)
		case int:
			out = strconv.AppendInt(out, int64(value), 10)
		case int32:
			out = strconv.AppendInt(out, int64(value), 10)
		case uint64:
			out = strconv.AppendUint(out, value, 10)
		}
	}
	out = append(out, ']')
	return string(out), nil
}

func queryParamsPlain(params []any) bool {
	for _, param := range params {
		switch param.(type) {
		case int64, int, int32, uint64:
		default:
			return false
		}
	}
	return true
}

func (c *Client) Decrypt(ctx context.Context, ciphertext string, enc uint32, userID ...int64) (string, error) {
	if !c.ready() {
		return "", ErrNoClient
	}

	req := &arisav1.DecryptRequest{Ciphertext: ciphertext, Enc: enc}
	if len(userID) > 0 && userID[0] != 0 {
		uid := userID[0]
		req.UserId = &uid
	}

	ctx, cancel := c.callCtx(ctx, c.tr.cfg.callTimeout)
	defer cancel()
	res, err := c.tr.rpc.Decrypt(ctx, req)
	if err != nil {
		return "", fmt.Errorf("arisa: decrypt: %w", err)
	}
	return res.GetPlaintext(), nil
}

func (c *Client) GetCredential(ctx context.Context) (*Credential, error) {
	if !c.ready() {
		return nil, ErrNoClient
	}

	ctx, cancel := c.callCtx(ctx, c.tr.cfg.callTimeout)
	defer cancel()
	res, err := c.tr.rpc.GetCredential(ctx, &emptypb.Empty{})
	if err != nil {
		return nil, fmt.Errorf("arisa: get credential: %w", err)
	}
	deviceUUID := bareDeviceUUID(res.GetDeviceUuid())
	return &Credential{
		AccessToken:   res.GetAccessToken(),
		RefreshToken:  res.GetRefreshToken(),
		DeviceUUID:    deviceUUID,
		Authorization: res.GetAccessToken() + "-" + deviceUUID,
	}, nil
}

func bareDeviceUUID(deviceUUID string) string {
	if i := strings.LastIndexByte(deviceUUID, '@'); i >= 0 {
		if bare := deviceUUID[i+1:]; bare != "" {
			return bare
		}
	}
	return deviceUUID
}

func (c *Client) GetBot(ctx context.Context, channelID ...int64) (*User, error) {
	if !c.ready() {
		return nil, ErrNoClient
	}

	var (
		rows []map[string]any
		err  error
	)
	if len(channelID) > 0 && channelID[0] != 0 {
		rows, err = c.RawQuery(ctx, channelBotUserQuery, channelID[0])
		if err == nil && len(rows) == 0 {
			rows, err = c.RawQuery(ctx, botUserQuery)
		}
	} else {
		rows, err = c.RawQuery(ctx, botUserQuery)
	}
	if err != nil {
		return nil, fmt.Errorf("arisa: get bot: %w", err)
	}
	if len(rows) == 0 {
		return nil, fmt.Errorf("arisa: bot user_id not found in chat_logs")
	}
	botID := toInt64(rows[0]["user_id"])
	if botID == 0 {
		return nil, fmt.Errorf("arisa: invalid bot user_id")
	}
	if len(channelID) > 0 && channelID[0] != 0 {
		if u, err := c.GetUser(ctx, channelID[0], botID); err == nil && u != nil {
			return u, nil
		}
	}
	return &User{ID: botID}, nil
}

func (c *Client) GetAot(ctx context.Context) (*Aot, error) {
	if !c.ready() {
		return nil, ErrNoClient
	}

	cred, err := c.GetCredential(ctx)
	if err != nil {
		return nil, err
	}
	return &Aot{DeviceUUID: cred.DeviceUUID, AccessToken: cred.AccessToken}, nil
}

func (c *Client) SubscribeEvents(ctx context.Context) (*EventStream, error) {
	if !c.ready() {
		return nil, ErrNoClient
	}
	if c == nil || c.tr.rpc == nil {
		return nil, ErrNoClient
	}
	if ctx == nil {
		ctx = context.Background()
	}
	ctx, cancel := context.WithCancel(ctx)
	stream, err := c.tr.rpc.SubscribeEvents(ctx, &arisav1.SubscribeEventsRequest{})
	if err != nil {
		cancel()
		return nil, fmt.Errorf("arisa: subscribe events: %w", err)
	}
	return &EventStream{stream: stream, cancel: cancel}, nil
}

type EventStream struct {
	stream arisav1.Arisa_SubscribeEventsClient
	cancel context.CancelFunc
	once   sync.Once
}

func (s *EventStream) Recv() (*Event, error) {
	if s == nil || s.stream == nil {
		return nil, io.EOF
	}
	raw, err := s.stream.Recv()
	if err != nil {
		return nil, err
	}
	return eventFromProto(raw), nil
}

func (s *EventStream) Close() error {
	if s == nil {
		return nil
	}
	var err error
	s.once.Do(func() {
		if s.cancel != nil {
			s.cancel()
		}
		if s.stream != nil {
			err = s.stream.CloseSend()
		}
	})
	return err
}

func (c *Client) longTextCache() *sync.Map {
	if c == nil {
		return nil
	}
	return &c.longTextPaths
}

func (c *Client) botUserID(ctx context.Context, channelID int64) int64 {
	c.botIDMu.Lock()
	cached := c.botID
	c.botIDMu.Unlock()
	if cached != 0 {
		return cached
	}
	bot, err := c.GetBot(ctx, channelID)
	if err != nil || bot == nil || bot.ID == 0 {
		return 0
	}
	c.botIDMu.Lock()
	c.botID = bot.ID
	c.botIDMu.Unlock()
	return bot.ID
}

func (c *Client) markReadViaGateway(ctx context.Context, channelID int64) bool {
	if channelID == 0 || c.adbSerial == "" {
		return false
	}
	userID := c.botUserID(ctx, channelID)
	if userID == 0 {
		return false
	}
	path, err := adbExecutable()
	if err != nil {
		return false
	}
	unlock, err := lockAdb(ctx, c)
	if err != nil {
		return false
	}
	defer unlock()
	if _, err := adbCommand(ctx, path, c.adbSerial, "shell", "am", "start",
		"-n", "com.kakao.talk/.notification.NotificationGatewayActivity",
		"-a", "com.kakao.talk.notification.action.CHAT_ROOM",
		"--el", "chat_id", strconv.FormatInt(channelID, 10),
		"--el", "user_id", strconv.FormatInt(userID, 10),
		"-f", "0x10000000"); err != nil {
		return false
	}
	return !c.hasUnread(ctx, channelID)
}

func (c *Client) hasUnread(ctx context.Context, channelID int64) bool {
	rows, err := c.RawQuery(ctx, unreadCountQuery, channelID)
	if err != nil || len(rows) == 0 {
		return false
	}
	switch n := rows[0]["unread_count"].(type) {
	case int64:
		return n > 0
	case int:
		return n > 0
	case float64:
		return n > 0
	}
	return false
}
