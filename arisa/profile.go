package arisa

import "context"

func (c *Client) profileImageURL(ctx context.Context, userID int64) (string, error) {
	return c.profileImageURLInChannel(ctx, 0, userID)
}

func (c *Client) profileImageURLInChannel(ctx context.Context, channelID, userID int64) (string, error) {
	if userID == 0 {
		return "", nil
	}
	if channelID != 0 {
		if u, err := c.GetUser(ctx, channelID, userID); err == nil && u != nil {
			if url := firstNonEmptyProfileURL(u); url != "" {
				return url, nil
			}
		}
	}
	if u, err := c.GetUser(ctx, 0, userID); err == nil && u != nil {
		if url := firstNonEmptyProfileURL(u); url != "" {
			return url, nil
		}
	}
	url, err := c.profileImageFromTable(ctx, userID, userProfileImagesQuery,
		"original_profile_image_url", "full_profile_image_url", "profile_image_url",
	)
	if err != nil {
		return "", err
	}
	if url != "" {
		return url, nil
	}
	url, err = c.profileImageFromTable(ctx, userID, openProfileImagesQuery,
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
		return firstNonEmptyProfileURL(u), nil
	}
	return "", nil
}

func firstNonEmptyProfileURL(u *User) string {
	if u == nil {
		return ""
	}
	for _, s := range []string{u.OriginalProfileImageURL, u.FullProfileImageURL, u.ProfileImageURL} {
		if s != "" {
			return s
		}
	}
	return ""
}

func (c *ChatContext) GetProfileImageURL() (string, error) {
	if c == nil {
		return "", ErrNilChat
	}
	ctx := c.Context()
	target := c.User
	if c.IsReply() {
		if src, err := c.GetSource(); err == nil && src != nil && src.User != nil && src.User.ID != 0 {
			target = src.User
		}
	}
	if target == nil || target.ID == 0 {
		return "", nil
	}
	if url := firstNonEmptyProfileURL(target); url != "" {
		return url, nil
	}
	if c.client == nil {
		return "", nil
	}
	return c.client.profileImageURLInChannel(ctx, c.ChannelID(), target.ID)
}

func (c *Client) profileImageFromTable(ctx context.Context, userID int64, query string, keys ...string) (string, error) {
	queryCtx, cancel := c.callCtx(ctx, c.tr.cfg.callTimeout)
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
	queryCtx, cancel := c.callCtx(ctx, c.tr.cfg.callTimeout)
	defer cancel()
	rows, err := c.RawQuery(queryCtx, openChatRoomOfUserQuery, userID)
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
