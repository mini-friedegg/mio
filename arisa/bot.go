package arisa

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"reflect"
	"runtime/debug"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

type Handler func(ctx *ChatContext) error

type Middleware func(ctx *ChatContext, next Handler) error

type FeedHandler func(ev *FeedEvent) error

type ChatFunc interface {
	~func(*ChatContext) | ~func(*ChatContext) error | ~func(*ChatContext, *Channel) | ~func(*ChatContext, *Channel) error
}

type MiddlewareFunc interface {
	~func(*ChatContext, Handler) error
}

type AnyHandler interface {
	~func(*ChatContext) | ~func(*ChatContext) error |
		~func(*ChatContext, *Channel) | ~func(*ChatContext, *Channel) error |
		~func(*FeedEvent) | ~func(*FeedEvent) error |
		~func(*DeleteContext) | ~func(*DeleteContext) error |
		~func(*JoinContext) | ~func(*JoinContext) error |
		~func(*LeaveContext) | ~func(*LeaveContext) error |
		~func(*KickContext) | ~func(*KickContext) error |
		~func(*InviteContext) | ~func(*InviteContext) error |
		~func(*RevisedContext) | ~func(*RevisedContext) error |
		~func(*PanicInfo) | ~func(*PanicInfo) error
}

type CommandOption func(*command)

type command struct {
	trigger     string
	aliases     []string
	description string
	rooms       map[int64]struct{}
	cooldown    time.Duration
	handler     Handler
}

func WithAliases(names ...string) CommandOption {
	return func(c *command) { c.aliases = append(c.aliases, names...) }
}

func WithDescription(desc string) CommandOption {
	return func(c *command) { c.description = desc }
}

func WithRooms(channelIDs ...int64) CommandOption {
	return func(c *command) {
		if len(channelIDs) == 0 {
			c.rooms = nil
			return
		}
		c.rooms = make(map[int64]struct{}, len(channelIDs))
		for _, id := range channelIDs {
			c.rooms[id] = struct{}{}
		}
	}
}

func WithCooldown(d time.Duration) CommandOption {
	return func(c *command) { c.cooldown = d }
}

type BotOption func(*Bot) error

type PanicInfo struct {
	Where string
	Value any
	Stack []byte

	Chat      *ChatContext
	ChannelID int64
	MessageID int64
}

type PanicFunc interface {
	~func(*PanicInfo) | ~func(*PanicInfo) error
}

type PanicHandler func(*PanicInfo) error

func WithPrefix(prefix string) BotOption {
	return func(b *Bot) error {
		b.prefix = prefix
		return nil
	}
}

func WithIgnoreMine(ignore bool) BotOption {
	return func(b *Bot) error {
		b.ignoreMine = ignore
		return nil
	}
}

func WithReconnectDelay(d time.Duration) BotOption {
	return func(b *Bot) error {
		if d > 0 {
			b.reconnectDelay = d
		}
		return nil
	}
}

func WithHandlerTimeout(d time.Duration) BotOption {
	return func(b *Bot) error {
		if d > 0 {
			b.handlerTimeout = d
		}
		return nil
	}
}

func WithClientOptions(opts ...ClientOption) BotOption {
	return func(b *Bot) error {
		b.clientOptions = append(b.clientOptions, opts...)
		return nil
	}
}

type Bot struct {
	addr string

	prefix         string
	ignoreMine     bool
	reconnectDelay time.Duration
	handlerTimeout time.Duration
	seenLimit      int
	logger         *log.Logger

	maxConcurrent int
	perRoomOrder  bool
	drainTimeout  time.Duration
	sem           chan struct{}

	client *Client

	clientOptions []ClientOption

	middlewares  []Middleware
	commands     []*command
	chatHandlers []Handler
	feedHandlers []FeedHandler

	deleteHandlers  []DeleteHandler
	joinHandlers    []JoinHandler
	leaveHandlers   []LeaveHandler
	kickHandlers    []KickHandler
	inviteHandlers  []InviteHandler
	revisedHandlers []RevisedHandler
	panicHandlers   []PanicHandler

	regMu sync.RWMutex

	mu            sync.Mutex
	cooldowns     map[cooldownKey]time.Time
	cooldownCalls uint64
	seen          map[int64]struct{}
	seenOrder     []int64
	watermark     int64

	roomsMu sync.Mutex
	rooms   map[int64]*roomQueue

	inflight tracker

	gen   atomic.Uint64
	state atomic.Pointer[botState]

	closed    chan struct{}
	closeOnce sync.Once

	streamMu sync.Mutex
	stream   *EventStream
}

type botState struct {
	gen          uint64
	handler      Handler
	commands     []*command
	triggers     map[string]*command
	chatHandlers []Handler
	middlewares  []Middleware
	feed         []FeedHandler
	deletes      []DeleteHandler
	joins        []JoinHandler
	leaves       []LeaveHandler
	kicks        []KickHandler
	invites      []InviteHandler
	revised      []RevisedHandler
	panics       []PanicHandler
}

type cooldownKey struct {
	channelID int64
	userID    int64
	trigger   string
}

const (
	cooldownLimit      = 4096
	cooldownSweepEvery = 256
	cooldownRetention  = 24 * time.Hour
)

func NewBot(addr string, opts ...BotOption) (*Bot, error) {
	if addr == "" {
		addr = DefaultAddr
	}
	b := &Bot{
		addr:           addr,
		prefix:         ".",
		ignoreMine:     true,
		reconnectDelay: 2 * time.Second,
		handlerTimeout: 10 * time.Second,
		seenLimit:      5000,
		logger:         log.Default(),
		maxConcurrent:  defaultMaxConcurrent,
		perRoomOrder:   true,
		drainTimeout:   defaultDrainTimeout,
		cooldowns:      make(map[cooldownKey]time.Time),
		seen:           make(map[int64]struct{}),
		closed:         make(chan struct{}),
	}
	for _, opt := range opts {
		if err := opt(b); err != nil {
			return nil, err
		}
	}
	if b.maxConcurrent > 0 {
		b.sem = make(chan struct{}, b.maxConcurrent)
	}

	c, err := NewClient(b.addr, b.clientOptions...)
	if err != nil {
		return nil, err
	}
	b.client = c
	return b, nil
}

func (b *Bot) Client() *Client { return b.client }

func (b *Bot) GetChannel[T Target](ctx context.Context, target T) (*Channel, error) {
	if b == nil {
		return nil, ErrNoClient
	}
	return resolveChannel(orBackground(ctx), b.client, b, target)
}

func (b *Bot) GetChannels[T Target](ctx context.Context, target T) ([]*Channel, error) {
	if b == nil {
		return nil, ErrNoClient
	}
	return resolveChannels(orBackground(ctx), b.client, b, target)
}

func (b *Bot) Reply[T Target](ctx context.Context, target T, text string, opts ...SendOption) error {
	if b == nil {
		return ErrNoClient
	}
	ctx = orBackground(ctx)
	cfg := newSendConfig(opts)
	channelID, err := botChannelID(ctx, b.client, b, &cfg, target)
	if err != nil {
		return err
	}
	return replyToChannel(ctx, b.client, channelID, text, cfg.threadID(0))
}

func (b *Bot) ReplyMarkdown[T Target](ctx context.Context, target T, text string, opts ...SendOption) error {
	if b == nil {
		return ErrNoClient
	}
	ctx = orBackground(ctx)
	cfg := newSendConfig(opts)
	channelID, err := botChannelID(ctx, b.client, b, &cfg, target)
	if err != nil {
		return err
	}
	return sendMarkdown(ctx, channelID, text)
}

func (b *Bot) ReplyRawMarkdown[T Target](ctx context.Context, target T, text string, rich RichText, opts ...SendOption) error {
	if b == nil {
		return ErrNoClient
	}
	ctx = orBackground(ctx)
	cfg := newSendConfig(opts)
	channelID, err := botChannelID(ctx, b.client, b, &cfg, target)
	if err != nil {
		return err
	}
	return sendRawMarkdown(ctx, channelID, text, rich)
}

func resolveChannel[T Target](ctx context.Context, c *Client, b *Bot, target T) (*Channel, error) {
	if !c.ready() {
		return nil, ErrNoClient
	}
	ctx, cancel := withTimeout(ctx, replyLookupTimeout)
	defer cancel()

	id, err := channelIDFor(ctx, c, target)
	if err != nil {
		return nil, err
	}
	if info, err := c.GetChannel(ctx, id); err == nil && info != nil {
		info.client = c
		info.bot = b
		return info, nil
	}
	return &Channel{client: c, bot: b, ID: id}, nil
}

func resolveChannels[T Target](ctx context.Context, c *Client, b *Bot, target T) ([]*Channel, error) {
	if !c.ready() {
		return nil, ErrNoClient
	}
	ctx, cancel := withTimeout(ctx, replyLookupTimeout)
	defer cancel()

	if id, ok := targetChannelID(target); ok {
		if id == 0 {
			return nil, ErrInvalidChannelID
		}
		return channelsByIDs(ctx, c, b, []int64{id}), nil
	}
	name := targetChannelName(target)
	if name == "" {
		return nil, ErrEmptyTarget
	}
	ids, err := findChannelIDsByName(ctx, c, name)
	if err != nil {
		return nil, err
	}
	if len(ids) == 0 {
		return nil, fmt.Errorf("%w: %s", ErrChannelNotFound, name)
	}
	return channelsByIDs(ctx, c, b, ids), nil
}

func targetChannelID[T Target](target T) (int64, bool) {
	switch value := any(target).(type) {
	case int64:
		return value, true
	case int:
		return int64(value), true
	case int32:
		return int64(value), true
	}
	value := reflect.ValueOf(target)
	switch value.Kind() {
	case reflect.Int, reflect.Int32, reflect.Int64:
		return value.Int(), true
	}
	return 0, false
}

func targetChannelName[T Target](target T) string {
	if value, ok := any(target).(string); ok {
		return strings.TrimSpace(value)
	}
	value := reflect.ValueOf(target)
	if value.Kind() == reflect.String {
		return strings.TrimSpace(value.String())
	}
	return ""
}

func channelIDFor[T Target](ctx context.Context, c *Client, target T) (int64, error) {
	if id, ok := targetChannelID(target); ok {
		if id == 0 {
			return 0, ErrInvalidChannelID
		}
		return id, nil
	}
	name := targetChannelName(target)
	if name == "" {
		return 0, ErrEmptyTarget
	}
	return findChannelIDByName(ctx, c, name)
}

func channelsByIDs(ctx context.Context, c *Client, b *Bot, ids []int64) []*Channel {
	out := make([]*Channel, 0, len(ids))
	for _, id := range ids {
		if id == 0 {
			continue
		}
		if info, err := c.GetChannel(ctx, id); err == nil && info != nil {
			info.client = c
			info.bot = b
			out = append(out, info)
			continue
		}
		out = append(out, &Channel{client: c, bot: b, ID: id})
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func findChannelIDByName(ctx context.Context, c *Client, name string) (int64, error) {
	ids, err := findChannelIDsByName(ctx, c, name)
	if err != nil {
		return 0, err
	}
	if len(ids) == 0 {
		return 0, fmt.Errorf("%w: %s", ErrChannelNotFound, name)
	}
	return ids[0], nil
}

func findChannelIDsByName(ctx context.Context, c *Client, name string) ([]int64, error) {
	rooms, err := c.chatRoomRows(ctx)
	if err != nil {
		return nil, err
	}

	fields := make([]chatRowFields, len(rooms))
	var linkIDs, displayIDs []int64
	linkSeen := make(map[int64]struct{}, len(rooms))
	displaySeen := make(map[int64]struct{}, len(rooms)*2)
	for i, row := range rooms {
		fields[i] = chatRowFieldsOf(row)
		if id := fields[i].linkID; id != 0 {
			if _, ok := linkSeen[id]; !ok {
				linkSeen[id] = struct{}{}
				linkIDs = append(linkIDs, id)
			}
		}
		for _, id := range fields[i].displayIDs {
			if _, ok := displaySeen[id]; !ok {
				displaySeen[id] = struct{}{}
				displayIDs = append(displayIDs, id)
			}
		}
	}

	openNames := c.openLinkNames(ctx, linkIDs)
	nicknames := c.userNicknames(ctx, displayIDs)
	wantedID, _ := strconv.ParseInt(name, 10, 64)

	ids := make([]int64, 0, 1)
	seen := make(map[int64]struct{}, 1)
	for i, row := range rooms {
		ch := c.channelFromFields(fields[i], row, openNames, nicknames)
		if ch.ID == 0 || (ch.Name != name && ch.ID != wantedID) {
			continue
		}
		if _, ok := seen[ch.ID]; ok {
			continue
		}
		seen[ch.ID] = struct{}{}
		ids = append(ids, ch.ID)
	}
	return ids, nil
}

func rowInt64(row map[string]any, key string) int64 {
	return toInt64(row[key])
}

func rowString(row map[string]any, key string) string {
	v := row[key]
	switch value := v.(type) {
	case nil:
		return ""
	case string:
		return value
	case int64:
		return strconv.FormatInt(value, 10)
	case float64:
		return strconv.FormatFloat(value, 'f', -1, 64)
	case []byte:
		return string(value)
	}
	s := fmt.Sprint(v)
	if s == "<nil>" || s == "null" {
		return ""
	}
	return s
}

func (b *Bot) GetAot(ctx context.Context) (*Aot, error) {
	if b == nil || b.client == nil {
		return nil, ErrNoClient
	}
	ctx, cancel := withTimeout(orBackground(ctx), 10*time.Second)
	defer cancel()
	return b.client.GetAot(ctx)
}

func (b *Bot) Use[T MiddlewareFunc](mw T) *Bot {
	if b == nil || isNilFunc(mw) {
		return b
	}
	b.regMu.Lock()
	b.middlewares = append(b.middlewares, Middleware(mw))
	b.regMu.Unlock()
	b.gen.Add(1)
	return b
}

func (b *Bot) Command[T ChatFunc](trigger string, handler T, opts ...CommandOption) *Bot {
	h := adaptChat(handler)
	if h == nil {
		panic("arisa: Bot.Command called with a nil handler")
	}
	cmd := &command{trigger: b.normalizeTrigger(trigger), handler: h}
	for _, opt := range opts {
		opt(cmd)
	}
	for i, a := range cmd.aliases {
		cmd.aliases[i] = b.normalizeTrigger(a)
	}
	b.regMu.Lock()
	b.commands = append(b.commands, cmd)
	b.regMu.Unlock()
	b.gen.Add(1)
	return b
}

func (b *Bot) OnChat[T ChatFunc](handler T) *Bot {
	if h := adaptChat(handler); h != nil {
		b.regMu.Lock()
		b.chatHandlers = append(b.chatHandlers, h)
		b.regMu.Unlock()
		b.gen.Add(1)
	}
	return b
}

func (b *Bot) OnFeed[T FeedFunc](handler T) *Bot {
	if h := adaptFeedEvent[FeedEvent]("OnFeed", handler); h != nil {
		b.regMu.Lock()
		b.feedHandlers = append(b.feedHandlers, h)
		b.regMu.Unlock()
		b.gen.Add(1)
	}
	return b
}

func (b *Bot) On[T AnyHandler](event string, handler T) *Bot {
	if err := b.OnE(event, handler); err != nil {
		panic(err)
	}
	return b
}

func (b *Bot) OnE[T AnyHandler](event string, handler T) error {
	if b == nil {
		return ErrNoClient
	}
	switch strings.ToLower(strings.TrimSpace(event)) {
	case "chat", "message":
		h, err := adaptChatErr(handler)
		if err != nil {
			return err
		}
		if h != nil {
			b.OnChat(h)
		}
	case "feed":
		h, err := adaptFeedEventErr[FeedEvent]("OnFeed", handler)
		if err != nil {
			return err
		}
		if h != nil {
			b.OnFeed(h)
		}
	case "delete", "deleted":
		h, err := adaptFeedEventErr[DeleteContext]("OnDelete", handler)
		if err != nil {
			return err
		}
		if h != nil {
			b.OnDelete(h)
		}
	case "join", "joined":
		h, err := adaptFeedEventErr[JoinContext]("OnJoin", handler)
		if err != nil {
			return err
		}
		if h != nil {
			b.OnJoin(h)
		}
	case "leave", "left":
		h, err := adaptFeedEventErr[LeaveContext]("OnLeave", handler)
		if err != nil {
			return err
		}
		if h != nil {
			b.OnLeave(h)
		}
	case "kick", "kicked":
		h, err := adaptFeedEventErr[KickContext]("OnKick", handler)
		if err != nil {
			return err
		}
		if h != nil {
			b.OnKick(h)
		}
	case "invite", "invited", "group_invite":
		h, err := adaptFeedEventErr[InviteContext]("OnInvite", handler)
		if err != nil {
			return err
		}
		if h != nil {
			b.OnInvite(h)
		}
	case "revised", "revise", "edited", "changed", "message_changed":
		h, err := adaptFeedEventErr[RevisedContext]("OnRevised", handler)
		if err != nil {
			return err
		}
		if h != nil {
			b.OnRevised(h)
		}
	case "panic":
		h, err := adaptFeedEventErr[PanicInfo]("OnPanic", handler)
		if err != nil {
			return err
		}
		if h != nil {
			b.OnPanic(h)
		}
	default:
		return fmt.Errorf("arisa: Bot.On unknown event %q", event)
	}
	return nil
}

func adaptChat(handler any) Handler {
	h, err := adaptChatErr(handler)
	if err != nil {
		panic(err)
	}
	return h
}

func adaptChatErr(handler any) (Handler, error) {
	if isNilFunc(handler) {
		return nil, nil
	}
	switch fn := handler.(type) {
	case func(*ChatContext) error:
		return fn, nil
	case func(*ChatContext, *Channel) error:
		return func(c *ChatContext) error { return fn(c, c.Channel) }, nil
	case func(*ChatContext, *Channel):
		return func(c *ChatContext) error { fn(c, c.Channel); return nil }, nil
	case func(*ChatContext):
		return func(c *ChatContext) error { fn(c); return nil }, nil
	}
	if fn, ok := asFunc[func(*ChatContext) error](handler); ok {
		return fn, nil
	}
	if fn, ok := asFunc[func(*ChatContext, *Channel) error](handler); ok {
		return func(c *ChatContext) error { return fn(c, c.Channel) }, nil
	}
	if fn, ok := asFunc[func(*ChatContext, *Channel)](handler); ok {
		return func(c *ChatContext) error { fn(c, c.Channel); return nil }, nil
	}
	if fn, ok := asFunc[func(*ChatContext)](handler); ok {
		return func(c *ChatContext) error { fn(c); return nil }, nil
	}
	return nil, fmt.Errorf("arisa: unsupported chat handler type %T", handler)
}

func asFunc[T any](handler any) (T, bool) {
	var zero T
	v := reflect.ValueOf(handler)
	if !v.IsValid() || v.Kind() != reflect.Func {
		return zero, false
	}
	target := reflect.TypeOf((*T)(nil)).Elem()
	if !v.Type().ConvertibleTo(target) {
		return zero, false
	}
	return v.Convert(target).Interface().(T), true
}

func isNilFunc(handler any) bool {
	if handler == nil {
		return true
	}
	v := reflect.ValueOf(handler)
	return v.Kind() == reflect.Func && v.IsNil()
}

type CommandInfo struct {
	Triggers    []string
	Description string
}

func (b *Bot) Commands() []CommandInfo {
	b.regMu.RLock()
	commands := slices.Clone(b.commands)
	b.regMu.RUnlock()

	out := make([]CommandInfo, 0, len(commands))
	for _, c := range commands {
		triggers := make([]string, 0, 1+len(c.aliases))
		triggers = append(triggers, b.prefix+c.trigger)
		for _, a := range c.aliases {
			triggers = append(triggers, b.prefix+a)
		}
		out = append(out, CommandInfo{Triggers: triggers, Description: c.description})
	}
	return out
}

func (b *Bot) normalizeTrigger(t string) string {
	t = strings.TrimSpace(t)
	if b.prefix != "" {
		t = strings.TrimPrefix(t, b.prefix)
	}
	return t
}

func (b *Bot) logf(format string, args ...any) {
	if b.logger != nil {
		b.logger.Printf(format, args...)
	}
}

func (b *Bot) wait(ctx context.Context) bool {
	timer := time.NewTimer(b.reconnectDelay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-b.closed:
		return false
	case <-timer.C:
		return true
	}
}

func (b *Bot) stopped() bool {
	if b == nil || b.closed == nil {
		return false
	}
	select {
	case <-b.closed:
		return true
	default:
		return false
	}
}

func (b *Bot) handlerDeadline() time.Duration {
	if b != nil && b.handlerTimeout > 0 {
		return b.handlerTimeout
	}
	return 10 * time.Second
}

func (b *Bot) Start(ctx context.Context) error {
	if ctx == nil {
		ctx = context.Background()
	}
	if b == nil || b.client == nil {
		return ErrNoClient
	}
	defer b.waitHandlers()

	watermarked := false
	for ctx.Err() == nil && !b.stopped() {
		if err := b.client.HealthCheck(ctx); err != nil {
			if ctx.Err() != nil || b.stopped() {
				return nil
			}
			b.logf("[go-arisa] health check failed: %v; reconnecting in %s", err, b.reconnectDelay)
			if !b.wait(ctx) {
				return nil
			}
			continue
		}

		if !watermarked {
			b.refreshWatermark(ctx)
			watermarked = true
		}
		b.logf("[go-arisa] connected to %s (watermark=%d)", b.addr, b.watermarkValue())

		if err := b.consume(ctx); err != nil && !errors.Is(err, io.EOF) {
			b.logf("[go-arisa] event stream: %v", err)
		}
		if ctx.Err() != nil || b.stopped() {
			return nil
		}
		b.logf("[go-arisa] reconnecting in %s", b.reconnectDelay)
		if !b.wait(ctx) {
			return nil
		}
	}
	return nil
}

func (b *Bot) consume(ctx context.Context) error {
	stream, err := b.client.SubscribeEvents(ctx)
	if err != nil {
		return err
	}
	b.setStream(stream)
	defer b.clearStream(stream)
	defer stream.Close()

	for {
		if b.stopped() {
			return nil
		}
		ev, err := stream.Recv()
		if err != nil {
			if errors.Is(err, io.EOF) {
				return io.EOF
			}
			return err
		}
		if ev == nil {
			continue
		}
		switch {
		case ev.Message != nil:
			b.submitMessage(ctx, ev.Message)
		case ev.Feed != nil:
			b.submitFeed(ctx, ev.Feed)
		}
	}
}

func (b *Bot) refreshWatermark(ctx context.Context) {
	rows, err := b.client.RawQuery(ctx, "SELECT MAX(id) AS m FROM chat_logs")
	if err != nil || len(rows) == 0 {
		return
	}
	b.setWatermark(toInt64(rows[0]["m"]))
}

func (b *Bot) setWatermark(id int64) {
	b.mu.Lock()
	if id > b.watermark {
		b.watermark = id
	}
	b.mu.Unlock()
}

func (b *Bot) watermarkValue() int64 {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.watermark
}

func (b *Bot) isBacklog(id int64) bool {
	if id <= 0 {
		return false
	}
	wm := b.watermarkValue()
	return wm > 0 && id <= wm
}

func (b *Bot) dispatchMessage(parent context.Context, m *MessageEvent) {
	var c *ChatContext
	defer func() {
		if r := recover(); r != nil {
			b.reportPanic("message handler", r, c, 0)
		}
	}()

	if m == nil {
		return
	}
	if b.ignoreMine && m.Author != nil && m.Author.IsMine {
		return
	}
	if b.isBacklog(m.ID) {
		return
	}
	if !b.markSeen(m.ID) {
		return
	}

	ctx, cancel := context.WithTimeout(parent, b.handlerDeadline())
	defer cancel()

	c = newChatContext(ctx, b.client, b, m)
	if err := b.handle()(c); err != nil {
		b.logf("[go-arisa] handler error in %s: %v", chatLabel(c), err)
	}
}

func (b *Bot) recoverPanic(where string, chat *ChatContext) {
	if r := recover(); r != nil {
		b.reportPanic(where, r, chat, 0)
	}
}

func (b *Bot) recoverFeedPanic(where string, channelID int64) {
	if r := recover(); r != nil {
		b.reportPanic(where, r, nil, channelID)
	}
}

func (b *Bot) reportPanic(where string, value any, chat *ChatContext, channelID int64) *PanicError {
	info := &PanicInfo{Where: where, Value: value, Stack: debug.Stack(), Chat: chat, ChannelID: channelID}
	if chat != nil {
		info.ChannelID = chat.ChannelID()
		info.MessageID = chat.ID
	}
	err := &PanicError{Where: where, Value: value, Stack: info.Stack}
	b.logf("[go-arisa] panic in %s%s: %v\n%s", where, panicScope(info), value, info.Stack)
	b.notifyPanic(info)
	return err
}

func chatLabel(c *ChatContext) string {
	if c == nil || c.Channel == nil {
		return "unknown channel"
	}
	if c.Channel.Name != "" {
		return c.Channel.Name
	}
	return fmt.Sprintf("channel %d", c.Channel.ID)
}

func panicScope(info *PanicInfo) string {
	if info.ChannelID == 0 {
		return ""
	}
	if info.MessageID == 0 {
		return fmt.Sprintf(" (channel %d)", info.ChannelID)
	}
	return fmt.Sprintf(" (channel %d, message %d)", info.ChannelID, info.MessageID)
}

func (b *Bot) notifyPanic(info *PanicInfo) {
	for _, h := range b.snapshot().panics {
		b.runPanicHandler(h, info)
	}
}

func (b *Bot) runPanicHandler(h PanicHandler, info *PanicInfo) {
	defer func() {
		if r := recover(); r != nil {
			b.logf("[go-arisa] panic handler panicked in %s: %v", info.Where, r)
		}
	}()
	if err := h(info); err != nil {
		b.logf("[go-arisa] panic handler error in %s: %v", info.Where, err)
	}
}

func (b *Bot) runHandler(h Handler, c *ChatContext) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = b.reportPanic("chat handler", r, c, 0)
		}
	}()
	return h(c)
}

func (b *Bot) handle() Handler {
	return b.snapshot().handler
}

func (b *Bot) snapshot() *botState {
	gen := b.gen.Load()
	if state := b.state.Load(); state != nil && state.gen == gen {
		return state
	}

	b.regMu.RLock()
	state := &botState{
		gen:          gen,
		chatHandlers: slices.Clone(b.chatHandlers),
		middlewares:  slices.Clone(b.middlewares),
		commands:     slices.Clone(b.commands),
		feed:         slices.Clone(b.feedHandlers),
		deletes:      slices.Clone(b.deleteHandlers),
		joins:        slices.Clone(b.joinHandlers),
		leaves:       slices.Clone(b.leaveHandlers),
		kicks:        slices.Clone(b.kickHandlers),
		invites:      slices.Clone(b.inviteHandlers),
		revised:      slices.Clone(b.revisedHandlers),
		panics:       slices.Clone(b.panicHandlers),
	}
	b.regMu.RUnlock()

	state.triggers = triggerTable(state.commands)
	state.handler = b.compose(state)
	b.state.Store(state)
	return state
}

func triggerTable(commands []*command) map[string]*command {
	table := make(map[string]*command, len(commands)*2)
	for _, cmd := range commands {
		if _, ok := table[cmd.trigger]; !ok {
			table[cmd.trigger] = cmd
		}
		for _, alias := range cmd.aliases {
			if _, ok := table[alias]; !ok {
				table[alias] = cmd
			}
		}
	}
	return table
}

func (b *Bot) compose(state *botState) Handler {
	core := func(c *ChatContext) error {
		for _, h := range state.chatHandlers {
			if err := b.runHandler(h, c); err != nil {
				if isPanicError(err) {
					return err
				}
				b.logf("[go-arisa] chat handler error: %v", err)
			}
		}
		cmd := b.matchCommand(c, state.triggers)
		if cmd == nil {
			return nil
		}
		if cmd.rooms != nil {
			if _, ok := cmd.rooms[c.ChannelID()]; !ok {
				return nil
			}
		}
		if cmd.cooldown > 0 && !b.allowCooldown(c, cmd) {
			return nil
		}
		return b.runHandler(cmd.handler, c)
	}

	next := Handler(core)
	for i := len(state.middlewares) - 1; i >= 0; i-- {
		mw, inner := state.middlewares[i], next
		next = func(c *ChatContext) error { return mw(c, inner) }
	}
	return next
}

func (b *Bot) matchCommand(c *ChatContext, table map[string]*command) *command {
	name := c.Command
	if b.prefix != "" {
		if !strings.HasPrefix(name, b.prefix) {
			return nil
		}
		name = strings.TrimPrefix(name, b.prefix)
	}
	return table[strings.TrimSpace(name)]
}

func (b *Bot) allowCooldown(c *ChatContext, cmd *command) bool {
	key := cooldownKey{channelID: c.Channel.ID, userID: c.User.ID, trigger: cmd.trigger}

	b.mu.Lock()
	defer b.mu.Unlock()
	now := time.Now()
	if last, ok := b.cooldowns[key]; ok && now.Sub(last) < cmd.cooldown {
		return false
	}
	b.cooldownCalls++
	if b.cooldownCalls%cooldownSweepEvery == 0 || len(b.cooldowns) >= cooldownLimit {
		b.pruneCooldowns(now)
	}
	b.cooldowns[key] = now
	return true
}

func (b *Bot) pruneCooldowns(now time.Time) {
	retention := max(cooldownRetention, b.maxCooldown())
	for k, last := range b.cooldowns {
		if now.Sub(last) >= retention {
			delete(b.cooldowns, k)
		}
	}
	if len(b.cooldowns) < cooldownLimit {
		return
	}
	keys := make([]cooldownKey, 0, len(b.cooldowns))
	for k := range b.cooldowns {
		keys = append(keys, k)
	}
	slices.SortFunc(keys, func(x, y cooldownKey) int { return b.cooldowns[x].Compare(b.cooldowns[y]) })
	for _, k := range keys[:len(keys)/2] {
		delete(b.cooldowns, k)
	}
}

func (b *Bot) maxCooldown() time.Duration {
	b.regMu.RLock()
	defer b.regMu.RUnlock()
	var longest time.Duration
	for _, cmd := range b.commands {
		if cmd.cooldown > longest {
			longest = cmd.cooldown
		}
	}
	return longest
}

func (b *Bot) markSeen(id int64) bool {
	if id == 0 {
		return true
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.seen == nil {
		b.seen = make(map[int64]struct{})
	}
	if _, ok := b.seen[id]; ok {
		return false
	}
	b.seen[id] = struct{}{}
	b.seenOrder = append(b.seenOrder, id)
	if b.seenLimit > 0 && len(b.seenOrder) > b.seenLimit {
		delete(b.seen, b.seenOrder[0])
		b.seenOrder = b.seenOrder[1:]
	}
	return true
}

func (b *Bot) setStream(stream *EventStream) {
	b.streamMu.Lock()
	b.stream = stream
	b.streamMu.Unlock()
}

func (b *Bot) clearStream(stream *EventStream) {
	b.streamMu.Lock()
	if b.stream == stream {
		b.stream = nil
	}
	b.streamMu.Unlock()
}

func (b *Bot) closeStream() {
	b.streamMu.Lock()
	stream := b.stream
	b.stream = nil
	b.streamMu.Unlock()
	if stream != nil {
		_ = stream.Close()
	}
}

func bindChannel(c *Client, b *Bot, ch *Channel) *Channel {
	if ch == nil {
		return &Channel{client: c, bot: b}
	}
	cp := *ch
	cp.client, cp.bot = c, b
	if cp.Name == "" {
		if cp.PrivateName != "" {
			cp.Name = cp.PrivateName
		} else if cp.ID != 0 {
			cp.Name = strconv.FormatInt(cp.ID, 10)
		}
	}
	return &cp
}
