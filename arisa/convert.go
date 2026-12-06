package arisa

import (
	"encoding/json"
	"strconv"
	"strings"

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
		u.Type = linkMemberTypeString(oc.GetLinkMemberType())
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

func linkMemberTypeString(t arisav1.LinkMemberType) string {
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
		dec := json.NewDecoder(strings.NewReader(raw))
		dec.UseNumber()

		var att map[string]any
		if err := dec.Decode(&att); err == nil {
			me.Attachment = att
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

	payload := f.GetFeed()
	return &FeedEvent{
		Channel: channelFromProto(f.GetChannel()),
		Author:  userFromProto(f.GetAuthor()),
		Type:    feedTypeName(payload),
		Payload: feedPayloadValue(payload),
		Raw:     f,
	}
}

func feedTypeName(f *arisav1.FeedPayload) string {
	switch f.GetValue().(type) {
	case *arisav1.FeedPayload_UserJoined:
		return "user_joined"
	case *arisav1.FeedPayload_UserLeft:
		return "user_left"
	case *arisav1.FeedPayload_UserKicked:
		return "user_kicked"
	case *arisav1.FeedPayload_MessageDeleted:
		return "message_deleted"
	case *arisav1.FeedPayload_MessageChanged:
		return "message_changed"
	case *arisav1.FeedPayload_MessageHidden:
		return "message_hidden"
	case *arisav1.FeedPayload_HostChanged:
		return "host_changed"
	case *arisav1.FeedPayload_ModeratorAdded:
		return "moderator_added"
	case *arisav1.FeedPayload_ModeratorRemoved:
		return "moderator_removed"
	case *arisav1.FeedPayload_ManagerSpeakerMode:
		return "manager_speaker_mode"
	case *arisav1.FeedPayload_OpenLinkDeleted:
		return "open_link_deleted"
	case *arisav1.FeedPayload_Unknown:
		return "unknown"
	default:
		return "unknown"
	}
}

func feedPayloadValue(f *arisav1.FeedPayload) any {
	switch v := f.GetValue().(type) {
	case *arisav1.FeedPayload_UserJoined:
		return v.UserJoined
	case *arisav1.FeedPayload_UserLeft:
		return v.UserLeft
	case *arisav1.FeedPayload_UserKicked:
		return v.UserKicked
	case *arisav1.FeedPayload_MessageDeleted:
		return v.MessageDeleted
	case *arisav1.FeedPayload_MessageChanged:
		return v.MessageChanged
	case *arisav1.FeedPayload_MessageHidden:
		return v.MessageHidden
	case *arisav1.FeedPayload_HostChanged:
		return v.HostChanged
	case *arisav1.FeedPayload_ModeratorAdded:
		return v.ModeratorAdded
	case *arisav1.FeedPayload_ModeratorRemoved:
		return v.ModeratorRemoved
	case *arisav1.FeedPayload_ManagerSpeakerMode:
		return v.ManagerSpeakerMode
	case *arisav1.FeedPayload_OpenLinkDeleted:
		return v.OpenLinkDeleted
	case *arisav1.FeedPayload_Unknown:
		return v.Unknown
	default:
		return nil
	}
}

func toInt64(v any) int64 {
	switch n := v.(type) {
	case nil:
		return 0
	case int64:
		return n
	case int:
		return int64(n)
	case float64:
		return int64(n)
	case json.Number:
		i, err := n.Int64()
		if err != nil {
			f, ferr := n.Float64()
			if ferr != nil {
				return 0
			}
			return int64(f)
		}
		return i
	case string:
		i, err := strconv.ParseInt(strings.TrimSpace(n), 10, 64)
		if err != nil {
			return 0
		}
		return i
	default:
		return 0
	}
}
