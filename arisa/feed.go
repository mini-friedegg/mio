package arisa

import (
	"context"
	"fmt"
	"strings"
	"time"

	jsonv2 "encoding/json/v2"
)

type DeleteContext struct {
	Channel *Channel
	Sender  *User
	Raw     *FeedEvent

	DeletedID   int64
	DeletedChat *ChatContext

	Hidden bool
	ByHost bool

	ctx context.Context
	err error
}

func (d *DeleteContext) Err() error {
	if d == nil {
		return fmt.Errorf("arisa: delete context is nil")
	}
	return d.err
}

type JoinContext struct {
	Channel   *Channel
	JoinUsers []*User
	Sender    *User
	Raw       *FeedEvent

	ctx context.Context
}

type LeaveContext struct {
	Channel   *Channel
	LeaveUser *User
	Hidden    bool
	Sender    *User
	Raw       *FeedEvent

	kicked bool
	ctx    context.Context
}

func (l *LeaveContext) IsKicked() bool { return l != nil && l.kicked }

type KickContext struct {
	Channel    *Channel
	KickedUser *User
	KickedBy   *User
	Sender     *User
	Raw        *FeedEvent

	ctx context.Context
}

type InviteContext struct {
	Channel      *Channel
	InviteUser   *User
	InvitedUsers []*User
	InvitedUser  *User
	Raw          *FeedEvent

	ctx context.Context
}

type RevisedContext struct {
	Channel *Channel
	Sender  *User
	Raw     *FeedEvent

	MessageID      int64
	TargetRevision int64

	OriginText  string
	RevisedText string
	RevisedLog  *ChatContext

	ctx context.Context
	err error
}

func (r *RevisedContext) Err() error {
	if r == nil {
		return fmt.Errorf("arisa: revised context is nil")
	}
	return r.err
}

func (d *DeleteContext) Context() context.Context {
	if d == nil || d.ctx == nil {
		return context.Background()
	}
	return d.ctx
}

func (j *JoinContext) Context() context.Context {
	if j == nil || j.ctx == nil {
		return context.Background()
	}
	return j.ctx
}

func (l *LeaveContext) Context() context.Context {
	if l == nil || l.ctx == nil {
		return context.Background()
	}
	return l.ctx
}

func (k *KickContext) Context() context.Context {
	if k == nil || k.ctx == nil {
		return context.Background()
	}
	return k.ctx
}

func (i *InviteContext) Context() context.Context {
	if i == nil || i.ctx == nil {
		return context.Background()
	}
	return i.ctx
}

func (r *RevisedContext) Context() context.Context {
	if r == nil || r.ctx == nil {
		return context.Background()
	}
	return r.ctx
}

type DeleteHandler func(*DeleteContext) error
type JoinHandler func(*JoinContext) error
type LeaveHandler func(*LeaveContext) error
type KickHandler func(*KickContext) error
type InviteHandler func(*InviteContext) error
type RevisedHandler func(*RevisedContext) error

type FeedFunc interface {
	~func(*FeedEvent) | ~func(*FeedEvent) error
}

type DeleteFunc interface {
	~func(*DeleteContext) | ~func(*DeleteContext) error
}

type JoinFunc interface {
	~func(*JoinContext) | ~func(*JoinContext) error
}

type LeaveFunc interface {
	~func(*LeaveContext) | ~func(*LeaveContext) error
}

type KickFunc interface {
	~func(*KickContext) | ~func(*KickContext) error
}

type InviteFunc interface {
	~func(*InviteContext) | ~func(*InviteContext) error
}

type RevisedFunc interface {
	~func(*RevisedContext) | ~func(*RevisedContext) error
}

func adaptFeedEvent[E any](event string, handler any) func(*E) error {
	h, err := adaptFeedEventErr[E](event, handler)
	if err != nil {
		panic(err)
	}
	return h
}

func adaptFeedEventErr[E any](event string, handler any) (func(*E) error, error) {
	if isNilFunc(handler) {
		return nil, nil
	}
	if fn, ok := asFunc[func(*E) error](handler); ok {
		return fn, nil
	}
	if fn, ok := asFunc[func(*E)](handler); ok {
		return func(ev *E) error { fn(ev); return nil }, nil
	}
	return nil, fmt.Errorf("arisa: %s unsupported handler type %T", event, handler)
}

func runHandlers[H ~func(*T) error, T any](b *Bot, event string, handlers []H, ev *T) {
	for _, h := range handlers {
		if err := callFeedHandler(b, event, h, ev); err != nil {
			if isPanicError(err) {
				b.logf("[go-arisa] %s handler error: %v", event, err)
				continue
			}
			b.reportError(event+" handler", err, nil, feedChannelID(ev))
		}
	}
}

func callFeedHandler[H ~func(*T) error, T any](b *Bot, event string, h H, ev *T) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = b.reportPanic(event+" handler", r, nil, feedChannelID(ev))
		}
	}()
	return h(ev)
}

func feedChannelID[T any](ev *T) int64 {
	if ev == nil {
		return 0
	}
	scoped, ok := any(ev).(interface{ panicChannelID() int64 })
	if !ok {
		return 0
	}
	return scoped.panicChannelID()
}

func channelIDOf(channel *Channel) int64 {
	if channel == nil {
		return 0
	}
	return channel.ID
}

func (d *DeleteContext) panicChannelID() int64  { return channelIDOf(d.Channel) }
func (j *JoinContext) panicChannelID() int64    { return channelIDOf(j.Channel) }
func (l *LeaveContext) panicChannelID() int64   { return channelIDOf(l.Channel) }
func (k *KickContext) panicChannelID() int64    { return channelIDOf(k.Channel) }
func (i *InviteContext) panicChannelID() int64  { return channelIDOf(i.Channel) }
func (r *RevisedContext) panicChannelID() int64 { return channelIDOf(r.Channel) }
func (f *FeedEvent) panicChannelID() int64      { return channelIDOf(f.Channel) }

func (b *Bot) OnDelete[T DeleteFunc](handler T) *Bot {
	if h := adaptFeedEvent[DeleteContext]("OnDelete", handler); h != nil {
		b.regMu.Lock()
		b.deleteHandlers = append(b.deleteHandlers, h)
		b.regMu.Unlock()
		b.gen.Add(1)
	}
	return b
}

func (b *Bot) OnJoin[T JoinFunc](handler T) *Bot {
	if h := adaptFeedEvent[JoinContext]("OnJoin", handler); h != nil {
		b.regMu.Lock()
		b.joinHandlers = append(b.joinHandlers, h)
		b.regMu.Unlock()
		b.gen.Add(1)
	}
	return b
}

func (b *Bot) OnLeave[T LeaveFunc](handler T) *Bot {
	if h := adaptFeedEvent[LeaveContext]("OnLeave", handler); h != nil {
		b.regMu.Lock()
		b.leaveHandlers = append(b.leaveHandlers, h)
		b.regMu.Unlock()
		b.gen.Add(1)
	}
	return b
}

func (b *Bot) OnKick[T KickFunc](handler T) *Bot {
	if h := adaptFeedEvent[KickContext]("OnKick", handler); h != nil {
		b.regMu.Lock()
		b.kickHandlers = append(b.kickHandlers, h)
		b.regMu.Unlock()
		b.gen.Add(1)
	}
	return b
}

func (b *Bot) OnInvite[T InviteFunc](handler T) *Bot {
	if h := adaptFeedEvent[InviteContext]("OnInvite", handler); h != nil {
		b.regMu.Lock()
		b.inviteHandlers = append(b.inviteHandlers, h)
		b.regMu.Unlock()
		b.gen.Add(1)
	}
	return b
}

func (b *Bot) OnRevised[T RevisedFunc](handler T) *Bot {
	if h := adaptFeedEvent[RevisedContext]("OnRevised", handler); h != nil {
		b.regMu.Lock()
		b.revisedHandlers = append(b.revisedHandlers, h)
		b.regMu.Unlock()
		b.gen.Add(1)
	}
	return b
}

func (b *Bot) OnError[T ErrorFunc](handler T) *Bot {
	if h := adaptFeedEvent[ErrorInfo]("OnError", handler); h != nil {
		b.regMu.Lock()
		b.errorHandlers = append(b.errorHandlers, h)
		b.regMu.Unlock()
		b.gen.Add(1)
	}
	return b
}

func (b *Bot) OnPanic[T PanicFunc](handler T) *Bot {
	if h := adaptFeedEvent[PanicInfo]("OnPanic", handler); h != nil {
		b.regMu.Lock()
		b.panicHandlers = append(b.panicHandlers, h)
		b.regMu.Unlock()
		b.gen.Add(1)
	}
	return b
}

func (b *Bot) dispatchFeed(parent context.Context, feed *FeedEvent) {
	b.triggerOpenProfileCheck()
	var channelID int64
	if feed != nil {
		channelID = channelIDOf(feed.Channel)
	}
	defer b.recoverFeedPanic("feed handler", channelID)

	if feed == nil {
		return
	}
	if parent == nil {
		parent = context.Background()
	}

	state := b.snapshot()
	feedHandlers := state.feed
	deleteHandlers := state.deletes
	joinHandlers := state.joins
	leaveHandlers := state.leaves
	kickHandlers := state.kicks
	inviteHandlers := state.invites
	revisedHandlers := state.revised

	feed.Channel = bindChannel(b.client, b, feed.Channel)

	for _, h := range feedHandlers {
		if err := callFeedHandler(b, "feed", h, feed); err != nil {
			if isPanicError(err) {
				b.logf("[go-arisa] feed handler error (%s): %v", feed.Type, err)
				continue
			}
			b.reportError("feed handler", err, nil, channelIDOf(feed.Channel))
		}
	}

	if feed.Raw == nil {
		return
	}
	payload := feed.Raw.GetFeed()
	if payload == nil {
		return
	}

	ctx, cancel := context.WithTimeout(parent, b.handlerDeadline())
	defer cancel()

	switch {
	case payload.GetMessageDeleted() != nil:
		d := newDeleteContext(ctx, b.client, b, feed)
		if d.err != nil {
			b.logf("[go-arisa] delete feed: resolve message %d: %v", d.DeletedID, d.err)
		}
		runHandlers(b, "delete", deleteHandlers, d)

	case payload.GetMessageChanged() != nil:
		r := newRevisedContext(ctx, b.client, b, feed)
		if r.err != nil {
			b.logf("[go-arisa] revised feed: resolve message %d: %v", r.MessageID, r.err)
		}
		runHandlers(b, "revised", revisedHandlers, r)

	case payload.GetUserJoined() != nil:
		channel := feed.Channel
		joinedUsers := usersFromFeedUsers(payload.GetUserJoined().GetJoinedUsers())

		if strings.EqualFold(channel.Type, "OM") {
			if len(joinHandlers) == 0 {
				return
			}
			j := &JoinContext{Channel: channel, JoinUsers: joinedUsers, Sender: feed.Author, Raw: feed, ctx: ctx}
			runHandlers(b, "join", joinHandlers, j)
			return
		}
		if strings.EqualFold(channel.Type, "MultiChat") && len(inviteHandlers) > 0 {
			i := &InviteContext{Channel: channel, InviteUser: feed.Author, InvitedUsers: joinedUsers, Raw: feed, ctx: ctx}
			if len(joinedUsers) > 0 {
				i.InvitedUser = joinedUsers[0]
			}
			runHandlers(b, "invite", inviteHandlers, i)
		}

	case payload.GetUserLeft() != nil:
		if len(leaveHandlers) == 0 {
			return
		}
		l := &LeaveContext{
			Channel:   feed.Channel,
			LeaveUser: userFromFeedUser(payload.GetUserLeft().GetLeftMember()),
			Sender:    feed.Author,
			Raw:       feed,
			ctx:       ctx,
		}
		l.kicked = resolveLeaveKicked(ctx, b, l)
		runHandlers(b, "leave", leaveHandlers, l)

	case payload.GetUserKicked() != nil:
		kicked := payload.GetUserKicked()
		k := &KickContext{
			Channel:    feed.Channel,
			KickedUser: userFromFeedUser(kicked.GetKickedUser()),
			KickedBy:   userFromProto(kicked.GetKickedBy()),
			Sender:     feed.Author,
			Raw:        feed,
			ctx:        ctx,
		}
		runHandlers(b, "kick", kickHandlers, k)
	}
}

func resolveLeaveKicked(ctx context.Context, b *Bot, l *LeaveContext) bool {
	if b == nil || b.client == nil || l == nil || l.Channel == nil || l.LeaveUser == nil {
		return false
	}
	channelID, userID := l.Channel.ID, l.LeaveUser.ID
	if channelID == 0 || userID == 0 {
		return false
	}

	for attempt := 0; attempt < 2; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return false
			case <-time.After(120 * time.Millisecond):
			}
		}
		kicked, found, err := lookupLeaveKicked(ctx, b.client, channelID, userID)
		if err != nil {
			b.logf("[go-arisa] leave feed: read chat_logs: %v", err)
			return false
		}
		if found {
			return kicked
		}
	}
	return false
}

func lookupLeaveKicked(ctx context.Context, c *Client, channelID, userID int64) (kicked bool, found bool, err error) {
	rows, err := c.RawQuery(ctx, leaveKickQuery, channelID)
	if err != nil {
		return false, false, err
	}
	var decodeErr error
	for _, row := range rows {
		ciphertext, _ := row["message"].(string)
		if ciphertext == "" {
			continue
		}
		authorID := toInt64(row["user_id"])
		if authorID == 0 {
			continue
		}
		plain, err := decryptChatLog(ctx, c, ciphertext, row["v"], authorID)
		if err != nil {
			if decodeErr == nil {
				decodeErr = err
			}
			continue
		}
		if kicked, found = leaveKickFromPayload(plain, userID); found {
			return kicked, true, nil
		}
	}
	return false, false, decodeErr
}

func leaveKickFromPayload(plain string, userID int64) (kicked bool, found bool) {
	var payload struct {
		FeedType int  `json:"feedType"`
		Kicked   bool `json:"kicked"`
		Member   struct {
			UserID int64 `json:"userId"`
		} `json:"member"`
	}
	if err := jsonv2.Unmarshal([]byte(plain), &payload, jsonUnmarshalOptions); err != nil {
		return false, false
	}
	if payload.FeedType != 2 || payload.Member.UserID != userID {
		return false, false
	}
	return payload.Kicked, true
}

func decryptChatLog(ctx context.Context, c *Client, ciphertext string, meta any, userID int64) (string, error) {
	var (
		m struct {
			Enc uint32 `json:"enc"`
		}
		enc uint32
	)
	if s, ok := meta.(string); ok && s != "" {
		if err := jsonv2.Unmarshal([]byte(s), &m, jsonUnmarshalOptions); err != nil {
			return "", fmt.Errorf("arisa: decode chat_logs metadata: %w", err)
		}
		enc = m.Enc
	}
	return c.Decrypt(ctx, ciphertext, enc, userID)
}

func newDeleteContext(ctx context.Context, c *Client, b *Bot, feed *FeedEvent) *DeleteContext {
	d := &DeleteContext{
		Channel: bindChannel(c, b, feed.Channel),
		Sender:  feed.Author,
		Raw:     feed,
		ctx:     ctx,
	}
	payload := feed.Raw.GetFeed().GetMessageDeleted()
	if payload == nil {
		d.err = fmt.Errorf("arisa: not a message deleted feed")
		return d
	}
	d.DeletedID = payload.GetMessageId()

	if prev := payload.GetPreviousMessage(); prev != nil {
		me := messageFromProto(prev)
		if me.Channel == nil {
			me.Channel = d.Channel
		}
		d.DeletedChat = newChatContext(ctx, c, b, me)
		return d
	}

	if c == nil || d.Channel == nil || d.Channel.ID == 0 || d.DeletedID == 0 {
		d.err = fmt.Errorf("arisa: deleted message %d is not resolvable", d.DeletedID)
		return d
	}
	me, err := c.GetMessage(ctx, d.Channel.ID, d.DeletedID)
	switch {
	case err != nil:
		d.err = err
		return d
	case me == nil:
		d.err = fmt.Errorf("arisa: deleted message %d not found", d.DeletedID)
		return d
	}
	if me.Channel == nil {
		me.Channel = d.Channel
	}
	d.DeletedChat = newChatContext(ctx, c, b, me)
	return d
}

func newRevisedContext(ctx context.Context, c *Client, b *Bot, feed *FeedEvent) *RevisedContext {
	r := &RevisedContext{
		Channel: bindChannel(c, b, feed.Channel),
		Sender:  feed.Author,
		Raw:     feed,
		ctx:     ctx,
	}
	payload := feed.Raw.GetFeed().GetMessageChanged()
	if payload == nil {
		r.err = fmt.Errorf("arisa: not a message changed feed")
		return r
	}
	r.MessageID = payload.GetMessageId()
	r.TargetRevision = payload.GetTargetRevision()

	var snapshot *MessageEvent
	if changed := payload.GetMessage(); changed != nil {
		snapshot = messageFromProto(changed)
	} else if c != nil && r.Channel != nil && r.Channel.ID != 0 && r.MessageID != 0 {
		me, err := c.GetMessage(ctx, r.Channel.ID, r.MessageID)
		switch {
		case err != nil:
			r.err = err
		case me == nil:
			r.err = fmt.Errorf("arisa: revised message %d not found", r.MessageID)
		default:
			snapshot = me
		}
	}

	if snapshot == nil {
		return r
	}
	if snapshot.Channel == nil {
		snapshot.Channel = r.Channel
	}
	r.RevisedLog = newChatContext(ctx, c, b, snapshot)
	r.RevisedText = snapshot.Text
	r.OriginText = previousRevisionText(snapshot, r.TargetRevision)
	return r
}

func previousRevisionText(message *MessageEvent, targetRevision int64) string {
	if message == nil {
		return ""
	}
	best := Revision{Revision: -1}
	for _, revision := range message.Revisions {
		if targetRevision > 0 && revision.Revision >= targetRevision {
			continue
		}
		if revision.Revision >= best.Revision {
			best = revision
		}
	}
	return best.Message
}
