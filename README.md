# Mio

arisa2 위에서 도는 Go 카카오톡 봇 프레임워크

문서: https://mini-friedegg.github.io/mio/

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

	bot.On("chat", func(c *mio.ChatContext) {
		if c.Message == "!안녕" {
			c.Reply("안녕하세요 " + c.User.Name + "님")
		}
	})

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	if err := bot.Start(ctx); err != nil {
		log.Fatal(err)
	}
}
```

## 옵션

조회·전송 메서드는 마지막 인자로 옵션을 받습니다. `CallOption`은 조회·실행 쪽, `SendOption`은 전송 쪽이고, `WithContext(ctx)`가 반환하는 값은 두 인터페이스와 `KakaoLinkSendOption`을 모두 만족합니다. 그래서 `context` 하나만 넘길 때도 메서드마다 다른 이름을 쓸 필요가 없습니다.

```go
c.Reply("안녕", mio.WithContext(ctx), mio.WithThread(threadID))
c.Reply("다른 방", mio.WithTarget("내 채팅방"))
ch.SendMedia("./a.png", mio.WithMediaMode(mio.MediaSingle))
bot.GetChannel("내 채팅방", mio.WithContext(ctx))
c.GetRecentChats(mio.WithCount(10))
c.GetChatLog(0, mio.WithLimit(50))
```

| 옵션 | 받는 곳 | 설명 |
| --- | --- | --- |
| `WithContext(ctx)` | `CallOption`·`SendOption` | 호출에 쓸 `context.Context` |
| `WithThread(threadID)` | `CallOption`·`SendOption` | 스레드 ID (0이면 스레드 없이) |
| `WithTarget(방)` | `SendOption` | 받는 방을 이름·ID로 바꿈 |
| `WithMediaMode(mode)` | `SendOption` | `MediaSingle`·`MediaMultiple` |
| `WithMessageID(id)` | `CallOption` | 읽음·안 읽음 기준 메시지 |
| `WithCount(n)` | `CallOption` | 가져올 개수 (`GetRecentChats`·`GetPrevChat`·`GetNextChat`) |
| `WithLimit(n)` | `CallOption` | `GetChatLog` 개수 |

## API

### Bot

- `On("chat" | "feed" | "delete" | "join" | "leave" | "kick" | "invite" | "revised" | "panic", handler)` — 핸들러 등록. 모르는 이벤트나 맞지 않는 핸들러는 panic입니다.
- `OnE(이벤트, handler) error` — `On`과 같지만 panic 대신 error를 돌려줍니다.
- `OnChat`, `OnFeed`, `OnDelete`, `OnJoin`, `OnLeave`, `OnKick`, `OnInvite`, `OnRevised`, `OnPanic`, `Command(트리거, handler, 옵션...)`, `Use(미들웨어)`
- `Start(ctx)` / `Close()` / `CloseContext(ctx)` / `Wait()` — 수신 시작과 종료(`Close`는 실행 중 핸들러를 기다림)
- `GetChannel(이름·ID, 옵션...) (*Channel, error)`, `GetChannels(이름·ID, 옵션...)`, `GetAllChannels(옵션...)`
- `Reply(방, 본문, 옵션...)`, `ReplyMarkdown(방, 본문, 옵션...)`, `ReplyRawMarkdown(방, 본문, richText, 옵션...)`
- `Client()`, `GetAot(옵션...)`, `Commands()`, `KakaoLink(appKey, origin)`

### 핸들러

핸들러 등록 메서드는 Go 1.27 제네릭 메서드라 아래 제약을 만족하는 함수만 컴파일됩니다. 시그니처가 다르면 컴파일 오류입니다.

- `ChatFunc` — `func(*ChatContext)`, `func(*ChatContext) error`, `func(*ChatContext, *Channel)`, `func(*ChatContext, *Channel) error`
- `FeedFunc` — `func(*FeedEvent)`, `func(*FeedEvent) error`
- `DeleteFunc`·`JoinFunc`·`LeaveFunc`·`KickFunc`·`InviteFunc`·`RevisedFunc` — `func(*DeleteContext)`와 `func(*DeleteContext) error` 식
- `PanicFunc` — `func(*PanicInfo)`, `func(*PanicInfo) error`
- `AnyHandler` — 위 전부 (`On`·`OnE`가 받는 제약)
- `MiddlewareFunc` — `func(*ChatContext, Handler) error`

```go
bot.On("chat", func(c *mio.ChatContext, ch *mio.Channel) { ... })
bot.OnDelete(func(d *arisa.DeleteContext) error { return nil })
bot.Command("핑", func(c *mio.ChatContext) error { return c.Reply("퐁") })
```

### ChatContext

- 필드: `ID`, `ThreadID`, `Channel`, `User`, `Message`, `Command`, `Param`, `Args`, `Attachment`, `Raw`
- 컨텍스트: `Context()` — 핸들러에 전달된 `context.Context`(없으면 `context.Background()`)
- 응답: `Reply(본문, 옵션...)`, `ReplyMarkdown(본문, 옵션...)`, `ReplyRawMarkdown(본문, richText, 옵션...)`, `ReplyMedia(input, 옵션...)`, `ReplyImage(source, 미디어 옵션...)`, `ReplyImageBytes(name, data)`
- 조회: `GetSource(옵션...)`, `GetPrevChat(옵션...)`, `GetNextChat(옵션...)`, `GetThreadChats(옵션...)`, `GetReadMembers(옵션...)`, `GetUnreadMembers(옵션...)`, `GetMentions(옵션...)`, `GetProfileImageURL(옵션...)`
- 판별: `IsNormal`, `IsPhoto`, `IsVideo`, `IsAudio`, `IsFile`, `IsReply`, `IsMultiPhoto`, `IsEmoticon`, `IsMention`

다른 방은 `WithTarget`, 다른 스레드는 `WithThread`로 지정합니다.

```go
c.Reply("이 방에", mio.WithThread(threadID))
c.Reply("저 방에", mio.WithTarget("내 채팅방"))
users, _ := c.GetMentions(mio.WithContext(ctx))
```

### Channel

- `Send(text, 옵션...)`, `SendMedia(input, 옵션...)`, `SendImage(source, 미디어 옵션...)`, `SendKakaoLink(appKey, origin, templateID, args, 옵션...)`
- `MarkAsRead(옵션...)`, `Enter(옵션...)`, `GetInfo(옵션...)`, `GetMembers(옵션...)`, `GetMemberIDs(옵션...)`, `GetUser(id, 옵션...)`, `GetBot(옵션...)`, `GetMessage(id, 옵션...)`, `GetRecentChats(옵션...)`, `GetChatLog(sinceID, 옵션...)`, `GetThreadChats(threadID, 옵션...)`, `GetReadMembers(messageID, 옵션...)`, `GetUnreadMembers(messageID, 옵션...)`

### Client

- `GetUser`, `GetUsers`, `GetChannel`, `GetAllChannels`, `GetMessage`
- `RawQuery`, `Decrypt`, `GetCredential`, `GetAot`

### 오류

주요 오류는 `arisa`와 루트 `mio` 양쪽에 센티널로 있고 `errors.Is`로 판별합니다.

```go
ch, err := bot.GetChannel("내 채팅방")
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
- `ErrChannelNotFound` — 그 이름의 방이 없음
- `ErrKakaoLinkNotInitialized`·`ErrKakaoLinkLogin`·`ErrKakaoLink2FA`·`ErrKakaoLinkReceiverNotFound`·`ErrKakaoLinkSend`

`GetChannel`과 `GetChannels` 모두 찾지 못하면 `ErrChannelNotFound`를 감싼 오류를 돌려줍니다.

### KakaoLink

`bot.KakaoLink(appKey, origin)`로 만들고 `Init()` 뒤 `Send(수신자, templateID, args, 옵션...)`로 보냅니다. `Channel.SendKakaoLink`는 방 이름을 수신자로 써서 두 단계를 한 번에 합니다. 수신자는 기본이 완전 일치입니다.

```go
err := kl.Send("내 채팅방", 12345, args,
	mio.WithKakaoLinkSearchFrom(mio.KakaoLinkSearchChatRooms),
	mio.WithKakaoLinkSearchRoomType(mio.KakaoLinkRoomMultiChat),
)
```

- `WithKakaoLinkSearchExact(bool)` — 이름 완전 일치 (기본 `true`)
- `WithKakaoLinkSearchFrom(from)` — `KakaoLinkSearchAll`·`KakaoLinkSearchFriends`·`KakaoLinkSearchChatRooms`
- `WithKakaoLinkSearchRoomType(roomType)` — `KakaoLinkRoomAll`·`KakaoLinkRoomOpenMultiChat`·`KakaoLinkRoomMultiChat`·`KakaoLinkRoomDirectChat`

### 상수

`DefaultAddr`는 `"127.0.0.1:3005"`입니다. 메시지 종류는 `MessageTypeText`(1), `MessageTypeImage`(2), `MessageTypeVideo`(3), `MessageTypeAudio`(5), `MessageTypeFile`(18), `MessageTypeReply`(26), `MessageTypeFeed`(71), `MessageTypeFeedOld`(78)입니다.

### 마크다운

`ReplyMarkdown`은 마크다운을 파싱해 굵게·기울임·취소선을 `attachment.richText`로 보냅니다. 이미 만든 서식 범위는 `ReplyRawMarkdown`으로 그대로 싣습니다.

```go
c.ReplyMarkdown("**굵게** *기울임* ~~취소선~~")

rich := mio.RichText{Bold: [][2]int{{0, 2}}, Italic: [][2]int{{3, 3}}}
c.ReplyRawMarkdown("굵게 기울임", rich)
c.ReplyMarkdown("**굵게**", mio.WithTarget("내 채팅방"))
```

두 메서드는 adb 공유 인텐트로 전송하므로 `adb`가 필요합니다. `WithThread`는 마크다운 전송에 적용되지 않습니다(인텐트에 스레드 필드가 없음).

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

v0.1.24에서 방별 순서·동시 실행 상한·`Close()` 대기를 넣었습니다. 핸들러는 방별로 순서를 지키고, 전체 동시 실행 수는 상한을 넘지 않습니다.

| 옵션 | 기본값 | 설명 |
| --- | --- | --- |
| `WithMaxConcurrent(n)` | `64` | 동시에 도는 핸들러 고루틴 상한 (`n <= 0`이면 무제한) |
| `WithPerRoomOrder(enabled)` | `true` | 같은 방의 메시지·피드를 들어온 순서대로 하나씩 실행 |
| `WithDrainTimeout(d)` | `5s` | `Close()`가 실행 중 핸들러를 기다리는 시간 (`d <= 0`이면 제한 없이) |

수신 루프는 이벤트마다 고루틴을 만들지 않고 방별 큐에 넣습니다. 같은 방(`channelID`)은 큐에서 하나씩 꺼내 순서대로 실행되고 다른 방은 병렬로 돌며, 동시에 실행되는 수는 `WithMaxConcurrent` 안에서 유지됩니다. 큐가 빈 방의 워커는 스스로 끝나므로 방마다 고루틴이 남지 않습니다.

`Close()`는 `closed`를 닫고 이벤트 스트림을 끊은 뒤 실행 중인 핸들러가 끝날 때까지(기본 5초) 기다렸다가 gRPC 연결을 닫습니다. 핸들러에서 마지막 `Reply`까지 마칠 수 있습니다. 대기 시간을 직접 정하려면 `CloseContext(ctx)`, 제한 없이 기다리려면 `Wait()`를 씁니다. `Start(ctx)`도 반환 전에 같은 대기를 합니다.

```go
bot, _ := mio.Create("127.0.0.1:3005",
	mio.WithMaxConcurrent(32),
	mio.WithPerRoomOrder(true),
	mio.WithDrainTimeout(3*time.Second),
)
```

### 연결

`Client`는 gRPC 클라이언트 keepalive를 기본으로 켭니다(`Time` 30초, `Timeout` 10초, `PermitWithoutStream`). 서버가 응답을 멈춘 half-open 연결을 붙잡고 무한정 기다리지 않고, 스트림이 없을 때도 ping으로 상태를 확인합니다. 바꾸려면 `WithDialOptions(grpc.WithKeepaliveParams(...))`를 넘깁니다.

## 성능

v0.1.21·v0.1.22에서 핫패스를 실측으로 고쳤습니다. 같은 머신(Intel N100), `GOEXPERIMENT=jsonv2 go test ./arisa -bench . -benchmem -benchtime=200ms -count=3` 중앙값입니다.

| 벤치마크 | Before (v0.1.20) | After (v0.1.22) |
| --- | --- | --- |
| 메시지 디스패치 (`dispatchMessage`) | 1628 ns/op · 924 B/op · 12 allocs/op | 1380 ns/op · 812 B/op · 7 allocs/op |
| 핸들러 체인 구성 (`handle`) | 208.5 ns/op · 96 B/op · 5 allocs/op | 66.9 ns/op · 0 B/op · 0 allocs/op |
| 명령어 매칭 (`matchCommand`) | 111.1 ns/op · 48 B/op · 1 allocs/op | 54.1 ns/op · 0 B/op · 0 allocs/op |
| JSON 행 파싱 (`decodeJSON`) | 11.4 µs/op · 5572 B/op · 65 allocs/op | 5.3 µs/op · 2992 B/op · 55 allocs/op |
| 첨부 JSON (`Attachment.ToJSON`) | 8.7 µs/op · 2489 B/op · 49 allocs/op | 6.4 µs/op · 1321 B/op · 29 allocs/op |
| 이벤트 변환 (`messageFromProto`) | 8.7 µs/op · 4332 B/op · 59 allocs/op | 2.9 µs/op · 2720 B/op · 39 allocs/op |
| 멘션 ID (`MentionIDs`) | 4.1 µs/op · 320 B/op · 16 allocs/op | 69 ns/op · 8 B/op · 1 allocs/op |
| 멘션 판별 (`IsMention`) | 4.1 µs/op · 320 B/op · 16 allocs/op | 103 ns/op · 8 B/op · 1 allocs/op |
| 방 행 변환 (`channelFromRow`) | 13.7 µs/op · 5511 B/op · 79 allocs/op | 5.5 µs/op · 3840 B/op · 64 allocs/op |
| ID 배열 파싱 (`parseJSONInt64Array`) | 500 ns/op · 128 B/op · 5 allocs/op | 240 ns/op · 96 B/op · 2 allocs/op |
| richText JSON (`richTextJSON`) | 2.7 µs/op · 1576 B/op · 25 allocs/op | 1.6 µs/op · 744 B/op · 10 allocs/op |
| 방 지정 변환 (`targetChannelID`, `int64`) | 4.2 ns/op · 0 B/op · 0 allocs/op | 2.7 ns/op · 0 B/op · 0 allocs/op |

핸들러 체인은 등록이 바뀔 때만 다시 만들고 메시지마다 재사용하며, `recoverPanic`은 정상 경로에서 0 alloc입니다.

## 라이선스

Apache-2.0
