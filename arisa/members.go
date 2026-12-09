package arisa

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"

	arisav1 "github.com/mini-friedegg/mio/gen/arisa/v1"
)

const (
	memberWorkers         = 8
	openChatMemberActive  = 1000
	channelLinkCacheLimit = 4096
	openChatMemberQuery   = "SELECT link_id, user_id, type, nickname, profile_image_url, full_profile_image_url, original_profile_image_url, link_member_type, profile_link_id, privilege, report, enc FROM db2.open_chat_member WHERE involved_chat_id = ? ORDER BY _id"
	chatRoomMemberQuery   = "SELECT active_member_ids FROM chat_rooms WHERE id = ?"
	channelLinkQuery      = "SELECT link_id FROM chat_rooms WHERE id = ?"
	profileLinkQuery      = "SELECT profile_link_id FROM db2.open_chat_member WHERE involved_chat_id = ? AND user_id = ?"
	warehouseRoleQuery    = "SELECT host_id, staff FROM db1.warehouse_info WHERE chat_id = ?"
	userProfileQuery      = "SELECT id, nickname, profile_image_url, full_profile_image_url, original_profile_image_url FROM user.user WHERE id IN (%s)"
)

type linkIDCache[K comparable] struct {
	ids   sync.Map
	count atomic.Int64
}

func (l *linkIDCache[K]) load(key K) (int64, bool) {
	cached, ok := l.ids.Load(key)
	if !ok {
		return 0, false
	}
	linkID, ok := cached.(int64)
	if !ok {
		l.ids.LoadAndDelete(key)
		return 0, false
	}
	return linkID, true
}

func (l *linkIDCache[K]) store(key K, linkID int64) {
	if _, ok := l.ids.Load(key); ok {
		return
	}
	if l.count.Add(1) > channelLinkCacheLimit {
		l.count.Add(-1)
		return
	}
	if _, loaded := l.ids.LoadOrStore(key, linkID); loaded {
		l.count.Add(-1)
	}
}

type userProfile struct {
	nickname string
	profile  string
	full     string
	original string
}

func (ch *Channel) GetMembers(ctx context.Context) ([]*Member, error) {
	return callChannel(orBackground(ctx), ch, func(ctx context.Context, c *Client) ([]*Member, error) {
		if ch.IsOpenChat() {
			return c.openChatMembers(ctx, ch.ID)
		}
		return c.chatRoomMembers(ctx, ch)
	})
}

func (c *Client) openChatMembers(ctx context.Context, channelID int64) ([]*Member, error) {
	rows, err := c.RawQuery(ctx, openChatMemberQuery, channelID)
	if err != nil || len(rows) == 0 {
		return nil, err
	}

	members := make([]*Member, len(rows))
	jobs := make(chan int)
	var wg sync.WaitGroup
	for range min(len(rows), memberWorkers) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range jobs {
				members[i] = c.memberFromRow(ctx, rows[i])
			}
		}()
	}
	for i := range rows {
		select {
		case jobs <- i:
		case <-ctx.Done():
			close(jobs)
			wg.Wait()
			return nil, ctx.Err()
		}
	}
	close(jobs)
	wg.Wait()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return members, nil
}

func (c *Client) chatRoomMembers(ctx context.Context, ch *Channel) ([]*Member, error) {
	rows, err := c.RawQuery(ctx, chatRoomMemberQuery, ch.ID)
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	ids := parseJSONInt64Array(rows[0]["active_member_ids"])
	if len(ids) == 0 {
		return nil, nil
	}
	profiles, err := c.userProfiles(ctx, ids)
	if err != nil {
		return nil, err
	}
	roles, err := c.chatRoles(ctx, ch.ID)
	if err != nil {
		return nil, err
	}

	members := make([]*Member, 0, len(ids))
	for _, id := range ids {
		if id == 0 {
			continue
		}
		role := roles[id]
		if role == "" {
			role = "member"
		}
		profile := profiles[id]
		members = append(members, &Member{
			ID:                      id,
			Nickname:                profile.nickname,
			Type:                    role,
			ProfileImageURL:         profile.profile,
			FullProfileImageURL:     profile.full,
			OriginalProfileImageURL: profile.original,
			RoomLinkID:              ch.LinkID,
			Active:                  true,
		})
	}
	return members, nil
}

func (c *Client) memberFromRow(ctx context.Context, row map[string]any) *Member {
	enc := uint32(rowInt64(row, "enc"))
	kind := int(rowInt64(row, "link_member_type"))
	return &Member{
		ID:                      rowInt64(row, "user_id"),
		Nickname:                c.decryptCipher(ctx, rowString(row, "nickname"), enc),
		Type:                    linkMemberType(arisav1.LinkMemberType(kind)),
		LinkMemberType:          kind,
		ProfileImageURL:         c.decryptCipher(ctx, rowString(row, "profile_image_url"), enc),
		FullProfileImageURL:     c.decryptCipher(ctx, rowString(row, "full_profile_image_url"), enc),
		OriginalProfileImageURL: c.decryptCipher(ctx, rowString(row, "original_profile_image_url"), enc),
		LinkID:                  rowInt64(row, "profile_link_id"),
		RoomLinkID:              rowInt64(row, "link_id"),
		Privilege:               int(rowInt64(row, "privilege")),
		Report:                  int(rowInt64(row, "report")),
		Active:                  rowInt64(row, "type") == openChatMemberActive,
	}
}

func (c *Client) decryptCipher(ctx context.Context, ciphertext string, enc uint32) string {
	if ciphertext == "" || enc == 0 {
		return ""
	}
	plain, err := c.Decrypt(ctx, ciphertext, enc)
	if err != nil {
		return ""
	}
	return plain
}

func (c *Client) userProfiles(ctx context.Context, ids []int64) (map[int64]userProfile, error) {
	profiles := make(map[int64]userProfile, len(ids))
	for _, batch := range idBatches(ids, allChannelsBatch) {
		sql := fmt.Sprintf(userProfileQuery, idPlaceholders(len(batch)))
		rows, err := c.rawQuery(ctx, sql, len(batch), int64Params(batch)...)
		if err != nil {
			return nil, err
		}
		for _, row := range rows {
			id := rowInt64(row, "id")
			if id == 0 {
				continue
			}
			profiles[id] = userProfile{
				nickname: strings.TrimSpace(rowString(row, "nickname")),
				profile:  rowString(row, "profile_image_url"),
				full:     rowString(row, "full_profile_image_url"),
				original: rowString(row, "original_profile_image_url"),
			}
		}
	}
	return profiles, nil
}

func (c *Client) chatRoles(ctx context.Context, channelID int64) (map[int64]string, error) {
	rows, err := c.RawQuery(ctx, warehouseRoleQuery, channelID)
	if err != nil {
		return nil, err
	}
	roles := make(map[int64]string, 2)
	for _, row := range rows {
		if id := rowInt64(row, "host_id"); id != 0 {
			roles[id] = "host"
		}
		for _, token := range strings.Split(rowString(row, "staff"), ",") {
			id, err := strconv.ParseInt(strings.TrimSpace(token), 10, 64)
			if err != nil || id == 0 || roles[id] == "host" {
				continue
			}
			roles[id] = "moderator"
		}
	}
	return roles, nil
}

func (c *Client) fillLinkID(ctx context.Context, ch *Channel) {
	if c == nil || ch == nil || ch.LinkID != 0 || !ch.IsOpenChat() {
		return
	}
	if linkID, ok := c.linkIDs.load(ch.ID); ok {
		ch.LinkID = linkID
		return
	}
	rows, err := c.RawQuery(ctx, channelLinkQuery, ch.ID)
	if err != nil || len(rows) == 0 {
		return
	}
	ch.LinkID = rowInt64(rows[0], "link_id")
	if ch.LinkID != 0 {
		c.linkIDs.store(ch.ID, ch.LinkID)
	}
}

func (c *Client) profileLinkID(ctx context.Context, ch *Channel, user *User) int64 {
	if c == nil || user == nil {
		return 0
	}
	if user.LinkID != 0 {
		return user.LinkID
	}
	if ch == nil || !ch.IsOpenChat() || user.ID == 0 {
		return 0
	}
	key := [2]int64{ch.ID, user.ID}
	if linkID, ok := c.profileLinks.load(key); ok {
		return linkID
	}
	rows, err := c.RawQuery(ctx, profileLinkQuery, ch.ID, user.ID)
	if err != nil || len(rows) == 0 {
		return 0
	}
	linkID := rowInt64(rows[0], "profile_link_id")
	if linkID != 0 {
		c.profileLinks.store(key, linkID)
	}
	return linkID
}
