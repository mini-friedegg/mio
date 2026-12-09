package arisa

import (
	"context"
	"encoding/binary"
	"strconv"
	"strings"
)

const featureDataStorePath = "/data/data/com.kakao.talk/files/datastore/Feature_DataStore.pref.preferences_pb"

const (
	protoWireVarint  = 0
	protoWireFixed64 = 1
	protoWireBytes   = 2
	protoWireFixed32 = 5
)

func (b *Bot) FavoriteChannels(ctx context.Context) ([]*Channel, error) {
	return b.channelsFromPreference(ctx, "favorite_items")
}

func (b *Bot) PinnedChannels(ctx context.Context) ([]*Channel, error) {
	return b.channelsFromPreference(ctx, "pinned_chatrooms")
}

func (b *Bot) NotificationKeywords(ctx context.Context) ([]string, error) {
	value, err := b.featurePreference(ctx, "notificationKeyword")
	if err != nil {
		return nil, err
	}
	return splitKeywords(value), nil
}

func (b *Bot) channelsFromPreference(ctx context.Context, key string) ([]*Channel, error) {
	value, err := b.featurePreference(ctx, key)
	if err != nil {
		return nil, err
	}
	ids := channelIDsFromPreference(value)
	if len(ids) == 0 {
		return []*Channel{}, nil
	}
	channels, err := b.client.channelsByIDs(ctx, ids)
	if err != nil {
		return nil, err
	}
	if len(channels) == 0 {
		return []*Channel{}, nil
	}
	for _, ch := range channels {
		ch.bot = b
	}
	return channels, nil
}

func (b *Bot) featurePreference(ctx context.Context, key string) (string, error) {
	if b == nil || b.client == nil {
		return "", ErrNoClient
	}
	ctx, cancel := withTimeout(orBackground(ctx), adbTimeout)
	defer cancel()
	path, serial, err := adbTarget(ctx)
	if err != nil {
		return "", err
	}
	output, err := adbCommand(ctx, path, serial, "exec-out", "cat", featureDataStorePath)
	if err != nil {
		return "", err
	}
	return preferenceValue(output, key), nil
}

func channelIDsFromPreference(value string) []int64 {
	var ids []int64
	for _, token := range strings.Split(value, ",") {
		token = strings.TrimSpace(token)
		if i := strings.LastIndexByte(token, '_'); i >= 0 {
			token = token[i+1:]
		}
		if id, err := strconv.ParseInt(token, 10, 64); err == nil && id > 0 {
			ids = appendUniqueID(ids, id)
		}
	}
	return ids
}

func splitKeywords(value string) []string {
	keywords := make([]string, 0, strings.Count(value, ",")+1)
	for _, keyword := range strings.Split(value, ",") {
		if keyword = strings.TrimSpace(keyword); keyword != "" {
			keywords = append(keywords, keyword)
		}
	}
	return keywords
}

type protoField struct {
	num   int
	wire  int
	bytes []byte
}

func nextProtoField(data []byte) (protoField, int, bool) {
	key, size := binary.Uvarint(data)
	if size <= 0 {
		return protoField{}, 0, false
	}
	f := protoField{num: int(key >> 3), wire: int(key & 7)}
	rest := data[size:]
	switch f.wire {
	case protoWireVarint:
		n := varintSize(rest)
		if n <= 0 {
			return protoField{}, 0, false
		}
		size += n
	case protoWireFixed64:
		if len(rest) < 8 {
			return protoField{}, 0, false
		}
		size += 8
	case protoWireBytes:
		length, n := binary.Uvarint(rest)
		if n <= 0 || length > uint64(len(rest)-n) {
			return protoField{}, 0, false
		}
		f.bytes, size = rest[n:n+int(length)], size+n+int(length)
	case protoWireFixed32:
		if len(rest) < 4 {
			return protoField{}, 0, false
		}
		size += 4
	default:
		return protoField{}, 0, false
	}
	if f.num <= 0 {
		return protoField{}, 0, false
	}
	return f, size, true
}

func varintSize(data []byte) int {
	for i, b := range data {
		if b < 0x80 {
			return i + 1
		}
		if i == 9 {
			return -1
		}
	}
	return 0
}

func preferenceValue(data []byte, key string) string {
	for len(data) > 0 {
		entry, size, ok := nextProtoField(data)
		if !ok {
			return ""
		}
		data = data[size:]
		if entry.num != 1 || entry.wire != protoWireBytes {
			continue
		}
		if value, ok := preferenceValueOf(entry.bytes, key); ok {
			return value
		}
	}
	return ""
}

func preferenceValueOf(data []byte, key string) (string, bool) {
	matched := false
	for len(data) > 0 {
		f, size, ok := nextProtoField(data)
		if !ok {
			return "", false
		}
		data = data[size:]
		if f.wire != protoWireBytes {
			continue
		}
		switch f.num {
		case 1:
			matched = equalString(f.bytes, key)
		case 2:
			if !matched {
				return "", false
			}
			return preferenceString(f.bytes)
		}
	}
	return "", false
}

func preferenceString(data []byte) (string, bool) {
	for len(data) > 0 {
		f, size, ok := nextProtoField(data)
		if !ok {
			return "", false
		}
		data = data[size:]
		if f.num != 5 {
			continue
		}
		if f.wire != protoWireBytes {
			return "", false
		}
		return string(f.bytes), true
	}
	return "", false
}

func equalString(b []byte, s string) bool {
	if len(b) != len(s) {
		return false
	}
	for i, c := range b {
		if c != s[i] {
			return false
		}
	}
	return true
}
