package arisa

import "context"

func (c *Client) profileImageURL(ctx context.Context, userID int64) (string, error) {
	if userID == 0 {
		return "", nil
	}
	if u, err := c.GetUser(ctx, 0, userID); err == nil && u != nil && u.ProfileImageURL != "" {
		return u.ProfileImageURL, nil
	}
	url, err := c.profileImageFromTable(ctx, userID,
		"SELECT original_profile_image_url, full_profile_image_url, profile_image_url FROM user.user WHERE id = ?",
		"original_profile_image_url", "full_profile_image_url", "profile_image_url",
	)
	if err != nil {
		return "", err
	}
	if url != "" {
		return url, nil
	}
	url, err = c.profileImageFromTable(ctx, userID,
		"SELECT o_profile_image_url, f_profile_image_url, profile_image_url FROM db2.open_profile WHERE user_id = ? AND COALESCE(o_profile_image_url, f_profile_image_url, profile_image_url) IS NOT NULL ORDER BY token DESC LIMIT 1",
		"o_profile_image_url", "f_profile_image_url", "profile_image_url",
	)
	if err != nil {
		return "", err
	}
	if url != "" {
		return url, nil
	}
	roomID, err := c.openChatRoomID(ctx, userID)
	if err != nil {
		return "", err
	}
	if roomID == 0 {
		return "", nil
	}
	if u, err := c.GetUser(ctx, roomID, userID); err == nil && u != nil {
		return u.ProfileImageURL, nil
	}
	return "", nil
}

func (c *ChatContext) GetProfileImageURL() (string, error) {
	return c.GetProfileImageURLContext(nil)
}

func (c *ChatContext) GetProfileImageURLContext(ctx context.Context) (string, error) {
	target := c.User
	if c.IsReply() {
		if src, err := c.GetSourceContext(ctx); err == nil && src != nil && src.User != nil && src.User.ID != 0 {
			target = src.User
		}
	}
	if target == nil || target.ID == 0 {
		return "", nil
	}
	if c.client == nil {
		return target.ProfileImageURL, nil
	}
	if ctx == nil {
		ctx = c.Context()
	}
	return c.client.profileImageURL(ctx, target.ID)
}

func (c *Client) profileImageFromTable(ctx context.Context, userID int64, query string, keys ...string) (string, error) {
	queryCtx, cancel := c.callCtx(ctx, c.cfg.callTimeout)
	defer cancel()
	rows, err := c.RawQuery(queryCtx, query, userID)
	if err != nil {
		return "", err
	}
	for _, row := range rows {
		for _, key := range keys {
			if url := rowString(row, key); url != "" {
				return url, nil
			}
		}
	}
	return "", nil
}

func (c *Client) openChatRoomID(ctx context.Context, userID int64) (int64, error) {
	queryCtx, cancel := c.callCtx(ctx, c.cfg.callTimeout)
	defer cancel()
	rows, err := c.RawQuery(queryCtx,
		"SELECT involved_chat_id FROM db2.open_chat_member WHERE user_id = ? AND involved_chat_id IS NOT NULL LIMIT 1",
		userID,
	)
	if err != nil {
		return 0, err
	}
	for _, row := range rows {
		if id := rowInt64(row, "involved_chat_id"); id != 0 {
			return id, nil
		}
	}
	return 0, nil
}
