package arisa

import "testing"

func TestIsMention(t *testing.T) {
	cases := []struct {
		name       string
		attachment Attachment
		want       bool
	}{
		{"attachment 없음", nil, false},
		{"빈 attachment", Attachment{}, false},
		{"멘션 아닌 첨부", Attachment{"emoticon": map[string]any{"name": "x"}}, false},
		{"mentions 하나", Attachment{"mentions": []any{
			map[string]any{"user_id": "436552423", "at": []any{1}, "len": "2"},
		}}, true},
		{"mentions 숫자 user_id", Attachment{"mentions": []any{
			map[string]any{"user_id": JSONNumber("436552423")},
		}}, true},
		{"mentions 빈 배열", Attachment{"mentions": []any{}}, false},
		{"mentions user_id 0", Attachment{"mentions": []any{
			map[string]any{"user_id": "0"},
		}}, false},
		{"all_mention true", Attachment{"all_mention": true}, true},
		{"all_mention false", Attachment{"all_mention": false}, false},
		{"allMention 문자열", Attachment{"allMention": "true"}, true},
		{"all_mention 숫자 1", Attachment{"all_mention": JSONNumber("1")}, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			chat := &ChatContext{Raw: &MessageEvent{Attachment: tc.attachment}}
			if got := chat.IsMention(); got != tc.want {
				t.Fatalf("IsMention() = %t, want %t", got, tc.want)
			}
		})
	}

	if (&ChatContext{}).IsMention() {
		t.Fatal("Raw가 없으면 false여야 합니다")
	}
	var nilChat *ChatContext
	if nilChat.IsMention() {
		t.Fatal("nil ChatContext는 false여야 합니다")
	}
}

func TestGetMentions(t *testing.T) {
	chat := &ChatContext{Raw: &MessageEvent{Attachment: Attachment{"mentions": []any{
		map[string]any{"user_id": "111"},
		map[string]any{"user_id": JSONNumber("222")},
		map[string]any{"user_id": "111"},
		map[string]any{"user_id": "0"},
	}}}}

	users, err := chat.GetMentions()
	if err != nil {
		t.Fatal(err)
	}
	if len(users) != 2 {
		t.Fatalf("GetMentions() = %d명, want 2", len(users))
	}
	if users[0].ID != 111 || users[1].ID != 222 {
		t.Fatalf("GetMentions() ids = %d, %d", users[0].ID, users[1].ID)
	}

	empty := &ChatContext{Raw: &MessageEvent{Attachment: Attachment{"all_mention": true}}}
	if users, err := empty.GetMentions(); err != nil || users != nil {
		t.Fatalf("전체 멘션만 있으면 nil이어야 합니다: %v, %v", users, err)
	}

	var nilChat *ChatContext
	if users, err := nilChat.GetMentions(); err != nil || users != nil {
		t.Fatalf("nil ChatContext는 nil이어야 합니다: %v, %v", users, err)
	}
}
