package arisa

import (
	"context"
	"fmt"
	"strings"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"sync"
	"time"

	arisav1 "github.com/mini-friedegg/mio/gen/arisa/v1"
)

const defaultOpenProfilePollInterval = 1 * time.Second

const (
	openProfilePageSize        = 100
	openProfileBurstLimit      = 5
	defaultOpenProfileCooldown = 3 * time.Second
)

type OpenProfileChangeContext struct {
	Channel *Channel
	Before  *User
	After   *User

	nameChanged    bool
	profileChanged bool
	ctx            context.Context
}

func (o *OpenProfileChangeContext) Context() context.Context {
	if o == nil || o.ctx == nil {
		return context.Background()
	}
	return o.ctx
}

func (o *OpenProfileChangeContext) IsNameChange() bool {
	return o != nil && o.nameChanged
}

func (o *OpenProfileChangeContext) IsProfileChange() bool {
	return o != nil && o.profileChanged
}

func (o *OpenProfileChangeContext) panicChannelID() int64 { return channelIDOf(o.Channel) }

type OpenProfileChangeHandler func(*OpenProfileChangeContext) error

type OpenProfileChangeFunc interface {
	~func(*OpenProfileChangeContext) | ~func(*OpenProfileChangeContext) error
}

type openProfileKey struct {
	chatID int64
	userID int64
}

type openProfileEntry struct {
	rawName     string
	rawImg      string
	name        string
	img         string
	profileType arisav1.ProfileType
	linkID      int64
	lastFired   time.Time
}

func (e openProfileEntry) toUser(chatID, userID int64) *User {
	return &User{
		ID:              userID,
		Name:            e.name,
		ProfileImageURL: e.img,
		profileType:     e.profileType,
		LinkID:          e.linkID,
		InvolvedChatIDs: []int64{chatID},
	}
}

func profileTypeFromDB(v int64) arisav1.ProfileType {
	switch v {
	case 16:
		return arisav1.ProfileType_PROFILE_TYPE_OPEN
	case 2, 4:
		return arisav1.ProfileType_PROFILE_TYPE_KAKAO
	case 1:
		return arisav1.ProfileType_PROFILE_TYPE_DEFAULT
	}
	return arisav1.ProfileType_PROFILE_TYPE_UNKNOWN
}

func bestUserImage(u *User) string {
	if u == nil {
		return ""
	}
	if u.OriginalProfileImageURL != "" {
		return u.OriginalProfileImageURL
	}
	if u.FullProfileImageURL != "" {
		return u.FullProfileImageURL
	}
	return u.ProfileImageURL
}

type OpenProfileOption func(*openProfileConfig)

type openProfileConfig struct {
	pollInterval time.Duration
	pollSet      bool
	cooldown     time.Duration
	cooldownSet  bool
	syncInterval time.Duration
	rooms        map[int64]struct{}
}

func WithOpenProfileCooldown(d time.Duration) OpenProfileOption {
	return func(cfg *openProfileConfig) {
		if d < 0 {
			d = 0
		}
		cfg.cooldown = d
		cfg.cooldownSet = true
	}
}

func (b *Bot) effectiveOpenProfileCooldown() time.Duration {
	cfg := b.openProfileSettings()
	if cfg.cooldownSet {
		return cfg.cooldown
	}
	return defaultOpenProfileCooldown
}

func WithOpenProfileRooms(channelIDs ...int64) OpenProfileOption {
	return func(cfg *openProfileConfig) {
		if len(channelIDs) == 0 {
			return
		}
		if cfg.rooms == nil {
			cfg.rooms = make(map[int64]struct{}, len(channelIDs))
		}
		for _, id := range channelIDs {
			if id != 0 {
				cfg.rooms[id] = struct{}{}
			}
		}
	}
}

func (b *Bot) allowsOpenProfileRoom(chatID int64) bool {
	rooms := b.openProfileSettings().rooms
	if len(rooms) == 0 {
		return true
	}
	_, ok := rooms[chatID]
	return ok
}

func (b *Bot) openProfileRoomFilterSQL() (string, []any) {
	rooms := b.openProfileSettings().rooms
	if len(rooms) == 0 {
		return "", nil
	}
	placeholders := make([]string, 0, len(rooms))
	args := make([]any, 0, len(rooms))
	for id := range rooms {
		placeholders = append(placeholders, "?")
		args = append(args, id)
	}
	return " AND involved_chat_id IN (" + strings.Join(placeholders, ",") + ")", args
}

func WithOpenProfileSyncInterval(d time.Duration) OpenProfileOption {
	return func(cfg *openProfileConfig) {
		if d < 0 {
			d = 0
		}
		cfg.syncInterval = d
	}
}

func WithOpenProfilePollRate(d time.Duration) OpenProfileOption {
	return func(cfg *openProfileConfig) {
		if d < 0 {
			d = 0
		}
		cfg.pollInterval = d
		cfg.pollSet = true
	}
}

func (b *Bot) openProfileSettings() openProfileConfig {
	if b == nil {
		return openProfileConfig{}
	}
	b.openProfileMu.RLock()
	cfg := b.openProfile
	b.openProfileMu.RUnlock()
	return cfg
}

func (b *Bot) applyOpenProfileOptions(opts []OpenProfileOption) {
	if b == nil || len(opts) == 0 {
		return
	}
	b.openProfileMu.Lock()
	cfg := b.openProfile
	cfg.rooms = cloneOpenProfileRooms(cfg.rooms)
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}
	b.openProfile = cfg
	b.openProfileMu.Unlock()
}

func cloneOpenProfileRooms(rooms map[int64]struct{}) map[int64]struct{} {
	if rooms == nil {
		return nil
	}
	out := make(map[int64]struct{}, len(rooms))
	for id := range rooms {
		out[id] = struct{}{}
	}
	return out
}

func (b *Bot) OnOpenProfileChange[T OpenProfileChangeFunc](handler T, opts ...OpenProfileOption) *Bot {
	if b == nil {
		return b
	}
	if h := adaptFeedEvent[OpenProfileChangeContext]("OnOpenProfileChange", handler); h != nil {
		b.applyOpenProfileOptions(opts)
		b.regMu.Lock()
		b.openProfileHandlers = append(b.openProfileHandlers, h)
		b.regMu.Unlock()
		b.gen.Add(1)
		b.triggerOpenProfileCheck()
	}
	return b
}

func (b *Bot) effectiveOpenProfilePollInterval() time.Duration {
	cfg := b.openProfileSettings()
	if cfg.pollSet {
		return cfg.pollInterval
	}
	return defaultOpenProfilePollInterval
}

func (b *Bot) triggerOpenProfileCheck() {
	if b == nil || b.profileCheckCh == nil {
		return
	}
	select {
	case b.profileCheckCh <- struct{}{}:
	default:
	}
}

func (b *Bot) observeMessageAuthor(ctx context.Context, ch *Channel, author *User) {
	if b == nil || ch == nil || author == nil || author.ID == 0 || !ch.IsOpenChat() {
		return
	}
	if !b.allowsOpenProfileRoom(ch.ID) {
		return
	}
	handlers := b.snapshot().openProfile
	if len(handlers) == 0 {
		return
	}

	key := openProfileKey{chatID: ch.ID, userID: author.ID}
	afterImg := bestUserImage(author)

	b.profileMu.Lock()
	if !b.profileInit || b.profiles == nil {
		b.profileMu.Unlock()
		return
	}
	before, ok := b.profiles[key]
	if !ok {
		b.profiles[key] = openProfileEntry{
			name:        author.Name,
			img:         afterImg,
			profileType: author.profileType,
			linkID:      author.LinkID,
		}
		b.profileMu.Unlock()
		return
	}

	nickChanged := author.Name != "" && before.name != "" && author.Name != before.name
	imgChanged := afterImg != "" && before.img != "" && afterImg != before.img
	if !nickChanged && !imgChanged {
		b.profileMu.Unlock()
		return
	}

	after := before
	if nickChanged {
		after.name = author.Name
	}
	if imgChanged {
		after.img = afterImg
	}
	if author.profileType != 0 {
		after.profileType = author.profileType
	}
	if author.LinkID != 0 {
		after.linkID = author.LinkID
	}
	now := time.Now()
	cd := b.effectiveOpenProfileCooldown()
	if cd > 0 && !before.lastFired.IsZero() && now.Sub(before.lastFired) < cd {
		b.profiles[key] = after
		b.profileMu.Unlock()
		return
	}
	after.lastFired = now
	b.profiles[key] = after
	b.profileMu.Unlock()

	ev := &OpenProfileChangeContext{
		Channel:        bindChannel(b.client, b, ch),
		Before:         before.toUser(ch.ID, author.ID),
		After:          after.toUser(ch.ID, author.ID),
		nameChanged:    nickChanged,
		profileChanged: imgChanged,
	}
	b.dispatchOpenProfileChange(ctx, handlers, ev)
}

func (b *Bot) fetchOpenProfileFingerprint(ctx context.Context) (string, bool) {
	roomClause, roomArgs := b.openProfileRoomFilterSQL()
	query := openProfileFingerprintQuery
	if roomClause != "" {
		query += roomClause
	}
	rows, err := b.client.rawQuery(ctx, query, 1, roomArgs...)
	if err != nil || len(rows) == 0 {
		return "", false
	}
	cntVal, hasCnt := rows[0]["cnt"]
	sigVal, hasSig := rows[0]["sig"]
	if !hasCnt || !hasSig {
		return "", false
	}
	return fmt.Sprintf("%v:%v", cntVal, sigVal), true
}

type liveOpenProfileRow struct {
	chatID      int64
	userID      int64
	name        string
	img         string
	profileType arisav1.ProfileType
	linkID      int64
}

func (b *Bot) fetchLiveOpenProfiles(ctx context.Context) ([]liveOpenProfileRow, bool, error) {
	if b.client == nil || b.client.tr.rpc == nil {
		return nil, false, nil
	}
	roomClause, roomArgs := b.openProfileRoomFilterSQL()
	q := openProfileMembersQuery
	if roomClause != "" {
		q += roomClause
	}
	q += " ORDER BY _id LIMIT ? OFFSET ?"
	var memberRows []map[string]any
	for offset := 0; ; offset += openProfilePageSize {
		args := make([]any, 0, len(roomArgs)+2)
		args = append(args, roomArgs...)
		args = append(args, openProfilePageSize, offset)
		batch, err := b.client.rawQuery(ctx, q, openProfilePageSize, args...)
		if err != nil {
			return nil, false, err
		}
		memberRows = append(memberRows, batch...)
		if len(batch) < openProfilePageSize {
			break
		}
	}

	byChat := make(map[int64][]int64)
	var chatOrder []int64
	for _, r := range memberRows {
		cid := rowInt64(r, "involved_chat_id")
		uid := rowInt64(r, "user_id")
		if cid == 0 || uid == 0 {
			continue
		}
		if _, exists := byChat[cid]; !exists {
			chatOrder = append(chatOrder, cid)
		}
		byChat[cid] = append(byChat[cid], uid)
	}

	out := make([]liveOpenProfileRow, 0, len(memberRows))
	for _, cid := range chatOrder {
		uids := byChat[cid]
		const chunk = 100
		for i := 0; i < len(uids); i += chunk {
			end := i + chunk
			if end > len(uids) {
				end = len(uids)
			}
			cctx, cancel := withTimeout(ctx, b.client.tr.cfg.callTimeout)
			res, err := b.client.tr.rpc.GetUsers(cctx, &arisav1.GetUsersRequest{
				ChannelId: cid,
				UserIds:   uids[i:end],
			})
			cancel()
			if err != nil {
				if st, ok := status.FromError(err); ok && st.Code() == codes.Unimplemented {
					return nil, false, nil
				}
				return nil, false, err
			}
			for _, m := range res.GetMembers() {
				if m == nil || m.GetId() == 0 {
					continue
				}
				oc := m.GetOpenChannel()
				if oc != nil && oc.GetLinkMemberType() == arisav1.LinkMemberType_LINK_MEMBER_TYPE_BOT {
					continue
				}
				pt := arisav1.ProfileType_PROFILE_TYPE_UNKNOWN
				var linkID int64
				if oc != nil {
					pt = oc.GetProfileType()
					linkID = oc.GetProfileLinkId()
				}
				out = append(out, liveOpenProfileRow{
					chatID:      cid,
					userID:      m.GetId(),
					name:        m.GetNickname(),
					img:         m.GetProfileImageUrl(),
					profileType: pt,
					linkID:      linkID,
				})
			}
		}
	}
	return out, true, nil
}

func (b *Bot) checkOpenProfiles(ctx context.Context) error {
	if b == nil || b.client == nil || !b.client.ready() {
		return ErrNoClient
	}
	handlers := b.snapshot().openProfile
	if len(handlers) == 0 {
		return nil
	}

	if liveRows, usedLive, liveErr := b.fetchLiveOpenProfiles(ctx); liveErr != nil {
		return liveErr
	} else if usedLive {
		return b.processLiveOpenProfiles(ctx, handlers, liveRows)
	}

	fp, fpOK := b.fetchOpenProfileFingerprint(ctx)
	if fpOK {
		b.profileMu.Lock()
		same := b.profileInit && b.openProfileFP == fp
		b.profileMu.Unlock()
		if same {
			return nil
		}
	}

	rows, err := b.fetchOpenProfileRows(ctx)
	if err != nil {
		return err
	}

	var changes []*OpenProfileChangeContext

	b.profileMu.Lock()
	if !b.profileInit {
		if b.profiles == nil {
			b.profiles = make(map[openProfileKey]openProfileEntry, len(rows))
		}
		for _, row := range rows {
			chatID := rowInt64(row, "involved_chat_id")
			userID := rowInt64(row, "user_id")
			if chatID == 0 || userID == 0 {
				continue
			}
			enc := uint32(rowInt64(row, "enc"))
			rawName := rowString(row, "nickname")
			rawImg := rowString(row, "img")
			name, ok1 := b.openProfileField(ctx, rawName, enc)
			img, ok2 := b.openProfileField(ctx, rawImg, enc)
			if !ok1 || !ok2 {
				continue
			}
			b.profiles[openProfileKey{chatID: chatID, userID: userID}] = openProfileEntry{
				rawName:     rawName,
				rawImg:      rawImg,
				name:        name,
				img:         img,
				profileType: profileTypeFromDB(rowInt64(row, "profile_type")),
				linkID:      rowInt64(row, "profile_link_id"),
			}
		}
		b.profileInit = true
		if fpOK {
			b.openProfileFP = fp
		}
		b.profileMu.Unlock()
		return nil
	}

	for _, row := range rows {
		chatID := rowInt64(row, "involved_chat_id")
		userID := rowInt64(row, "user_id")
		if chatID == 0 || userID == 0 {
			continue
		}
		key := openProfileKey{chatID: chatID, userID: userID}
		rawName := rowString(row, "nickname")
		rawImg := rowString(row, "img")
		profileType := profileTypeFromDB(rowInt64(row, "profile_type"))
		linkID := rowInt64(row, "profile_link_id")
		roomLinkID := rowInt64(row, "link_id")
		before, ok := b.profiles[key]
		if ok && before.rawName == rawName && before.rawImg == rawImg {
			if before.profileType != profileType || before.linkID != linkID {
				before.profileType = profileType
				before.linkID = linkID
				b.profiles[key] = before
			}
			continue
		}
		enc := uint32(rowInt64(row, "enc"))
		after := openProfileEntry{
			rawName:     rawName,
			rawImg:      rawImg,
			name:        before.name,
			img:         before.img,
			profileType: profileType,
			linkID:      linkID,
		}
		if !ok || before.rawName != rawName {
			name, decOK := b.openProfileField(ctx, rawName, enc)
			if !decOK {
				continue
			}
			after.name = name
		}
		if !ok || before.rawImg != rawImg {
			img, decOK := b.openProfileField(ctx, rawImg, enc)
			if !decOK {
				continue
			}
			after.img = img
		}
		if !ok {
			b.profiles[key] = after
			continue
		}
		nickChanged := before.name != after.name
		imgChanged := before.img != after.img
		if !nickChanged && !imgChanged {
			b.profiles[key] = after
			continue
		}
		now := time.Now()
		cd := b.effectiveOpenProfileCooldown()
		if cd > 0 && !before.lastFired.IsZero() && now.Sub(before.lastFired) < cd {
			after.lastFired = before.lastFired
			b.profiles[key] = after
			continue
		}
		after.lastFired = now
		b.profiles[key] = after
		ch := bindChannel(b.client, b, &Channel{ID: chatID, Type: "OM", LinkID: roomLinkID})
		changes = append(changes, &OpenProfileChangeContext{
			Channel:        ch,
			Before:         before.toUser(chatID, userID),
			After:          after.toUser(chatID, userID),
			nameChanged:    nickChanged,
			profileChanged: imgChanged,
		})
	}
	if fpOK {
		b.openProfileFP = fp
	}
	b.profileMu.Unlock()

	if len(changes) > openProfileBurstLimit {
		b.logf("[go-arisa] open profile burst (%d changes > %d): baseline updated without dispatch", len(changes), openProfileBurstLimit)
		return nil
	}

	for _, ev := range changes {
		b.dispatchOpenProfileChange(ctx, handlers, ev)
	}
	return nil
}

func (b *Bot) fetchOpenProfileRows(ctx context.Context) ([]map[string]any, error) {
	roomClause, roomArgs := b.openProfileRoomFilterSQL()
	query := openProfileSnapshotQuery
	if roomClause != "" {
		query = strings.Replace(openProfileSnapshotQuery, " ORDER BY _id", roomClause+" ORDER BY _id", 1)
	}
	var all []map[string]any
	for offset := 0; ; offset += openProfilePageSize {
		args := make([]any, 0, len(roomArgs)+2)
		args = append(args, roomArgs...)
		args = append(args, openProfilePageSize, offset)
		batch, err := b.client.rawQuery(ctx, query, openProfilePageSize, args...)
		if err != nil {
			return nil, err
		}
		all = append(all, batch...)
		if len(batch) < openProfilePageSize {
			return all, nil
		}
	}
}

func (b *Bot) openProfileField(ctx context.Context, val string, enc uint32) (string, bool) {
	if val == "" || enc == 0 {
		return val, true
	}
	plain, err := b.client.Decrypt(ctx, val, enc)
	if err != nil {
		return "", false
	}
	return plain, true
}

func (b *Bot) dispatchOpenProfileChange(ctx context.Context, handlers []OpenProfileChangeHandler, ev *OpenProfileChangeContext) {
	if ev == nil || len(handlers) == 0 {
		return
	}
	hctx, cancel := context.WithTimeout(orBackground(ctx), b.handlerDeadline())
	defer cancel()
	ev.ctx = hctx
	b.fillOpenProfileChannelLink(hctx, ev.Channel)

	for _, h := range handlers {
		if err := callFeedHandler(b, "OnOpenProfileChange", h, ev); err != nil {
			b.reportError("OnOpenProfileChange handler", err, nil, channelIDOf(ev.Channel))
		}
	}
}

func (b *Bot) fillOpenProfileChannelLink(ctx context.Context, ch *Channel) {
	if b == nil || b.client == nil || ch == nil || ch.LinkID != 0 {
		return
	}
	b.client.fillLinkID(ctx, ch)
}

func (b *Bot) startOpenProfileWatcher(ctx context.Context) func() {
	if b == nil {
		return func() {}
	}

	wctx, cancel := context.WithCancel(ctx)
	var wg sync.WaitGroup

	if err := b.checkOpenProfiles(wctx); err != nil && wctx.Err() == nil {
		b.reportError("open_profile_change", err, nil, 0)
	}

	wg.Add(2)
	go func() {
		defer wg.Done()
		for {
			select {
			case <-wctx.Done():
				return
			case <-tickAfter(b.openProfileSettings().syncInterval):
			}
			if len(b.snapshot().openProfile) == 0 {
				continue
			}
			if err := b.syncOpenProfileRooms(wctx); err != nil && wctx.Err() == nil {
				b.reportError("open_profile_change", err, nil, 0)
			}
		}
	}()
	go func() {
		defer wg.Done()
		for {
			select {
			case <-wctx.Done():
				return
			case <-tickAfter(b.effectiveOpenProfilePollInterval()):
			case <-b.profileCheckCh:
			}
			if len(b.snapshot().openProfile) == 0 {
				continue
			}
			if err := b.checkOpenProfiles(wctx); err != nil && wctx.Err() == nil {
				b.reportError("open_profile_change", err, nil, 0)
			}
		}
	}()

	return func() {
		cancel()
		wg.Wait()
	}
}

func tickAfter(d time.Duration) <-chan time.Time {
	if d <= 0 {
		return nil
	}
	return time.After(d)
}

func (b *Bot) syncOpenProfileRooms(ctx context.Context) error {
	rows, err := b.client.RawQuery(ctx, openChatRoomIDsQuery)
	if err != nil {
		return err
	}
	chatIDs := make([]int64, 0, len(rows))
	for _, row := range rows {
		chatID := rowInt64(row, "id")
		if chatID != 0 && b.allowsOpenProfileRoom(chatID) {
			chatIDs = append(chatIDs, chatID)
		}
	}
	if len(chatIDs) == 0 {
		return nil
	}
	idx := b.openProfileSyncCursor % len(chatIDs)
	b.openProfileSyncCursor++
	chatID := chatIDs[idx]
	ch := bindChannel(b.client, b, &Channel{ID: chatID, Type: "OM"})
	if err := ch.Enter(ctx); err != nil && ctx.Err() == nil {
		b.reportError("open_profile_change", err, nil, chatID)
	}
	return nil
}

func (b *Bot) processLiveOpenProfiles(ctx context.Context, handlers []OpenProfileChangeHandler, liveRows []liveOpenProfileRow) error {
	var changes []*OpenProfileChangeContext
	now := time.Now()
	cd := b.effectiveOpenProfileCooldown()

	b.profileMu.Lock()
	if !b.profileInit {
		if b.profiles == nil {
			b.profiles = make(map[openProfileKey]openProfileEntry, len(liveRows))
		}
		for _, r := range liveRows {
			b.profiles[openProfileKey{chatID: r.chatID, userID: r.userID}] = openProfileEntry{
				name:        r.name,
				img:         r.img,
				profileType: r.profileType,
				linkID:      r.linkID,
			}
		}
		b.profileInit = true
		b.profileMu.Unlock()
		return nil
	}

	for _, r := range liveRows {
		key := openProfileKey{chatID: r.chatID, userID: r.userID}
		before, ok := b.profiles[key]
		if !ok {
			b.profiles[key] = openProfileEntry{
				name:        r.name,
				img:         r.img,
				profileType: r.profileType,
				linkID:      r.linkID,
			}
			continue
		}
		nickChanged := r.name != before.name
		imgChanged := r.img != before.img
		if !nickChanged && !imgChanged {
			if before.profileType != r.profileType || before.linkID != r.linkID {
				before.profileType = r.profileType
				before.linkID = r.linkID
				b.profiles[key] = before
			}
			continue
		}
		after := openProfileEntry{
			name:        r.name,
			img:         r.img,
			profileType: r.profileType,
			linkID:      r.linkID,
			lastFired:   now,
		}
		if cd > 0 && !before.lastFired.IsZero() && now.Sub(before.lastFired) < cd {
			after.lastFired = before.lastFired
			b.profiles[key] = after
			continue
		}
		b.profiles[key] = after
		ch := bindChannel(b.client, b, &Channel{ID: r.chatID, Type: "OM"})
		changes = append(changes, &OpenProfileChangeContext{
			Channel:        ch,
			Before:         before.toUser(r.chatID, r.userID),
			After:          after.toUser(r.chatID, r.userID),
			nameChanged:    nickChanged,
			profileChanged: imgChanged,
		})
	}
	b.profileMu.Unlock()

	if len(changes) > openProfileBurstLimit {
		b.logf("[go-arisa] open profile burst (%d changes > %d): baseline updated without dispatch", len(changes), openProfileBurstLimit)
		return nil
	}
	for _, ev := range changes {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		b.dispatchOpenProfileChange(ctx, handlers, ev)
	}
	return nil
}
