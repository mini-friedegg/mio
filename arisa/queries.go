package arisa

import "context"

// Every statement the package sends to the KakaoTalk database lives here, so
// the rest of the package never spells out the device schema.

const (
	maxChatLogIDQuery = "SELECT MAX(id) AS m FROM chat_logs"

	chatRoomColumns        = "id, type, link_id, last_log_id, last_updated_at, unread_count, last_read_log_id, last_joined_log_id, active_members_count, active_member_ids, meta, private_meta, v, is_hint"
	chatRoomWarehouseQuery = "SELECT meta, v FROM chat_rooms WHERE id = ?"

	channelsByIDsQuery   = "SELECT " + chatRoomColumns + " FROM chat_rooms WHERE id IN (%s)"
	allChannelsPageQuery = "SELECT " + chatRoomColumns + " FROM chat_rooms WHERE id > ? ORDER BY id ASC LIMIT %d"
	openLinkNamesQuery   = "SELECT id, name FROM db2.open_link WHERE id IN (%s)"
	userNicknamesQuery   = "SELECT id, nickname FROM user.user WHERE id IN (%s)"

	chatRoomMemberQuery     = "SELECT active_member_ids FROM chat_rooms WHERE id = ?"
	chatRoomWatermarksQuery = "SELECT active_member_ids, watermarks FROM chat_rooms WHERE id = ?"
	channelLinkQuery        = "SELECT link_id FROM chat_rooms WHERE id = ?"
	openChatRoomIDsQuery    = "SELECT id FROM chat_rooms WHERE type = 'OM' ORDER BY _id"

	openChatMemberQuery = "SELECT link_id, user_id, type, nickname, profile_image_url, full_profile_image_url, original_profile_image_url, link_member_type, profile_link_id, privilege, report, enc FROM db2.open_chat_member WHERE involved_chat_id = ? ORDER BY _id"
	profileLinkQuery    = "SELECT profile_link_id FROM db2.open_chat_member WHERE involved_chat_id = ? AND user_id = ?"
	warehouseRoleQuery  = "SELECT host_id, staff FROM db1.warehouse_info WHERE chat_id = ?"
	userProfileQuery    = "SELECT id, nickname, profile_image_url, full_profile_image_url, original_profile_image_url FROM user.user WHERE id IN (%s)"

	openProfileFingerprintQuery = "SELECT COUNT(*) AS cnt, COALESCE(SUM((UNICODE(SUBSTR(nickname,1,1)) + UNICODE(SUBSTR(nickname,4,1))*7 + UNICODE(SUBSTR(nickname,8,1))*13 + LENGTH(nickname)*31 + LENGTH(COALESCE(NULLIF(original_profile_image_url,''), NULLIF(full_profile_image_url,''), profile_image_url, ''))*17 + UNICODE(SUBSTR(COALESCE(NULLIF(original_profile_image_url,''), NULLIF(full_profile_image_url,''), profile_image_url, ''), -6, 1))*23 + profile_type*3) * (_id % 997 + 1)), 0) AS sig FROM db2.open_chat_member WHERE involved_chat_id IS NOT NULL AND involved_chat_id != 0 AND type = 1000 AND link_member_type != 8"
	openProfileSnapshotQuery    = "SELECT involved_chat_id, user_id, link_id, nickname, COALESCE(NULLIF(original_profile_image_url,''), NULLIF(full_profile_image_url,''), profile_image_url) AS img, profile_type, profile_link_id, enc FROM db2.open_chat_member WHERE involved_chat_id IS NOT NULL AND involved_chat_id != 0 AND type = 1000 AND link_member_type != 8 ORDER BY _id LIMIT ? OFFSET ?"

	roomOpenLinkQuery = `SELECT l.id, l.user_id, l.name, l.description, l.url, l.image_url, l.type, l.member_limit,
		l.direct_chat_limit, l.active, l.expired, l.searchable, l.created_at, l.v
		FROM db2.open_link AS l JOIN chat_rooms AS r ON l.id = r.link_id
		WHERE r.id = ?`

	botUserQuery         = `SELECT user_id FROM chat_logs WHERE v LIKE '%"origin":"WRITE"%' ORDER BY _id DESC LIMIT 1`
	channelBotUserQuery  = `SELECT user_id FROM chat_logs WHERE chat_id = ? AND v LIKE '%"origin":"WRITE"%' ORDER BY id DESC LIMIT 1`
	neighborChatLogQuery = "SELECT id FROM chat_logs WHERE chat_id = ? AND _id %s (SELECT _id FROM chat_logs WHERE chat_id = ? AND id = ?) ORDER BY _id %s LIMIT 1 OFFSET ?"
	leaveKickQuery       = "SELECT message, v, user_id FROM chat_logs WHERE chat_id = ? AND type = 0 AND v LIKE '%DELMEM%' ORDER BY _id DESC LIMIT 6"

	openChatRoomOfUserQuery = "SELECT involved_chat_id FROM db2.open_chat_member WHERE user_id = ? AND involved_chat_id IS NOT NULL LIMIT 1"

	recentChatIDsQuery      = "SELECT id FROM chat_logs WHERE chat_id = ? ORDER BY id DESC LIMIT %d"
	chatIDsSinceQuery       = "SELECT id FROM chat_logs WHERE chat_id = ? AND id > ? ORDER BY id ASC LIMIT %d"
	threadChatIDsQuery      = "SELECT id FROM chat_logs WHERE chat_id = ? AND thread_id = ? ORDER BY id ASC"
	threadChatIDsByLogQuery = "SELECT id FROM chat_logs WHERE chat_id = ? AND thread_id = ? ORDER BY _id ASC"

	openProfileMembersQuery = "SELECT involved_chat_id, user_id FROM db2.open_chat_member WHERE involved_chat_id IS NOT NULL AND involved_chat_id != 0 AND type = 1000 AND link_member_type != 8"

	userProfileImagesQuery = "SELECT original_profile_image_url, full_profile_image_url, profile_image_url FROM user.user WHERE id = ?"
	openProfileImagesQuery = "SELECT o_profile_image_url, f_profile_image_url, profile_image_url FROM db2.open_profile WHERE user_id = ? AND COALESCE(o_profile_image_url, f_profile_image_url, profile_image_url) IS NOT NULL ORDER BY token DESC LIMIT 1"
)

func (c *Client) maxChatLogID(ctx context.Context) (int64, error) {
	rows, err := c.RawQuery(ctx, maxChatLogIDQuery)
	if err != nil || len(rows) == 0 {
		return 0, err
	}
	return toInt64(rows[0]["m"]), nil
}
