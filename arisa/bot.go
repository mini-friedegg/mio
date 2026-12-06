package arisa

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"strings"
	"sync"
	"time"
)

type Handler func(ctx *ChatContext) error

type Middleware func(ctx *ChatContext, next Handler) error

type FeedHandler func(ev *FeedEvent) error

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

func WithSeenLimit(n int) BotOption {
	return func(b *Bot) error {
		if n > 0 {
			b.seenLimit = n
		}
		return nil
	}
}

func WithLogger(l *log.Logger) BotOption {
	return func(b *Bot) error {
		b.logger = l
		return nil
	}
}

func WithClientOptions(opts ...ClientOption) BotOption {
	return func(b *Bot) error {
		b.clientOpts = append(b.clientOpts, opts...)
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

	clientOpts []ClientOption
	client     *Client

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
	cooldowns map[string]time.Time
	seen      map[int64]struct{}
	seenOrder []int64
	watermark int64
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
		cooldowns:      make(map[string]time.Time),
		seen:           make(map[int64]struct{}),
	}

	for _, opt := range opts {
		if err := opt(b); err != nil {
			return nil, err
		}
	}

	c, err := NewClient(b.addr, b.clientOpts...)
	if err != nil {
		return nil, err
	}
	b.client = c

	return b, nil
}

func (b *Bot) Client() *Client { return b.client }

func (b *Bot) GetChannel(target any) *Channel {
	return resolveChannel(b.client, b, target)
}

// GetChannel returns every channel that matches target. A numeric target
// resolves to that single channel; a string target matches all chat rooms
// whose open-link name, room meta title, or DirectChat friend name equals it.
// It returns nil when nothing matches.
func (b *Bot) GetChannels(target any) []*Channel {
	return resolveChannels(b.client, b, target)
}

// Reply sends message to the channel identified by target, which may be a room
// name (string) or a chat id (int64, int, int32, uint64). It is the target-first
// counterpart of Channel.Reply, so existing chat.Reply("hello") calls keep
// working unchanged.
func (b *Bot) Reply(target any, message any) error {
	return replyTo(b.client, b, target, message)
}

// ReplyToID sends message to the chat with the given id.
func (b *Bot) ReplyToID(chatID int64, message any) error {
	if chatID == 0 {
		return fmt.Errorf("arisa: invalid channel id 0")
	}
	ctx, cancel := context.WithTimeout(context.Background(), replyLookupTimeout)
	defer cancel()
	return replyToTarget(ctx, b.client, b, chatID, message, 0)
}

// ReplyToRoom sends message to the chat room whose name is roomName.
func (b *Bot) ReplyToRoom(roomName string, message any) error {
	if strings.TrimSpace(roomName) == "" {
		return fmt.Errorf("arisa: room name is empty")
	}
	ctx, cancel := context.WithTimeout(context.Background(), replyLookupTimeout)
	defer cancel()
	return replyToTarget(ctx, b.client, b, roomName, message, 0)
}

func replyTo(c *Client, b *Bot, target any, message any) error {
	ch := resolveChannel(c, b, target)
	if err := ch.Err(); err != nil {
		return err
	}
	return sendMessageAny(ch, message)
}

func sendMessageAny(ch *Channel, message any) error {
	text, err := replyMessageText(message)
	if err != nil {
		return err
	}
	return ch.Send(text)
}

func resolveChannel(c *Client, b *Bot, target any) *Channel {
	if c == nil {
		return &Channel{bot: b, lookupErr: fmt.Errorf("arisa: client is not initialized")}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	var id int64
	switch v := target.(type) {
	case int64:
		id = v
	case int:
		id = int64(v)
	case int32:
		id = int64(v)
	case uint64:
		id = int64(v)
	case string:
		name := strings.TrimSpace(v)
		if name == "" {
			return &Channel{client: c, bot: b, lookupErr: fmt.Errorf("arisa: channel target is empty")}
		}
		foundID, err := findChannelIDByName(ctx, c, name)
		if err != nil {
			return &Channel{client: c, bot: b, lookupErr: err}
		}
		id = foundID
	default:
		return &Channel{client: c, bot: b, lookupErr: fmt.Errorf("arisa: unsupported channel target type %T", target)}
	}

	if id == 0 {
		return &Channel{client: c, bot: b, lookupErr: fmt.Errorf("arisa: invalid channel id 0")}
	}
	info, err := c.GetChannel(ctx, id)
	if err == nil && info != nil {
		info.client = c
		info.bot = b
		return info
	}
	return &Channel{client: c, bot: b, ID: id}
}

func resolveChannels(c *Client, b *Bot, target any) []*Channel {
	if c == nil {
		return []*Channel{{bot: b, lookupErr: fmt.Errorf("arisa: client is not initialized")}}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	var id int64
	switch v := target.(type) {
	case int64:
		id = v
	case int:
		id = int64(v)
	case int32:
		id = int64(v)
	case uint64:
		id = int64(v)
	case string:
		name := strings.TrimSpace(v)
		if name == "" {
			return []*Channel{{client: c, bot: b, lookupErr: fmt.Errorf("arisa: channel target is empty")}}
		}
		ids, err := findChannelIDsByName(ctx, c, name)
		if err != nil {
			return []*Channel{{client: c, bot: b, lookupErr: err}}
		}
		return channelsByIDs(ctx, c, b, ids)
	default:
		return []*Channel{{client: c, bot: b, lookupErr: fmt.Errorf("arisa: unsupported channel target type %T", target)}}
	}

	if id == 0 {
		return []*Channel{{client: c, bot: b, lookupErr: fmt.Errorf("arisa: invalid channel id 0")}}
	}
	return channelsByIDs(ctx, c, b, []int64{id})
}

func channelsByIDs(ctx context.Context, c *Client, b *Bot, ids []int64) []*Channel {
	out := make([]*Channel, 0, len(ids))
	for _, id := range ids {
		if id == 0 {
			continue
		}
		info, err := c.GetChannel(ctx, id)
		if err == nil && info != nil {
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

// findChannelIDsByName returns every chat_rooms id matching name, deduplicated
// and in chat_rooms order. Matching follows findChannelIDByName: open-link name,
// meta item with type 3, or DirectChat friend name. It returns nil when nothing
// matches.
func findChannelIDsByName(ctx context.Context, c *Client, name string) ([]int64, error) {
	openNames := map[int64]string{}
	if rows, err := c.RawQuery(ctx, "SELECT id, name FROM db2.open_link"); err == nil {
		for _, row := range rows {
			id := rowInt64(row, "id")
			if id != 0 {
				openNames[id] = strings.TrimSpace(rowString(row, "name"))
			}
		}
	}

	friendNames := map[int64]string{}
	if rows, err := c.RawQuery(ctx, "SELECT id, name FROM db2.friends"); err == nil {
		for _, row := range rows {
			id := rowInt64(row, "id")
			if id != 0 {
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
		linkID := rowInt64(row, "link_id")
		if linkID != 0 {
			if n, ok := openNames[linkID]; ok && n == name {
				add(id)
				continue
			}
		}
		if metaStr := rowString(row, "meta"); metaStr != "" {
			var items []struct {
				Type    int    `json:"type"`
				Content string `json:"content"`
			}
			if json.Unmarshal([]byte(metaStr), &items) == nil {
				matched := false
				for _, item := range items {
					if item.Type == 3 && strings.TrimSpace(item.Content) == name {
						add(id)
						matched = true
						break
					}
				}
				if matched {
					continue
				}
			}
		}
		if rowString(row, "type") == "DirectChat" {
			var memberIDs []int64
			if json.Unmarshal([]byte(rowString(row, "active_member_ids")), &memberIDs) == nil {
				for _, mid := range memberIDs {
					if n, ok := friendNames[mid]; ok && n == name {
						add(id)
						break
					}
				}
			}
		}
	}
	return ids, nil
}

func rowInt64(row map[string]any, key string) int64 {
	return anyToInt64(row[key])
}

func rowString(row map[string]any, key string) string {
	v, ok := row[key]
	if !ok || v == nil {
		return ""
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

func (b *Bot) Use(mw Middleware) *Bot {
	if mw != nil {
		b.middlewares = append(b.middlewares, mw)
	}
	return b
}

func (b *Bot) Command(trigger string, handler Handler, opts ...CommandOption) *Bot {
	if handler == nil {
		panic("arisa: Bot.Command called with a nil handler")
	}

	cmd := &command{trigger: b.normalizeTrigger(trigger), handler: handler}
	for _, opt := range opts {
		opt(cmd)
	}
	for i, a := range cmd.aliases {
		cmd.aliases[i] = b.normalizeTrigger(a)
	}

	b.commands = append(b.commands, cmd)
	return b
}

func (b *Bot) OnChat(handler Handler) *Bot {
	if handler != nil {
		b.chatHandlers = append(b.chatHandlers, handler)
	}
	return b
}

func (b *Bot) OnFeed(handler FeedHandler) *Bot {
	if handler != nil {
		b.feedHandlers = append(b.feedHandlers, handler)
	}
	return b
}

func (b *Bot) On(event string, handler any) *Bot {
	switch strings.ToLower(strings.TrimSpace(event)) {
	case "chat", "message":
		switch fn := handler.(type) {
		case func(*ChatContext, *Channel):
			return b.OnChat(func(c *ChatContext) error { fn(c, c.Channel); return nil })
		case func(*ChatContext, *Channel) error:
			return b.OnChat(func(c *ChatContext) error { return fn(c, c.Channel) })
		case func(*ChatContext):
			return b.OnChat(func(c *ChatContext) error { fn(c); return nil })
		case func(*ChatContext) error:
			return b.OnChat(fn)
		case Handler:
			return b.OnChat(fn)
		default:
			panic(fmt.Sprintf("arisa: Bot.On(%q) unsupported handler type %T", event, handler))
		}
	case "feed":
		switch fn := handler.(type) {
		case func(*FeedEvent):
			return b.OnFeed(func(f *FeedEvent) error { fn(f); return nil })
		case func(*FeedEvent) error:
			return b.OnFeed(fn)
		case FeedHandler:
			return b.OnFeed(fn)
		default:
			panic(fmt.Sprintf("arisa: Bot.On(%q) unsupported handler type %T", event, handler))
		}
	case "delete", "deleted":
		return b.OnDelete(handler)
	case "join", "joined":
		return b.OnJoin(handler)
	case "leave", "left":
		return b.OnLeave(handler)
	case "kick", "kicked":
		return b.OnKick(handler)
	case "invite", "invited", "group_invite":
		return b.OnInvite(handler)
	case "revised", "revise", "edited", "changed", "message_changed":
		return b.OnRevised(handler)
	default:
		panic(fmt.Sprintf("arisa: Bot.On unknown event %q", event))
	}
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

func (b *Bot) Start(ctx context.Context) error {
	if ctx == nil {
		ctx = context.Background()
	}

	for {
		if ctx.Err() != nil {
			return nil
		}

		if err := b.client.HealthCheck(ctx); err != nil {
			if ctx.Err() != nil {
				return nil
			}
			b.logf("[go-arisa] health check failed: %v; reconnecting in %s", err, b.reconnectDelay)
			select {
			case <-ctx.Done():
				return nil
			case <-time.After(b.reconnectDelay):
			}
			continue
		}

		b.refreshWatermark(ctx)
		b.logf("[go-arisa] connected to %s (watermark=%d)", b.addr, b.watermark)

		err := b.consume(ctx)
		if ctx.Err() != nil {
			return nil
		}
		if err != nil && !errors.Is(err, io.EOF) {
			b.logf("[go-arisa] event stream: %v", err)
		}

		b.logf("[go-arisa] reconnecting in %s", b.reconnectDelay)
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(b.reconnectDelay):
		}
	}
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
			msg := ev.Message
			go b.dispatchMessage(ctx, msg)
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

func (b *Bot) handle() Handler {
	core := func(c *ChatContext) error {
		for _, h := range b.chatHandlers {
			if err := h(c); err != nil {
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
		return cmd.handler(c)
	}

	next := core
	for i := len(b.middlewares) - 1; i >= 0; i-- {
		mw := b.middlewares[i]
		inner := next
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
	key := fmt.Sprintf("%d:%d:%s", c.Channel.ID, c.User.ID, cmd.trigger)

	b.mu.Lock()
	defer b.mu.Unlock()
	now := time.Now()
	if last, ok := b.cooldowns[key]; ok && now.Sub(last) < cmd.cooldown {
		return false
	}
	b.cooldowns[key] = now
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
		oldest := b.seenOrder[0]
		b.seenOrder = b.seenOrder[1:]
		delete(b.seen, oldest)
	}
	return true
}

func (b *Bot) Close() error {
	if b.client == nil {
		return nil
	}
	return b.client.Close()
}
