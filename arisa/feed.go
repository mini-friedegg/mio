package arisa

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// DeleteContext describes a message deletion feed (KakaoTalk feedType 14).
// DeletedChat is the original message resolved from the feed payload, or looked
// up through the Arisa server when the payload does not carry it.
type DeleteContext struct {
	Channel *Channel
	Sender  *User
	Raw     *FeedEvent

	DeletedID   int64
	DeletedChat *ChatContext

	Hidden bool
	ByHost bool

	err error
}

// Err reports why DeletedChat could not be resolved, if it could not.
func (d *DeleteContext) Err() error {
	if d == nil {
		return fmt.Errorf("arisa: delete context is nil")
	}
	return d.err
}

// JoinContext describes users joining a channel (KakaoTalk feedType 1 and 4).
type JoinContext struct {
	Channel   *Channel
	JoinUsers []*User
	Sender    *User
	Raw       *FeedEvent
}

// LeaveContext describes a user leaving a channel (KakaoTalk feedType 2).
// IsKicked reports a group-chat kick, which KakaoTalk delivers as a leave feed.
type LeaveContext struct {
	Channel   *Channel
	LeaveUser *User
	Hidden    bool
	Sender    *User
	Raw       *FeedEvent

	kicked bool
}

// IsKicked reports whether the leave was a group-chat kick.
func (l *LeaveContext) IsKicked() bool {
	return l != nil && l.kicked
}

// KickContext describes an OpenChat kick (KakaoTalk feedType 6).
type KickContext struct {
	Channel    *Channel
	KickedUser *User
	KickedBy   *User
	Sender     *User
	Raw        *FeedEvent
}

// InviteContext describes an invitation to a normal group chat (KakaoTalk
// feedType 1 in a MultiChat room). InviteUser is the inviter and InvitedUser is
// the first invited user for convenience.
type InviteContext struct {
	Channel      *Channel
	InviteUser   *User
	InvitedUsers []*User
	InvitedUser  *User
	Raw          *FeedEvent
}

// RevisedContext describes an edited message (KakaoTalk feedType 25). OriginText
// is the text of the revision before the edit, RevisedText is the current text,
// and RevisedLog is the current message as a ChatContext. Its Revisions still
// carry every earlier revision.
type RevisedContext struct {
	Channel *Channel
	Sender  *User
	Raw     *FeedEvent

	MessageID      int64
	TargetRevision int64

	OriginText  string
	RevisedText string
	RevisedLog  *ChatContext

	err error
}

// Err reports why RevisedLog could not be resolved, if it could not.
func (r *RevisedContext) Err() error {
	if r == nil {
		return fmt.Errorf("arisa: revised context is nil")
	}
	return r.err
}

type DeleteHandler func(*DeleteContext) error
type JoinHandler func(*JoinContext) error
type LeaveHandler func(*LeaveContext) error
type KickHandler func(*KickContext) error
type InviteHandler func(*InviteContext) error
type RevisedHandler func(*RevisedContext) error

// OnDelete registers a handler for message deletion feeds.
func (b *Bot) OnDelete(handler any) *Bot {
	if h := adaptDeleteHandler(handler); h != nil {
		b.deleteHandlers = append(b.deleteHandlers, h)
	}
	return b
}

// OnJoin registers a handler for channel join feeds.
func (b *Bot) OnJoin(handler any) *Bot {
	if h := adaptJoinHandler(handler); h != nil {
		b.joinHandlers = append(b.joinHandlers, h)
	}
	return b
}

// OnLeave registers a handler for channel leave feeds.
func (b *Bot) OnLeave(handler any) *Bot {
	if h := adaptLeaveHandler(handler); h != nil {
		b.leaveHandlers = append(b.leaveHandlers, h)
	}
	return b
}

// OnKick registers a handler for OpenChat kick feeds.
func (b *Bot) OnKick(handler any) *Bot {
	if h := adaptKickHandler(handler); h != nil {
		b.kickHandlers = append(b.kickHandlers, h)
	}
	return b
}

// OnInvite registers a handler for invite feeds.
func (b *Bot) OnInvite(handler any) *Bot {
	if h := adaptInviteHandler(handler); h != nil {
		b.inviteHandlers = append(b.inviteHandlers, h)
	}
	return b
}

// OnRevised registers a handler for message edit feeds (feedType 25). OnFeed
// keeps receiving the same event.
func (b *Bot) OnRevised(handler any) *Bot {
	if h := adaptRevisedHandler(handler); h != nil {
		b.revisedHandlers = append(b.revisedHandlers, h)
	}
	return b
}

func adaptDeleteHandler(handler any) DeleteHandler {
	switch fn := handler.(type) {
	case nil:
		return nil
	case DeleteHandler:
		return fn
	case func(*DeleteContext):
		return func(c *DeleteContext) error { fn(c); return nil }
	default:
		panic(fmt.Sprintf("arisa: OnDelete unsupported handler type %T", handler))
	}
}

func adaptJoinHandler(handler any) JoinHandler {
	switch fn := handler.(type) {
	case nil:
		return nil
	case JoinHandler:
		return fn
	case func(*JoinContext):
		return func(c *JoinContext) error { fn(c); return nil }
	default:
		panic(fmt.Sprintf("arisa: OnJoin unsupported handler type %T", handler))
	}
}

func adaptLeaveHandler(handler any) LeaveHandler {
	switch fn := handler.(type) {
	case nil:
		return nil
	case LeaveHandler:
		return fn
	case func(*LeaveContext):
		return func(c *LeaveContext) error { fn(c); return nil }
	default:
		panic(fmt.Sprintf("arisa: OnLeave unsupported handler type %T", handler))
	}
}

func adaptKickHandler(handler any) KickHandler {
	switch fn := handler.(type) {
	case nil:
		return nil
	case KickHandler:
		return fn
	case func(*KickContext):
		return func(c *KickContext) error { fn(c); return nil }
	default:
		panic(fmt.Sprintf("arisa: OnKick unsupported handler type %T", handler))
	}
}

func adaptInviteHandler(handler any) InviteHandler {
	switch fn := handler.(type) {
	case nil:
		return nil
	case InviteHandler:
		return fn
	case func(*InviteContext):
		return func(c *InviteContext) error { fn(c); return nil }
	default:
		panic(fmt.Sprintf("arisa: OnInvite unsupported handler type %T", handler))
	}
}

func adaptRevisedHandler(handler any) RevisedHandler {
	switch fn := handler.(type) {
	case nil:
		return nil
	case RevisedHandler:
		return fn
	case func(*RevisedContext):
		return func(c *RevisedContext) error { fn(c); return nil }
	default:
		panic(fmt.Sprintf("arisa: OnRevised unsupported handler type %T", handler))
	}
}

// dispatchFeed runs every generic OnFeed handler first, then the dedicated
// delete/join/leave/kick/invite/revised handlers. OnFeed keeps receiving all
// feeds.
func (b *Bot) dispatchFeed(parent context.Context, feed *FeedEvent) {
	if feed == nil {
		return
	}
	if parent == nil {
		parent = context.Background()
	}

	for _, h := range b.feedHandlers {
		if err := h(feed); err != nil {
			b.logf("[go-arisa] feed handler error (%s): %v", feed.Type, err)
		}
	}

	if feed.Raw == nil {
		return
	}
	payload := feed.Raw.GetFeed()
	if payload == nil {
		return
	}

	ctx, cancel := context.WithTimeout(parent, 15*time.Second)
	defer cancel()

	switch {
	case payload.GetMessageDeleted() != nil:
		d := newDeleteContext(ctx, b.client, b, feed)
		if d.err != nil {
			b.logf("[go-arisa] delete feed: resolve message %d: %v", d.DeletedID, d.err)
		}
		for _, h := range b.deleteHandlers {
			if err := h(d); err != nil {
				b.logf("[go-arisa] delete handler error: %v", err)
			}
		}

	case payload.GetMessageChanged() != nil:
		r := newRevisedContext(ctx, b.client, b, feed)
		if r.err != nil {
			b.logf("[go-arisa] revised feed: resolve message %d: %v", r.MessageID, r.err)
		}
		for _, h := range b.revisedHandlers {
			if err := h(r); err != nil {
				b.logf("[go-arisa] revised handler error: %v", err)
			}
		}

	case payload.GetUserJoined() != nil:
		joined := payload.GetUserJoined()
		channel := bindFeedChannel(b.client, b, feed.Channel)
		joinedUsers := usersFromFeedUsers(joined.GetJoinedUsers())

		// OnJoin is only for OpenMultiChat ("OM") joins.
		if strings.EqualFold(channel.Type, "OM") {
			j := &JoinContext{
				Channel:   channel,
				JoinUsers: joinedUsers,
				Sender:    feed.Author,
				Raw:       feed,
			}
			for _, h := range b.joinHandlers {
				if err := h(j); err != nil {
					b.logf("[go-arisa] join handler error: %v", err)
				}
			}
			return
		}

		// FeedType 1 in a normal group chat is an invitation.
		if strings.EqualFold(channel.Type, "MultiChat") && len(b.inviteHandlers) > 0 {
			i := &InviteContext{
				Channel:      channel,
				InviteUser:   feed.Author,
				InvitedUsers: joinedUsers,
				Raw:          feed,
			}
			if len(joinedUsers) > 0 {
				i.InvitedUser = joinedUsers[0]
			}
			for _, h := range b.inviteHandlers {
				if err := h(i); err != nil {
					b.logf("[go-arisa] invite handler error: %v", err)
				}
			}
		}

	case payload.GetUserLeft() != nil:
		left := payload.GetUserLeft()
		l := &LeaveContext{
			Channel:   bindFeedChannel(b.client, b, feed.Channel),
			LeaveUser: userFromFeedUser(left.GetLeftMember()),
			Sender:    feed.Author,
			Raw:       feed,
		}
		l.kicked = resolveLeaveKicked(ctx, b, l)
		for _, h := range b.leaveHandlers {
			if err := h(l); err != nil {
				b.logf("[go-arisa] leave handler error: %v", err)
			}
		}

	case payload.GetUserKicked() != nil:
		kicked := payload.GetUserKicked()
		k := &KickContext{
			Channel:    bindFeedChannel(b.client, b, feed.Channel),
			KickedUser: userFromFeedUser(kicked.GetKickedUser()),
			KickedBy:   userFromProto(kicked.GetKickedBy()),
			Sender:     feed.Author,
			Raw:        feed,
		}
		for _, h := range b.kickHandlers {
			if err := h(k); err != nil {
				b.logf("[go-arisa] kick handler error: %v", err)
			}
		}
	}
}

func bindFeedChannel(c *Client, b *Bot, ch *Channel) *Channel {
	if ch == nil {
		return &Channel{client: c, bot: b}
	}
	cp := *ch
	cp.client = c
	cp.bot = b
	if cp.Name == "" {
		if cp.PrivateName != "" {
			cp.Name = cp.PrivateName
		} else if cp.ID != 0 {
			cp.Name = fmt.Sprintf("%d", cp.ID)
		}
	}
	return &cp
}

// resolveLeaveKicked reports whether a user_left feed was a group-chat kick.
//
// KakaoTalk stores a MultiChat kick in chat_logs as a feedType 2 payload with
// "kicked": true, but the Arisa FeedEvent proto (FeedUserLeft) carries only the
// left member, so the flag never arrives on its own. Read the leave payload back
// from chat_logs and match it to the member that left. A feed can reach the
// client just before its chat_logs row is visible, so one short retry follows a
// miss.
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

// lookupLeaveKicked reads the newest leave payloads of a channel and reports
// whether the one for userID carries the kick flag. found is false when no
// matching leave payload was visible yet.
func lookupLeaveKicked(ctx context.Context, c *Client, channelID, userID int64) (kicked bool, found bool, err error) {
	rows, err := c.RawQuery(ctx,
		"SELECT message, v FROM chat_logs WHERE chat_id = ? AND type = 0 AND v LIKE '%DELMEM%' ORDER BY _id DESC LIMIT 6",
		channelID)
	if err != nil {
		return false, false, err
	}
	for _, row := range rows {
		ciphertext, _ := row["message"].(string)
		if ciphertext == "" {
			continue
		}
		authorID := anyToInt64(row["user_id"])
		if authorID == 0 {
			authorID = userID
		}
		plain, err := decryptChatLog(ctx, c, ciphertext, row["v"], authorID)
		if err != nil {
			return false, false, err
		}
		kicked, found = leaveKickFromPayload(plain, userID)
		if found {
			return kicked, true, nil
		}
	}
	return false, false, nil
}

// leaveKickFromPayload reports whether a chat_logs leave payload belongs to
// userID and, if it does, whether it is marked as a kick. A kick payload carries
// "kicked": true next to the leaving member (MultiChat); voluntary leaves omit
// the flag.
func leaveKickFromPayload(plain string, userID int64) (kicked bool, found bool) {
	var payload struct {
		FeedType int  `json:"feedType"`
		Kicked   bool `json:"kicked"`
		Member   struct {
			UserID int64 `json:"userId"`
		} `json:"member"`
	}
	if err := json.Unmarshal([]byte(plain), &payload); err != nil {
		return false, false
	}
	if payload.FeedType != 2 || payload.Member.UserID != userID {
		return false, false
	}
	return payload.Kicked, true
}

// decryptChatLog decrypts a chat_logs message with the enc value its metadata
// column (v) carries. KakaoTalk encrypts each log for its author, so the row's
// user_id must be passed along or the server returns the ciphertext unchanged.
func decryptChatLog(ctx context.Context, c *Client, ciphertext string, meta any, userID int64) (string, error) {
	var enc uint32
	if s, ok := meta.(string); ok && s != "" {
		var m struct {
			Enc uint32 `json:"enc"`
		}
		if err := json.Unmarshal([]byte(s), &m); err != nil {
			return "", fmt.Errorf("arisa: decode chat_logs metadata: %w", err)
		}
		enc = m.Enc
	}
	return c.Decrypt(ctx, ciphertext, enc, userID)
}

func newDeleteContext(ctx context.Context, c *Client, b *Bot, feed *FeedEvent) *DeleteContext {
	d := &DeleteContext{
		Channel: bindFeedChannel(c, b, feed.Channel),
		Sender:  feed.Author,
		Raw:     feed,
	}
	if feed.Raw == nil || feed.Raw.GetFeed() == nil || feed.Raw.GetFeed().GetMessageDeleted() == nil {
		d.err = fmt.Errorf("arisa: not a message deleted feed")
		return d
	}

	payload := feed.Raw.GetFeed().GetMessageDeleted()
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
	if err != nil {
		d.err = err
		return d
	}
	if me == nil {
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
		Channel: bindFeedChannel(c, b, feed.Channel),
		Sender:  feed.Author,
		Raw:     feed,
	}
	if feed.Raw == nil || feed.Raw.GetFeed() == nil || feed.Raw.GetFeed().GetMessageChanged() == nil {
		r.err = fmt.Errorf("arisa: not a message changed feed")
		return r
	}

	payload := feed.Raw.GetFeed().GetMessageChanged()
	r.MessageID = payload.GetMessageId()
	r.TargetRevision = payload.GetTargetRevision()

	var snapshot *MessageEvent
	if changed := payload.GetMessage(); changed != nil {
		snapshot = messageFromProto(changed)
	} else if c != nil && r.Channel != nil && r.Channel.ID != 0 && r.MessageID != 0 {
		me, err := c.GetMessage(ctx, r.Channel.ID, r.MessageID)
		if err != nil {
			r.err = err
		} else if me == nil {
			r.err = fmt.Errorf("arisa: revised message %d not found", r.MessageID)
		} else {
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

// previousRevisionText returns the last revision text before targetRevision.
func previousRevisionText(message *MessageEvent, targetRevision int64) string {
	if message == nil {
		return ""
	}
	var (
		bestRevision int64 = -1
		bestText     string
	)
	for _, revision := range message.Revisions {
		if targetRevision > 0 && revision.Revision >= targetRevision {
			continue
		}
		if revision.Revision >= bestRevision {
			bestRevision = revision.Revision
			bestText = revision.Message
		}
	}
	return bestText
}
