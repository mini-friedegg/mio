# Mio

arisa2 위에서 도는 Go 카카오톡 봇 프레임워크

문서: https://mini-friedegg.github.io/mio/

현재 버전: v1.0.2

## 설치

```sh
go get github.com/mini-friedegg/mio
```

Go 1.27 이상과 실행 중인 arisa2(기본 `127.0.0.1:3005`)가 필요합니다. 방 지정 인자는 Go 1.27 제네릭 메서드라 `type Target interface{ ~int | ~int32 | ~int64 | ~string }` 제약을 쓰고, 핸들러 등록은 `ChatFunc`·`FeedFunc`·이벤트별 제약을 씁니다. JSON은 `encoding/json/v2`를 쓰므로 빌드할 때 `GOEXPERIMENT=jsonv2`를 켭니다.

```sh
GOEXPERIMENT=jsonv2 go build ./...
```

## 예제

```go
package main

import (
	"context"
	"log"
	"os/signal"
	"syscall"

	"github.com/mini-friedegg/mio"
)

func main() {
	bot, err := mio.Create("127.0.0.1:3005")
	if err != nil {
		log.Fatal(err)
	}
	defer bot.Close()

	bot.OnChat(func(c *mio.ChatContext) {
		if c.Message == "!안녕" {
			c.Channel.Reply(c.Context(), "안녕하세요 "+c.User.Name+"님")
		}
	})

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	if err := bot.Start(ctx); err != nil {
		log.Fatal(err)
	}
}
```

## 컨텍스트와 옵션

v0.1.27부터 조회·전송 메서드는 Go 표준대로 `context.Context`를 첫 번째 인자로 받습니다(`WithContext` 옵션은 없앴습니다). `nil`을 넘겨도 `context.Background()`로 처리합니다. `ChatContext`는 핸들러에 전달되는 요청 스코프 객체라서 안에서 `c.Context()`를 쓰고, 다른 `ctx`를 쓰려면 `net/http`의 `Request.WithContext`처럼 `c.WithContext(ctx)`로 `ctx`만 바꾼 복사본을 만듭니다. 옵션이 필요 없는 조회는 옵션을 받지 않습니다 — `GetSource()`, `GetMentions()`, `GetProfileImageURL()`, `GetThreadChats(ctx, threadID)`.

```go
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()

bot.Channel(465883954619222).Reply(ctx, "안녕")
ch.Reply(ctx, "이 방에")
ch.Reply(ctx, "이 방에", mio.WithThread(threadID))
ch.MarkAsRead(ctx)
ch.GetRecentChats(ctx, mio.WithCount(10))
```

| 옵션 | 받는 곳 | 설명 |
| --- | --- | --- |
| `WithThread(threadID)` | `CallOption`·`SendOption` | 스레드 ID (0이면 스레드 없이) |
| `WithTarget(방)` | `SendOption` | 받는 방을 이름·ID로 바꿈 |
| `WithMessageID(id)` | `CallOption` | 읽음·안 읽음 기준 메시지 |
| `WithCount(n)` | `CallOption` | 가져올 개수 (`GetRecentChats`·`GetPrevChat`·`GetNextChat`) |
| `WithLimit(n)` | `CallOption` | `GetChatLog` 개수 |

## API

### Bot

- `OnChat`, `OnFeed`, `OnDelete`, `OnJoin`, `OnLeave`, `OnKick`, `OnInvite`, `OnRevised`, `OnError`, `OnPanic`, `OnOpenProfileChange(handler, 옵션...)` — 핸들러 등록. 시그니처가 이벤트와 맞지 않으면 컴파일 오류입니다.
- `Command(트리거, handler, 옵션...)`, `Use(미들웨어)`
- `Start(ctx)` / `Close()` / `CloseContext(ctx)` / `Wait()` — 수신 시작과 종료(`Close`는 실행 중 핸들러를 기다림)
- `GetChannel(ctx, 이름·ID) (*Channel, error)`, `GetChannels(ctx, 이름·ID)`, `GetAllChannels(ctx)` — 조회로 방을 찾아 `*Channel`을 얻습니다
- `Channel(id int64) *Channel` — 방 ID로 바로 전송 핸들을 얻습니다. `b`가 `nil`이거나 `id`가 0이면 `nil`이라서 `bot.Channel(id).Reply(...)`가 패닉 없이 `ErrNilChannel`을 돌려줍니다. 보내는 메서드는 이 `*Channel`의 `Reply*`·`ReplyMedia*`·`ReplyMarkdown`·`ReplyLocation`·`ReplyMiniEmoji`·`ReplyProfile`·`ReplyContact` 한 벌뿐입니다
- `Client()`, `GetAot(ctx)`, `Commands()`, `KakaoLink(appKey, origin)`
- 옵션: `WithPrefix`, `WithIgnoreMine`, `WithReconnectDelay`, `WithHandlerTimeout`, `WithMaxConcurrent`, `WithPerRoomOrder`, `WithMaxRoomQueue`, `WithDrainTimeout`, `WithADBSerial(serial)`, `WithClientOptions`

### 핸들러

핸들러 등록 메서드는 Go 1.27 제네릭 메서드라 아래 제약을 만족하는 함수만 컴파일됩니다. 시그니처가 다르면 컴파일 오류입니다.

- `ChatFunc` — `func(*ChatContext)`, `func(*ChatContext) error`, `func(*ChatContext, *Channel)`, `func(*ChatContext, *Channel) error`
- `FeedFunc` — `func(*FeedEvent)`, `func(*FeedEvent) error`
- `DeleteFunc`·`JoinFunc`·`LeaveFunc`·`KickFunc`·`InviteFunc`·`RevisedFunc` — `func(*DeleteContext)`와 `func(*DeleteContext) error` 식
- `PanicFunc` — `func(*PanicInfo)`, `func(*PanicInfo) error`
- `MiddlewareFunc` — `func(*ChatContext, Handler) error`

```go
bot.OnChat(func(c *mio.ChatContext, ch *mio.Channel) { ... })
bot.OnDelete(func(d *arisa.DeleteContext) error { return nil })
bot.Command("핑", func(c *mio.ChatContext) error { return c.Channel.Reply(c.Context(), "퐁") })
```

### ChatContext

- 필드: `ID`, `ThreadID`, `Channel`, `User`, `ProfileLinkID`, `Message`, `Text`, `Command`, `Param`, `Args`, `Attachment`, `Raw`
- 컨텍스트: `Context()` — 핸들러에 전달된 `context.Context`(없으면 `context.Background()`), `WithContext(ctx)` — `ctx`만 바꾼 복사본
- 응답: 없습니다. 보내는 쪽은 `Channel.Reply*` 한 벌이고, 다른 방은 `bot.Channel(id)`·`bot.GetChannel(ctx, 방)`·`WithTarget(방)`으로 얻은 `*Channel`에 보냅니다
- 조회: `GetSource()`, `GetPrevChat(옵션...)`, `GetNextChat(옵션...)`, `GetThreadChats(옵션...)`, `GetReadMembers(옵션...)`, `GetUnreadMembers(옵션...)`, `GetMentions()`, `GetProfileImageURL()`
- 판별: `IsNormal`, `IsPhoto`, `IsVideo`, `IsAudio`, `IsFile`, `IsReply`, `IsMultiPhoto`, `IsEmoticon`, `IsMention`

`Text`는 받은 본문이고, 카톡이 4,000자를 넘겨 `.txt`로 올린 LongText(`attachment.sd == true`)는 `adb`로 앱 캐시(`/data/media/0/Android/data/com.kakao.talk/contents/...`)를 읽어 전체 본문으로 채웁니다. `Message`는 잘린 미리보기 그대로입니다. 읽지 못하면 앞 3,999자 미리보기를 그대로 두고 로그만 남깁니다(`adb` 필요).

`ProfileLinkID`는 보낸 사람의 오픈채팅 프로필 링크 ID(`profile_link_id`)입니다. 프로토에 실려 오면 그 값을, 없으면 `open_chat_member`에서 1회 조회해 클라이언트별 캐시에 담고, 일반방이면 0입니다.

응답은 `c.Channel`(지금 방)이나 `bot.Channel(id)`(다른 방)으로 보내고, `ctx`는 `c.Context()`를 넘깁니다. 다른 스레드는 `WithThread`, 다른 방은 `WithTarget`으로 지정합니다.

```go
c.Channel.Reply(c.Context(), "이 방에")
c.Channel.Reply(c.Context(), "이 방에", mio.WithThread(threadID))
users, _ := c.GetMentions()
ctx := c.Context()
bot.Channel(465883954619222).Reply(ctx, "저 방에")
```

### Channel

- 전송: `Reply(ctx, 본문, 옵션...)`, `ReplyMarkdown(ctx, 본문, 옵션...)`, `ReplyRawMarkdown(ctx, 본문, richText, 옵션...)`, `ReplyMedia(ctx, 경로·URL, 미디어 옵션...)`, `ReplyMultiMedia(ctx, 경로·URL...)`, `ReplyMediaBase64(ctx, base64, 미디어 옵션...)`, `ReplyMultiMediaBase64(ctx, base64...)`, `ReplyImage(ctx, 경로·URL, 미디어 옵션...)`, `ReplyImageBytes(ctx, name, data)`, `ReplyAudio(ctx, 경로·URL, 미디어 옵션...)`, `ReplyAudioBytes(ctx, name, data)`, `ReplyFile(ctx, 경로·URL, 미디어 옵션...)`, `ReplyFileBytes(ctx, name, data)`, `ReplyLocation(ctx, 위치)`, `ReplyMiniEmoji(ctx, 본문, 임티...)`, `ReplyProfile(ctx, 프로필)`, `ReplyContact(ctx, 연락처)`, `SendKakaoLink(ctx, appKey, origin, templateID, args map[string]string, 옵션...)`
- `MarkAsRead(ctx)`, `Enter(ctx)`, `GetInfo(ctx)`, `GetMembers(ctx)`, `GetMemberIDs(ctx)`, `GetUser(ctx, id)`, `GetBot(ctx)`, `GetMessage(ctx, id)`, `GetRecentChats(ctx, 옵션...)`, `GetChatLog(ctx, sinceID, 옵션...)`, `GetThreadChats(ctx, threadID)`, `GetReadMembers(ctx, messageID)`, `GetUnreadMembers(ctx, messageID)`, `GetNotices(ctx)`, `GetPinnedNotices(ctx)`, `GetOpenLink(ctx)`
- 방 종류는 `IsDirectChat()`·`IsMultiChat()`·`IsOpenChat()`·`IsTeamChat()`·`IsGroupChat()`처럼 `ctx` 없이 필드로 판별합니다. 실제 팀채팅방의 `chat_rooms.type`도 `MultiChat`이라, `IsTeamChat()`은 `chat_rooms.meta`의 `type:15`(`{"warehouse":true,…}`)를 읽은 `Channel.IsWarehouse`까지 봅니다. `GetAllChannels`·`Channel.GetInfo`·`Client.GetChannel`·`Bot.GetChannel`이 이 값을 채우고(일반방은 `chat_rooms` meta를 1회 조회), `IsGroupChat()`은 팀채팅도 그룹방으로 봅니다.
- `Enter(ctx)`는 그 방을 카톡 앱으로 엽니다. `adb`로 `ENTER_CHAT_ROOM` 인텐트(`SplashActivity`, `chatRoomId`)를 보내고, `adb`가 없거나 인텐트가 실패하면 `arisa2`의 `EnterChannel`(구버전 경로)로 넘어갑니다.

### 멤버

`Channel.GetMembers(ctx)`는 방 종류에 맞는 멤버 전부를 `*Member` 슬라이스로 돌려줍니다. 오픈채팅은 `db2.open_chat_member`를 1번 조회하고, 닉네임과 프로필 사진 3종은 행의 `enc`로만 복호화하며(`user_id`를 넘기면 복호화가 실패합니다) 8개씩 병렬로 처리합니다. 일반방·팀채팅은 `chat_rooms.active_member_ids`와 `user.user`, 팀채팅 역할은 `warehouse_info`(`host_id`·`staff`)에서 읽습니다.

```go
members, err := ch.GetMembers(ctx)
for _, m := range members {
	log.Println(m.ID, m.Nickname, m.Type, m.LinkID, m.RoomLinkID, m.Active)
}

ids, err := ch.GetMemberIDs(ctx) // chat_rooms.active_member_ids만 읽는 가벼운 ID 슬라이스
log.Println(ch.LinkID)           // 오픈채팅방 링크 ID (일반방은 0)
```

- `Member` — `ID`(`open_chat_member.user_id` 또는 `active_member_ids`의 유저 ID), `Nickname`, `Type`(`host`·`moderator`·`member`·`bot`·`unknown`), `LinkMemberType`(오픈채팅 원본 `link_member_type`), `ProfileImageURL`, `FullProfileImageURL`, `OriginalProfileImageURL`, `LinkID`(오픈채팅의 오픈링크 프로필 ID, `profile_link_id`), `RoomLinkID`(방 링크 ID, `link_id`), `Privilege`, `Report`, `Active`(오픈채팅 `type`이 1000인지 — 나간 멤버는 `false`, 일반방·팀채팅은 `true`)
- `Channel.LinkID`는 오픈채팅방의 `link_id`입니다. `GetAllChannels`·`GetChannel`과 핸들러의 방에서 자동으로 채워지고, 오픈채팅인데 값이 비어 있으면 `chat_rooms.link_id`를 1회 조회해 클라이언트별 캐시(최대 4,096개)에 담습니다. 일반방은 0입니다.
- 오픈채팅인데 `open_chat_member`에 행이 없거나, 일반방·팀채팅의 `active_member_ids`가 비어 있으면 `nil, nil`입니다.

### 공지와 오픈링크

톡게시판 공지와 오픈채팅 링크 정보는 카톡이 로컬 DB에 이미 받아 둔 평문이라 복호화 없이 방 하나당 1쿼리로 읽습니다.

```go
notices, err := ch.GetNotices(ctx)      // 방의 최신 공지
pins, err := ch.GetPinnedNotices(ctx)   // 톡게시판 상단 고정글
link, err := ch.GetOpenLink(ctx)        // 오픈채팅 링크 정보 (오픈채팅이 아니면 nil)
```

- `GetNotices(ctx)` — `chat_rooms.moim_meta`의 `t:1` 항목입니다. 방마다 **최신 공지 1건**만 로컬에 남기 때문에 과거 공지는 서버(talkboard.kakao.com)에만 있습니다. 공지가 없으면 빈 슬라이스입니다.
- `GetPinnedNotices(ctx)` — `db2.talk_board_notices.pins`의 고정글 전부(현재 최대 3건)입니다. `Text`는 앱이 저장한 미리보기라 길면 약 200자에서 잘리고, 전문은 `GetNotices` 쪽이 온전합니다.
- `Notice` — `ChannelID`, `PostID`, `Type`, `Text`, `JSONText`, `OwnerID`, `SetterID`, `CreatedAt`, `IsNotice`, `Thumbnail`
- `PinnedNotice` — `ChannelID`, `PinID`, `Type`, `Text`(조각들을 줄바꿈으로 합친 값), `WebLink`(`talkboard.kakao.com/notice?chatId=…`)
- `GetOpenLink(ctx)` — `db2.open_link`를 `chat_rooms.link_id`로 조인해 1쿼리로 읽습니다. `OpenLink`는 `LinkID`, `OwnerID`, `Name`, `Description`, `Tags`, `URL`(입장 링크), `ImageURL`, `Type`, `MemberLimit`, `DirectLimit`, `Searchable`, `Active`, `Expired`, `CreatedAt`입니다.
- `Tags`는 `open_link.v`의 `meta.tags` 중 `t:2` 항목을 `#태그` 그대로 담습니다. `MemberLimit`·`DirectLimit`이 0이면 제한이 없습니다.
- 오픈채팅 **입장 비밀번호(참여 코드)는 로컬 DB 어디에도 없습니다** — `open_link` 18개 컬럼 전부 확인했습니다.

### Client

- `GetUser`, `GetUsers`, `GetChannel`, `GetAllChannels`, `GetMessage` — 모두 `ctx`가 첫 인자
- `RawQuery`, `Decrypt`, `GetCredential`, `GetAot` — 모두 `ctx`가 첫 인자

### 오류

주요 오류는 `arisa`와 루트 `mio` 양쪽에 센티널로 있고 `errors.Is`로 판별합니다.

```go
ch, err := bot.GetChannel(ctx, "내 채팅방")
switch {
case errors.Is(err, mio.ErrChannelNotFound):
	log.Println("그런 방이 없습니다")
case err != nil:
	log.Fatal(err)
}
_ = ch
```

- `ErrNoClient` — 클라이언트가 없거나 연결되지 않음
- `ErrNilChannel`, `ErrNilChat` — nil 리시버
- `ErrChannelNoClient` — 방이 클라이언트에 묶이지 않음
- `ErrInvalidChannelID` — 방 ID가 0
- `ErrEmptyTarget` — 방 이름이 비어 있음
- `ErrNoMedia` — `ReplyMultiMedia`·`ReplyMultiMediaBase64`에 넘긴 값이 없음
- `ErrChannelNotFound` — 그 이름의 방이 없음
- `ErrKakaoLinkNotInitialized`·`ErrKakaoLinkLogin`·`ErrKakaoLink2FA`·`ErrKakaoLinkReceiverNotFound`·`ErrKakaoLinkSend`
- `ADBError` — adb 공유 인텐트 전송 실패. `Serial`·`Output`·`Err`를 가지고 `errors.As`로 꺼냅니다.

`GetChannel`과 `GetChannels` 모두 찾지 못하면 `ErrChannelNotFound`를 감싼 오류를 돌려줍니다.

### KakaoLink

`bot.KakaoLink(appKey, origin)`로 만들고 `Init(ctx)` 뒤 `Send(ctx, 수신자, templateID, args, 옵션...)`로 보냅니다. `args`는 템플릿 인자(`template_args`)이며 `map[string]string`입니다. `Channel.SendKakaoLink`는 방 이름을 수신자로 써서 두 단계를 한 번에 합니다. 수신자는 기본이 완전 일치입니다.

```go
err := kl.Send(ctx, "내 채팅방", 12345, args,
	mio.WithKakaoLinkSearchFrom(mio.KakaoLinkSearchChatRooms),
	mio.WithKakaoLinkSearchRoomType(mio.KakaoLinkRoomMultiChat),
)
```

- `WithKakaoLinkSearchExact(bool)` — 이름 완전 일치 (기본 `true`)
- `WithKakaoLinkSearchFrom(from)` — `KakaoLinkSearchAll`·`KakaoLinkSearchFriends`·`KakaoLinkSearchChatRooms`
- `WithKakaoLinkSearchRoomType(roomType)` — `KakaoLinkRoomAll`·`KakaoLinkRoomOpenMultiChat`·`KakaoLinkRoomMultiChat`·`KakaoLinkRoomDirectChat`

### 상수

`DefaultAddr`는 `"127.0.0.1:3005"`입니다. 메시지 종류는 `MessageTypeText`(1), `MessageTypeImage`(2), `MessageTypeVideo`(3), `MessageTypeContact`(4), `MessageTypeAudio`(5), `MessageTypeLocation`(16), `MessageTypeProfile`(17), `MessageTypeFile`(18), `MessageTypeReply`(26), `MessageTypeFeed`(71), `MessageTypeFeedOld`(78)입니다.

### 미디어

사진·파일·음성은 `ReplyMedia`(단일)와 `ReplyMultiMedia`(묶음)로 나눠 보냅니다. 넘긴 값의 타입으로 모드를 정하지 않고 함수 이름이 모드를 드러냅니다. Base64도 `ReplyMediaBase64`(단일)와 `ReplyMultiMediaBase64`(묶음)로 짝을 이루고, 비디오는 별도 메서드 없이 `ReplyMedia`가 시그니처로 판별해 보냅니다.

```go
ch.ReplyMedia(ctx, "./image.png")                 // 단일 사진·파일
ch.ReplyMedia(ctx, "https://example.com/x.jpg")   // URL
ch.ReplyMultiMedia(ctx, "a.png", "b.png")         // 하나의 묶음 사진(type 27)
ch.ReplyMediaBase64(ctx, dataURI)                 // data:image/png;base64,...
ch.ReplyMultiMediaBase64(ctx, dataURI1, dataURI2) // 여러 개를 Base64로 묶어 보내기(type 27)
ch.ReplyImage(ctx, "./chart.png")                 // 단일 이미지
ch.ReplyImageBytes(ctx, "chart.png", png)         // 메모리의 []byte
ch.ReplyAudio(ctx, "./voice.m4a")                 // 음성(카톡 type 5)
ch.ReplyFile(ctx, "./report.zip")                 // 파일(카톡 type 18)
ch.ReplyFileBytes(ctx, "report.zip", zip)         // 메모리의 []byte
bot.Channel(465883954619222).ReplyMultiMedia(ctx, paths...)
```

`ReplyFile`·`ReplyFileBytes`는 사진·음성으로 분류되지 않는 파일을 보냅니다. 파일명이나 바이트로 형식을 알아내지 못하면 MIME을 `application/octet-stream`으로 두고, `ReplyFileBytes`에서 이름이 비면 `file.bin`을 씁니다.

`source`는 로컬 경로와 `http(s)` URL을 모두 받습니다. 1 MiB를 넘으면 나눠 올립니다. 미디어 옵션은 `WithMediaName`·`WithMediaMIME`이고, `PrepareMedia`·`PrepareMediaBytes`·`PrepareMediaBase64`로 `MediaFile`을 먼저 만들 수도 있습니다. `PrepareMediaBase64`는 `data:<mime>;base64,` 접두사, 표준 Base64, URL-safe Base64, 줄바꿈이 섞인 입력을 모두 받습니다.

확장자나 Content-Type이 없으면 앞부분의 시그니처로 형식을 정합니다 — PNG·JPEG·GIF·PSD·PDF·HWP·OLE(doc·xls·ppt)·RTF·ZIP·RAR·7z·gz·bz2·RIFF(wav·avi·webp)·MP4·M4A·MOV·HEIC·MKV·FLAC·MP3·AAC 등입니다. 판별한 형식으로 MIME과 `file_0.png` 같은 파일명을 채우고, URL 경로에 확장자가 없으면 쿼리(`?name=doc.pdf`)의 파일명을, 그것도 없으면 내려받은 바이트를 씁니다.

### 마크다운

`ReplyMarkdown`은 마크다운을 파싱해 굵게·기울임·취소선을 `attachment.richText`로 보냅니다. 이미 만든 서식 범위는 `ReplyRawMarkdown`으로 그대로 싣습니다.

```go
ch.ReplyMarkdown(ctx, "**굵게** *기울임* ~~취소선~~")

rich := mio.RichText{Bold: [][2]int{{0, 2}}, Italic: [][2]int{{3, 3}}}
ch.ReplyRawMarkdown(ctx, "굵게 기울임", rich)
bot.Channel(465883954619222).ReplyMarkdown(ctx, "**굵게**")
```

두 메서드는 adb 공유 인텐트로 전송하므로 `adb`가 필요합니다. 쓸 기기는 `WithADBSerial(serial)` → `ADB_SERIAL`·`ANDROID_SERIAL` 환경변수 → 온라인 기기가 1대일 때 그 기기 순으로 정하고, 2대 이상이면 어느 기기인지 알 수 없으므로 보내지 않고 오류를 돌려줍니다. `ADB_PATH`로 adb 실행 파일을 바꿉니다. `WithThread`는 마크다운 전송에 적용되지 않습니다(인텐트에 스레드 필드가 없음).

### 위치

`mio.Location`으로 카톡 지도 첨부(type 16, `text/location`)를 보냅니다. 위도·경도는 `Lat`·`Lon`, 말풍선에 뜨는 이름과 주소는 `Title`·`Address`입니다.

```go
loc := mio.Location{
	Lat:     37.5219,
	Lon:     126.9245,
	Title:   "여의도공원",
	Address: "서울 영등포구 여의공원로 68",
}

ch.ReplyLocation(ctx, loc)                      // 이 방
bot.Channel(465883954619222).ReplyLocation(ctx, loc)
```

첨부는 카톡 `LocationAttachment` 스키마 그대로 `{"lat":37.5219,"lng":126.9245,"t":"여의도공원","a":"서울 영등포구 여의공원로 68","c":false}`이고, 본문은 앱이 `여의도공원 (서울 영등포구 여의공원로 68)`과 지도 링크로 채웁니다.

- 위도 `-90`~`90`, 경도 `-180`~`180` 밖이거나 `NaN`·`Inf`면 보내지 않고 오류를 돌려줍니다.
- `Lat`·`Lon`이 0이고 `Title`·`Address`까지 비면 빈 위치로 보고 거부합니다.
- 마크다운과 같이 adb 공유 인텐트를 쓰므로 `adb`가 필요하고, `ADB_PATH`·`ADB_SERIAL`을 따릅니다.

### 미니이모티콘

`mio.MiniEmoji`로 카톡 미니이모티콘(작은 임티)을 본문과 함께 보냅니다. `ID`는 임티 식별자(`1200281_009`, `숫자_숫자`)이고, 임티 하나가 본문의 `(` 자리 하나에 들어갑니다.

```go
ch.ReplyMiniEmoji(ctx, "(손) 안녕", mio.MiniEmoji{ID: "1200281_009"})           // 이 방
bot.Channel(465883954619222).ReplyMiniEmoji(ctx, "(손)(웃)", mio.MiniEmoji{ID: "1200281_009"}, mio.MiniEmoji{ID: "1200281_010"})
```

본문은 `(손)` 같은 대체 텍스트이고, 첨부는 카톡 `EmojiAttachment` 스키마 그대로 `{"emojis":{"items":[{"at":[1],"id":"1200281_009","len":3}],"total_item":1,"total_len":3}}`입니다.

- `At`은 몇 번째 `(`인지(1부터)이고, 0이면 아직 쓰지 않은 가장 앞의 `(`를 차례로 씁니다.
- `Len`은 그 자리가 차지하는 글자 수이고, 0이면 `(`부터 다음 `)`까지입니다. 두 값 모두 생략할 수 있습니다.
- 같은 `ID`·`Len`인 임티는 한 item으로 묶여 `at` 배열에 오름차순으로 들어가고, `total_item`은 임티 개수, `total_len`은 `Len`×개수 합계로 채웁니다.
- `At`·`Len`은 안드로이드 `String`과 같은 UTF-16 코드 유닛 기준입니다(이모지 하나가 2글자).
- 한 메시지에 150개까지 보낼 수 있습니다.

- 본문이 비었거나 임티가 하나도 없거나 150개를 넘으면 보내지 않고 오류를 돌려줍니다.
- `ID`가 `숫자_숫자`가 아니면 거부합니다.
- `At`이 음수거나 본문의 `(` 개수보다 크거나 이미 다른 임티가 쓴 자리면 거부합니다.
- `Len`이 음수거나 자리 길이가 1~12를 벗어나거나 본문 끝을 넘으면, `)` 없는 `(`이면 거부합니다.
- adb 공유 인텐트(`text/plain`)를 쓰므로 `adb`가 필요합니다.

### 프로필

`mio.ProfileCard`로 카톡 프로필 카드(type 17)를 보냅니다. `UserID`는 숫자 문자열, `NickName`은 문자열이고 둘 다 필수입니다. `StatusMessage`·`ProfileImageURL`·`FullProfileImageURL`은 있을 때만 싣습니다.

```go
card := mio.ProfileCard{
	UserID:        "436552423",
	NickName:      "당당당",
	StatusMessage: "이게 왜됨",
}

ch.ReplyProfile(ctx, card)                      // 이 방
bot.Channel(465883954619222).ReplyProfile(ctx, card)
```

첨부는 `{"userId":436552423,"nickName":"당당당","statusMessage":"이게 왜됨",...}`이고, 말풍선 본문은 앱이 `카카오톡 프로필`로 채웁니다. `accessPermit`은 보내는 시점에 서버가 새로 발급하므로 넣지 않습니다.

- `UserID`가 비었거나 숫자가 아니거나 0 이하이면, `NickName`이 비면 보내지 않고 오류를 돌려줍니다. 보내는 첨부의 `userId`는 숫자로 나갑니다.
- 프로필 카드는 `ACTION_SEND_CHAT_MESSAGE` 인텐트에 `EXTRA_CHAT_MESSAGE_TYPE_VALUE=17`을 실어 보냅니다(`text/profile` MIME은 앱이 일반 텍스트로 처리합니다).

### 연락처

`mio.Contact`로 연락처 카드(type 4)를 보냅니다. `Name`·`Phone`·`Fax`·`Email`로 vCard 3.0을 만들어 기기에 잠깐 올린 뒤 `text/x-vcard`로 공유하고, 보내고 나면 임시 파일을 지웁니다.

```go
ct := mio.Contact{
    Name:  "홍길동",
    Phone: "010-1234-5678",
    Fax:   "02-123-4567",
    Email: "hong@example.com",
}

ch.ReplyContact(ctx, ct)                        // 이 방
bot.Channel(465883954619222).ReplyContact(ctx, ct)
```

말풍선 본문은 vCard의 `FN`(이름)이고, 첨부는 카톡이 `.vcard`를 CDN에 올린 뒤 채운 `{"name":"홍길동","url":"...","k":"...vcard",...}`입니다.

- 네 필드가 전부 비면 보내지 않고 오류를 돌려줍니다(`Name`이 비면 `Phone`·`Fax`·`Email` 순서로 첫 값을 이름으로 씁니다).
- 값 안의 줄바꿈(`\r`, `\n`)은 vCard 3.0 규칙대로 `\n`으로 바꾸고 `\`·`;`·`,`는 이스케이프합니다.
- 파일 공유에는 기기의 `io.zugu.fileprovider`가 필요합니다. 없으면 `Error: io.zugu.fileprovider is not installed ...`가 담긴 `*ADBError`를 돌려줍니다.
- 카톡은 받은 `.vcard`를 카드로 다시 직렬화하면서 이름·전화·팩스·이메일만 남깁니다. 그래서 `Contact`도 이 네 필드만 받습니다.
- vCard는 `/sdcard/Download/mio-contact.vcf`에 잠깐 쓰고, 전송 8초 뒤 지웁니다.

### 피드

`OnDelete`, `OnJoin`, `OnInvite`, `OnLeave`, `OnKick`, `OnRevised`

핸들러는 `func(*arisa.DeleteContext)`처럼 컨텍스트 하나를 받고 error를 돌려주거나 안 돌려주는 형태만 받습니다(`DeleteFunc` 등 이벤트별 제약).

### 패닉

핸들러에서 panic이 나면 `debug.Stack()`과 함께 로그를 남기고 봇은 계속 돕니다. 같은 panic을 코드에서도 받으려면 `On("panic", ...)`이나 `OnPanic`으로 등록합니다. `panic` 이벤트는 `"panic"`·`"Panic"` 둘 다 됩니다.

```go
bot.OnPanic(func(info *mio.PanicInfo) {
	log.Printf("패닉(%s): %v", info.Where, info.Value)
	_ = info.Stack // debug.Stack() 그대로
})
```

`PanicInfo`는 `Where`(패닉이 난 곳: `"chat handler"`, `"message handler"` 등), `Value`(recover() 값), `Stack`(`debug.Stack()`), `Chat`(패닉이 난 채팅의 `*ChatContext`, 피드 핸들러면 `nil`), `ChannelID`·`MessageID`(그 방과 메시지)입니다. 로그에도 `panic in chat handler (channel 465883954619222, message 11707)`처럼 방과 메시지가 함께 남습니다. 패닉 핸들러가 error를 돌려주면 로그로 남기고, 핸들러 자신이 panic해도 봇은 죽지 않습니다.

패닉은 `error`로도 돌아옵니다. 핸들러가 panic하면 그 자리에서 `*mio.PanicError`가 되어 미들웨어의 `next(c)`로 전달되고, 같은 체인에 남은 핸들러는 실행되지 않습니다. `OnPanic`은 그 패닉에 대해 한 번만 불립니다. `PanicError`는 `Where`·`Value`·`Stack`을 가지고 `errors.As`로 꺼냅니다.

```go
bot.Use(func(c *mio.ChatContext, next mio.Handler) error {
	err := next(c)
	var pe *mio.PanicError
	if errors.As(err, &pe) {
		log.Printf("패닉(%s): %v", pe.Where, pe.Value)
	}
	return err
})
```

### 동시성

v0.1.24에서 방별 순서·동시 실행 상한·`Close()` 대기를, v0.1.30에서 방별 큐 상한과 실제 백프레셔를 넣었습니다. 핸들러는 방별로 순서를 지키고, 전체 동시 실행 수는 상한을 넘지 않습니다.

| 옵션 | 기본값 | 설명 |
| --- | --- | --- |
| `WithMaxConcurrent(n)` | `64` | 동시에 도는 핸들러 고루틴 상한 (`n <= 0`이면 무제한) |
| `WithPerRoomOrder(enabled)` | `true` | 같은 방의 메시지·피드를 들어온 순서대로 하나씩 실행 |
| `WithMaxRoomQueue(n)` | `256` | 방 하나가 대기시킬 수 있는 이벤트 수 상한 (`n <= 0`이면 기본값) |
| `WithDrainTimeout(d)` | `5s` | `Close()`가 실행 중 핸들러를 기다리는 시간 (`d <= 0`이면 제한 없이) |

수신 루프는 이벤트마다 고루틴을 만들지 않고 방별 큐에 넣습니다. 같은 방(`channelID`)은 큐에서 하나씩 꺼내 순서대로 실행되고 다른 방은 병렬로 돌며, 동시에 실행되는 수는 `WithMaxConcurrent` 안에서 유지됩니다. 큐가 빈 방의 워커는 스스로 끝나므로 방마다 고루틴이 남지 않습니다. 방 하나의 큐가 `WithMaxRoomQueue`만큼 차면 수신 루프가 그 방에 자리가 날 때까지 기다리므로, 한 방에 몰린 이벤트가 메모리와 고루틴으로 무한정 쌓이지 않습니다. `WithPerRoomOrder(false)`도 동시 실행 슬롯을 먼저 잡은 뒤에 핸들러 고루틴을 만들어 폭주가 수신 루프에서 멈춥니다. 기다리던 수신 루프는 `ctx` 취소나 `Close()`에서 바로 풀리고, 방별 큐는 이벤트를 꺼낼 때 남은 양에 비해 배킹 배열이 크면 줄여서 복사합니다.

`Close()`는 `closed`를 닫고 이벤트 스트림을 끊은 뒤 실행 중인 핸들러가 끝날 때까지(기본 5초) 기다렸다가 gRPC 연결을 닫습니다. 핸들러에서 마지막 `Reply`까지 마칠 수 있습니다. 대기 시간을 직접 정하려면 `CloseContext(ctx)`, 제한 없이 기다리려면 `Wait()`를 씁니다. `Start(ctx)`도 반환 전에 같은 대기를 합니다.

```go
bot, _ := mio.Create("127.0.0.1:3005",
	mio.WithMaxConcurrent(32),
	mio.WithPerRoomOrder(true),
	mio.WithMaxRoomQueue(128),
	mio.WithDrainTimeout(3*time.Second),
)
```

### 연결

`Client`는 gRPC 클라이언트 keepalive를 기본으로 켭니다(`Time` 30초, `Timeout` 10초, `PermitWithoutStream`). 서버가 응답을 멈춘 half-open 연결을 붙잡고 무한정 기다리지 않고, 스트림이 없을 때도 ping으로 상태를 확인합니다. 바꾸려면 `WithDialOptions(grpc.WithKeepaliveParams(...))`를 넘깁니다.

## 라이선스

Apache-2.0
