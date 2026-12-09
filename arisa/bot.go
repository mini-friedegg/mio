package arisa

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"reflect"
	"runtime/debug"
	"strconv"
	"strings"
	"sync"
	"time"

	jsonv2 "encoding/json/v2"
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
		~func(*RevisedContext) | ~func(*RevisedContext) error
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

type Bot struct {
	addr string

	prefix         string
	ignoreMine     bool
	reconnectDelay time.Duration
	handlerTimeout time.Duration
	seenLimit      int
	logger         *log.Logger

	client *Client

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

	mu        sync.Mutex
	cooldowns map[cooldownKey]time.Time
	seen      map[int64]struct{}
	seenOrder []int64
	watermark int64
}

type cooldownKey struct {
	channelID int64
	userID    int64
	trigger   string
}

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
		cooldowns:      make(map[cooldownKey]time.Time),
		seen:           make(map[int64]struct{}),
	}
	for _, opt := range opts {
		if err := opt(b); err != nil {
			return nil, err
		}
	}

	c, err := NewClient(b.addr)
	if err != nil {
		return nil, err
	}
	b.client = c
	return b, nil
}

func (b *Bot) Client() *Client { return b.client }

func (b *Bot) GetChannel[T Target](target T) *Channel {
	if b == nil {
		return &Channel{lookupErr: errNoClient}
	}
	return resolveChannel(b.client, b, target)
}

func (b *Bot) GetChannels[T Target](target T) []*Channel {
	if b == nil {
		return []*Channel{{lookupErr: errNoClient}}
	}
	return resolveChannels(b.client, b, target)
}

func (b *Bot) Reply[T Target](target T, text string, threadID ...int64) error {
	if b == nil || b.client == nil {
		return errNoClient
	}
	return replyToTarget(nil, b.client, b, target, text, firstThreadID(threadID))
}

func (b *Bot) ReplyMarkdown[T Target](target T, text string) error {
	if b == nil || b.client == nil {
		return errNoClient
	}
	return markdownToTarget(b.client, b, target, text)
}

func (b *Bot) ReplyRawMarkdown[T Target](target T, text string, rich RichText) error {
	if b == nil || b.client == nil {
		return errNoClient
	}
	return rawMarkdownToTarget(b.client, b, target, text, rich)
}

func replyToTarget[T Target](ctx context.Context, c *Client, b *Bot, target T, text string, threadID int64) error {
	if c == nil {
		return errNoClient
	}
	ch := resolveChannel(c, b, target)
	if err := ch.Err(); err != nil {
		return err
	}
	return replyToChannel(ctx, c, ch.ID, text, threadID)
}

func resolveChannel[T Target](c *Client, b *Bot, target T) *Channel {
	if c == nil {
		return &Channel{bot: b, lookupErr: errNoClient}
	}
	ctx, cancel := context.WithTimeout(context.Background(), replyLookupTimeout)
	defer cancel()

	id, err := channelIDFor(ctx, c, target)
	if err != nil {
		return &Channel{client: c, bot: b, lookupErr: err}
	}
	if info, err := c.GetChannel(ctx, id); err == nil && info != nil {
		info.client = c
		info.bot = b
		return info
	}
	return &Channel{client: c, bot: b, ID: id}
}

func resolveChannels[T Target](c *Client, b *Bot, target T) []*Channel {
	if c == nil {
		return []*Channel{{bot: b, lookupErr: errNoClient}}
	}
	ctx, cancel := context.WithTimeout(context.Background(), replyLookupTimeout)
	defer cancel()

	value := reflect.ValueOf(target)
	if value.Kind() == reflect.Int64 {
		id := value.Int()
		if id == 0 {
			return []*Channel{{client: c, bot: b, lookupErr: errInvalidChannelID}}
		}
		return channelsByIDs(ctx, c, b, []int64{id})
	}
	name := strings.TrimSpace(value.String())
	if name == "" {
		return []*Channel{{client: c, bot: b, lookupErr: errEmptyTarget}}
	}
	ids, err := findChannelIDsByName(ctx, c, name)
	if err != nil {
		return []*Channel{{client: c, bot: b, lookupErr: err}}
	}
	return channelsByIDs(ctx, c, b, ids)
}

func channelIDFor[T Target](ctx context.Context, c *Client, target T) (int64, error) {
	value := reflect.ValueOf(target)
	if value.Kind() == reflect.Int64 {
		id := value.Int()
		if id == 0 {
			return 0, errInvalidChannelID
		}
		return id, nil
	}
	name := strings.TrimSpace(value.String())
	if name == "" {
		return 0, errEmptyTarget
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
		return 0, fmt.Errorf("arisa: channel not found: %s", name)
	}
	return ids[0], nil
}

func findChannelIDsByName(ctx context.Context, c *Client, name string) ([]int64, error) {
	openNames := map[int64]string{}
	if rows, err := c.RawQuery(ctx, "SELECT id, name FROM db2.open_link"); err == nil {
		for _, row := range rows {
			if id := rowInt64(row, "id"); id != 0 {
				openNames[id] = strings.TrimSpace(rowString(row, "name"))
			}
		}
	}

	friendNames := map[int64]string{}
	if rows, err := c.RawQuery(ctx, "SELECT id, name FROM db2.friends"); err == nil {
		for _, row := range rows {
			if id := rowInt64(row, "id"); id != 0 {
				friendNames[id] = strings.TrimSpace(rowString(row, "name"))
			}
		}
	}

	rooms, err := c.RawQuery(ctx, "SELECT id, type, meta, link_id, active_member_ids FROM chat_rooms")
	if err != nil {
		return nil, err
	}

	var ids []int64
	seen := make(map[int64]struct{}, len(rooms))
	add := func(id int64) {
		if id == 0 {
			return
		}
		if _, ok := seen[id]; ok {
			return
		}
		seen[id] = struct{}{}
		ids = append(ids, id)
	}

	for _, row := range rooms {
		id := rowInt64(row, "id")
		if id == 0 {
			continue
		}
		switch {
		case openNames[rowInt64(row, "link_id")] == name:
			add(id)
		case metaHasName(rowString(row, "meta"), name):
			add(id)
		case rowString(row, "type") == "DirectChat" && friendHasName(rowString(row, "active_member_ids"), friendNames, name):
			add(id)
		}
	}
	return ids, nil
}

func metaHasName(raw, name string) bool {
	var items []struct {
		Type    int    `json:"type"`
		Content string `json:"content"`
	}
	if raw == "" || jsonv2.Unmarshal([]byte(raw), &items, jsonUnmarshalOptions) != nil {
		return false
	}
	for _, item := range items {
		if item.Type == 3 && strings.TrimSpace(item.Content) == name {
			return true
		}
	}
	return false
}

func friendHasName(raw string, friendNames map[int64]string, name string) bool {
	var memberIDs []int64
	if jsonv2.Unmarshal([]byte(raw), &memberIDs, jsonUnmarshalOptions) != nil {
		return false
	}
	for _, id := range memberIDs {
		if friendNames[id] == name {
			return true
		}
	}
	return false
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

func (b *Bot) GetAot() (*Aot, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return b.client.GetAot(ctx)
}

func (b *Bot) Use[T MiddlewareFunc](mw T) *Bot {
	if !isNilFunc(mw) {
		b.middlewares = append(b.middlewares, Middleware(mw))
	}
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
	b.commands = append(b.commands, cmd)
	return b
}

func (b *Bot) OnChat[T ChatFunc](handler T) *Bot {
	if h := adaptChat(handler); h != nil {
		b.chatHandlers = append(b.chatHandlers, h)
	}
	return b
}

func (b *Bot) OnFeed[T FeedFunc](handler T) *Bot {
	if h := adaptFeedEvent[FeedEvent]("OnFeed", handler); h != nil {
		b.feedHandlers = append(b.feedHandlers, h)
	}
	return b
}

func (b *Bot) On[T AnyHandler](event string, handler T) *Bot {
	switch strings.ToLower(strings.TrimSpace(event)) {
	case "chat", "message":
		return b.OnChat(adaptChat(handler))
	case "feed":
		return b.OnFeed(adaptFeedEvent[FeedEvent]("OnFeed", handler))
	case "delete", "deleted":
		return b.OnDelete(adaptFeedEvent[DeleteContext]("OnDelete", handler))
	case "join", "joined":
		return b.OnJoin(adaptFeedEvent[JoinContext]("OnJoin", handler))
	case "leave", "left":
		return b.OnLeave(adaptFeedEvent[LeaveContext]("OnLeave", handler))
	case "kick", "kicked":
		return b.OnKick(adaptFeedEvent[KickContext]("OnKick", handler))
	case "invite", "invited", "group_invite":
		return b.OnInvite(adaptFeedEvent[InviteContext]("OnInvite", handler))
	case "revised", "revise", "edited", "changed", "message_changed":
		return b.OnRevised(adaptFeedEvent[RevisedContext]("OnRevised", handler))
	default:
		panic(fmt.Sprintf("arisa: Bot.On unknown event %q", event))
	}
}

func adaptChat(handler any) Handler {
	if isNilFunc(handler) {
		return nil
	}
	switch fn := handler.(type) {
	case func(*ChatContext) error:
		return fn
	case func(*ChatContext, *Channel) error:
		return func(c *ChatContext) error { return fn(c, c.Channel) }
	case func(*ChatContext, *Channel):
		return func(c *ChatContext) error { fn(c, c.Channel); return nil }
	case func(*ChatContext):
		return func(c *ChatContext) error { fn(c); return nil }
	}
	if fn, ok := asFunc[func(*ChatContext) error](handler); ok {
		return fn
	}
	if fn, ok := asFunc[func(*ChatContext, *Channel) error](handler); ok {
		return func(c *ChatContext) error { return fn(c, c.Channel) }
	}
	if fn, ok := asFunc[func(*ChatContext, *Channel)](handler); ok {
		return func(c *ChatContext) error { fn(c, c.Channel); return nil }
	}
	panic(fmt.Sprintf("arisa: unsupported chat handler type %T", handler))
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
	out := make([]CommandInfo, 0, len(b.commands))
	for _, c := range b.commands {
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
	select {
	case <-ctx.Done():
		return false
	case <-time.After(b.reconnectDelay):
		return true
	}
}

func (b *Bot) Start(ctx context.Context) error {
	if ctx == nil {
		ctx = context.Background()
	}

	for ctx.Err() == nil {
		if err := b.client.HealthCheck(ctx); err != nil {
			if ctx.Err() != nil {
				return nil
			}
			b.logf("[go-arisa] health check failed: %v; reconnecting in %s", err, b.reconnectDelay)
			if !b.wait(ctx) {
				return nil
			}
			continue
		}

		b.refreshWatermark(ctx)
		b.logf("[go-arisa] connected to %s (watermark=%d)", b.addr, b.watermark)

		if err := b.consume(ctx); err != nil && !errors.Is(err, io.EOF) {
			b.logf("[go-arisa] event stream: %v", err)
		}
		if ctx.Err() != nil {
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
	defer stream.Close()

	for {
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
			go b.dispatchMessage(ctx, ev.Message)
		case ev.Feed != nil:
			go b.dispatchFeed(ctx, ev.Feed)
		}
	}
}

func (b *Bot) refreshWatermark(ctx context.Context) {
	rows, err := b.client.RawQuery(ctx, "SELECT MAX(id) AS m FROM chat_logs")
	if err != nil || len(rows) == 0 {
		return
	}
	if id := toInt64(rows[0]["m"]); id > b.watermark {
		b.watermark = id
	}
}

func (b *Bot) dispatchMessage(parent context.Context, m *MessageEvent) {
	defer b.recoverPanic("message handler")

	if b.ignoreMine && m.Author != nil && m.Author.IsMine {
		return
	}
	if !b.markSeen(m.ID) {
		return
	}
	if b.watermark > 0 && m.ID > 0 && m.ID <= b.watermark {
		return
	}

	ctx, cancel := context.WithTimeout(parent, b.handlerTimeout)
	defer cancel()

	c := newChatContext(ctx, b.client, b, m)
	if err := b.handle()(c); err != nil {
		b.logf("[go-arisa] handler error in %s: %v", c.Channel.Name, err)
	}
}

func (b *Bot) recoverPanic(where string) {
	if r := recover(); r != nil {
		b.logf("[go-arisa] panic in %s: %v\n%s", where, r, debug.Stack())
	}
}

func (b *Bot) runHandler(h Handler, c *ChatContext) (err error) {
	defer b.recoverPanic("chat handler")
	return h(c)
}

func (b *Bot) handle() Handler {
	core := func(c *ChatContext) error {
		for _, h := range b.chatHandlers {
			if err := b.runHandler(h, c); err != nil {
				b.logf("[go-arisa] chat handler error: %v", err)
			}
		}
		cmd := b.matchCommand(c)
		if cmd == nil {
			return nil
		}
		if cmd.rooms != nil {
			if _, ok := cmd.rooms[c.Channel.ID]; !ok {
				return nil
			}
		}
		if cmd.cooldown > 0 && !b.allowCooldown(c, cmd) {
			return nil
		}
		return b.runHandler(cmd.handler, c)
	}

	next := core
	for i := len(b.middlewares) - 1; i >= 0; i-- {
		mw, inner := b.middlewares[i], next
		next = func(c *ChatContext) error { return mw(c, inner) }
	}
	return next
}

func (b *Bot) matchCommand(c *ChatContext) *command {
	name := c.Command
	if b.prefix != "" {
		if !strings.HasPrefix(name, b.prefix) {
			return nil
		}
		name = strings.TrimPrefix(name, b.prefix)
	}
	name = strings.TrimSpace(name)

	for _, cmd := range b.commands {
		if cmd.trigger == name {
			return cmd
		}
		for _, a := range cmd.aliases {
			if a == name {
				return cmd
			}
		}
	}
	return nil
}

func (b *Bot) allowCooldown(c *ChatContext, cmd *command) bool {
	key := cooldownKey{channelID: c.Channel.ID, userID: c.User.ID, trigger: cmd.trigger}

	b.mu.Lock()
	defer b.mu.Unlock()
	if last, ok := b.cooldowns[key]; ok && time.Since(last) < cmd.cooldown {
		return false
	}
	b.cooldowns[key] = time.Now()
	return true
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

func (b *Bot) Close() error {
	if b.client == nil {
		return nil
	}
	return b.client.Close()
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
