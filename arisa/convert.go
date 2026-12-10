package arisa

import (
	"strconv"
	"strings"
	"time"

	arisav1 "github.com/mini-friedegg/mio/gen/arisa/v1"
)

func userFromProto(m *arisav1.Member) *User {
	if m == nil {
		return nil
	}
	u := &User{
		ID:              m.GetId(),
		Name:            m.GetNickname(),
		IsMine:          m.GetIsMine(),
		ProfileImageURL: m.GetProfileImageUrl(),
	}
	if oc := m.GetOpenChannel(); oc != nil {
		u.ProfileType = oc.GetProfileType()
		u.Type = linkMemberType(oc.GetLinkMemberType())
		u.LinkID = oc.GetProfileLinkId()
	}
	return u
}

func userFromFeedUser(f *arisav1.FeedUser) *User {
	if f == nil {
		return nil
	}
	return &User{ID: f.GetId(), Name: f.GetNickname()}
}

func usersFromFeedUsers(fs []*arisav1.FeedUser) []*User {
	if len(fs) == 0 {
		return nil
	}
	out := make([]*User, 0, len(fs))
	for _, f := range fs {
		if u := userFromFeedUser(f); u != nil {
			out = append(out, u)
		}
	}
	return out
}

func linkMemberType(t arisav1.LinkMemberType) string {
	switch t {
	case arisav1.LinkMemberType_LINK_MEMBER_TYPE_HOST:
		return "host"
	case arisav1.LinkMemberType_LINK_MEMBER_TYPE_MODERATOR:
		return "moderator"
	case arisav1.LinkMemberType_LINK_MEMBER_TYPE_MEMBER:
		return "member"
	case arisav1.LinkMemberType_LINK_MEMBER_TYPE_BOT:
		return "bot"
	default:
		return "unknown"
	}
}

func channelFromProto(c *arisav1.Channel) *Channel {
	if c == nil {
		return nil
	}
	return &Channel{
		ID:          c.GetId(),
		Type:        c.GetChannelType(),
		Name:        c.GetName(),
		PrivateName: c.GetPrivateName(),
	}
}

func messageFromProto(m *arisav1.MessageEvent) *MessageEvent {
	if m == nil {
		return nil
	}
	me := &MessageEvent{
		ID:            m.GetMessageId(),
		ThreadID:      m.GetThreadId(),
		Scope:         m.GetScope().String(),
		Type:          m.GetMessageType(),
		Channel:       channelFromProto(m.GetChannel()),
		Author:        userFromProto(m.GetAuthor()),
		Text:          m.GetMessage(),
		AttachmentRaw: m.GetAttachmentJson(),
	}
	if me.Channel != nil {
		me.ChatID = me.Channel.ID
	}
	if me.Author != nil {
		me.UserID = me.Author.ID
	}

	if raw := strings.TrimSpace(me.AttachmentRaw); raw != "" && raw != "null" {
		if value, err := decodeJSON([]byte(raw)); err == nil {
			if att, ok := value.(map[string]any); ok {
				me.Attachment = att
			}
		}
	}

	for _, r := range m.GetModifyLog() {
		me.Revisions = append(me.Revisions, Revision{Revision: r.GetRevision(), Message: r.GetMessage()})
	}
	return me
}

func eventFromProto(ev *arisav1.Event) *Event {
	if ev == nil {
		return nil
	}
	if m := ev.GetMessage(); m != nil {
		return &Event{Message: messageFromProto(m)}
	}
	if f := ev.GetFeed(); f != nil {
		return &Event{Feed: feedFromProto(f)}
	}
	return &Event{}
}

func feedFromProto(f *arisav1.FeedEvent) *FeedEvent {
	if f == nil {
		return nil
	}
	kind, payload := feedPayload(f.GetFeed())
	return &FeedEvent{
		Channel: channelFromProto(f.GetChannel()),
		Author:  userFromProto(f.GetAuthor()),
		Type:    kind,
		Payload: payload,
		Raw:     f,
	}
}

func feedPayload(f *arisav1.FeedPayload) (string, any) {
	switch v := f.GetValue().(type) {
	case *arisav1.FeedPayload_UserJoined:
		return "user_joined", v.UserJoined
	case *arisav1.FeedPayload_UserLeft:
		return "user_left", v.UserLeft
	case *arisav1.FeedPayload_UserKicked:
		return "user_kicked", v.UserKicked
	case *arisav1.FeedPayload_MessageDeleted:
		return "message_deleted", v.MessageDeleted
	case *arisav1.FeedPayload_MessageChanged:
		return "message_changed", v.MessageChanged
	case *arisav1.FeedPayload_MessageHidden:
		return "message_hidden", v.MessageHidden
	case *arisav1.FeedPayload_HostChanged:
		return "host_changed", v.HostChanged
	case *arisav1.FeedPayload_ModeratorAdded:
		return "moderator_added", v.ModeratorAdded
	case *arisav1.FeedPayload_ModeratorRemoved:
		return "moderator_removed", v.ModeratorRemoved
	case *arisav1.FeedPayload_ManagerSpeakerMode:
		return "manager_speaker_mode", v.ManagerSpeakerMode
	case *arisav1.FeedPayload_OpenLinkDeleted:
		return "open_link_deleted", v.OpenLinkDeleted
	case *arisav1.FeedPayload_Unknown:
		return "unknown", v.Unknown
	default:
		return "unknown", nil
	}
}

func timeFromRFC3339(value string) time.Time {
	if value == "" {
		return time.Time{}
	}
	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return time.Time{}
	}
	return parsed
}

func timeFromUnix(seconds int64) time.Time {
	if seconds <= 0 {
		return time.Time{}
	}
	return time.Unix(seconds, 0)
}

func toInt64(v any) int64 {
	switch n := v.(type) {
	case int64:
		return n
	case int:
		return int64(n)
	case int32:
		return int64(n)
	case uint64:
		return int64(n)
	case float64:
		return int64(n)
	case JSONNumber:
		if i, err := n.Int64(); err == nil {
			return i
		}
		if f, err := n.Float64(); err == nil {
			return int64(f)
		}
	case string:
		s := strings.TrimSpace(n)
		if s == "" || s == "null" || s == "<nil>" {
			return 0
		}
		if i, err := strconv.ParseInt(s, 10, 64); err == nil {
			return i
		}
	}
	return 0
}
