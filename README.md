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

## API

### Bot

- `On("chat" | "feed" | "delete" | "join" | "leave" | "kick" | "invite" | "revised" | "panic", handler)` — 핸들러 등록. 모르는 이벤트나 맞지 않는 핸들러는 panic입니다.
- `OnE(이벤트, handler) error` — `On`과 같지만 panic 대신 error를 돌려줍니다.
- `OnChat`, `OnFeed`, `OnDelete`, `OnJoin`, `OnLeave`, `OnKick`, `OnInvite`, `OnRevised`, `OnPanic`, `Command(트리거, handler, 옵션...)`, `Use(미들웨어)`
- `Start(ctx)` / `Close()` — 수신 시작과 종료
- `GetChannel(이름·ID) (*Channel, error)`, `GetChannelContext(ctx, 이름·ID) (*Channel, error)`, `GetChannels`, `GetAllChannels`
- `Reply(방, 본문, threadID...)`, `ReplyContext(ctx, ...)`, `ReplyMarkdown(방, 본문)`, `ReplyRawMarkdown(방, 본문, richText)`와 각 `*Context` 버전
- `Client()`, `GetAot()`, `KakaoLink()`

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
- 응답: `Reply(본문, threadID...)`, `ReplyTo(방, 본문, threadID...)`, `ReplyMarkdown(본문)`, `ReplyMarkdownTo(방, 본문)`, `ReplyRawMarkdown(본문, richText)`, `ReplyRawMarkdownTo(방, 본문, richText)`, `ReplyMedia`, `ReplyImage`와 각 `*Context(ctx, ...)` 버전
- 조회: `GetSource`, `GetPrevChat`, `GetNextChat`, `GetThreadChats`, `GetReadMembers`, `GetUnreadMembers`, `GetMentions`, `GetProfileImageURL`와 각 `*Context(ctx, ...)` 버전
- 판별: `IsNormal`, `IsPhoto`, `IsVideo`, `IsAudio`, `IsFile`, `IsReply`, `IsMultiPhoto`, `IsEmoticon`, `IsMention`

### Channel

- `Send`, `SendMedia`, `SendImage`, `Reply(본문, threadID...)`, `ReplyTo(방, 본문, threadID...)`, `MarkAsRead`, `Enter`와 각 `*Context(ctx, ...)` 버전
- `GetInfo`, `GetMembers`, `GetMemberIDs`, `GetUser`, `GetRecentChats`, `GetChatLog`와 각 `*Context(ctx, ...)` 버전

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
- `ErrChannelNotFound` — 그 이름의 고간이 없음
- `ErrKakaoLinkNotInitialized`·`ErrKakaoLinkLogin`·`ErrKakaoLink2FA`·`ErrKakaoLinkReceiverNotFound`·`ErrKakaoLinkSend`

### 마크다운

`ReplyMarkdown`은 마크다운을 파싱해 굵게·기울임·취소선을 `attachment.richText`로 보냅니다. 이미 만든 서식 범위는 `ReplyRawMarkdown`으로 그대로 싣습니다.

```go
c.ReplyMarkdown("**굵게** *기울임* ~~취소선~~")

rich := mio.RichText{Bold: [][2]int{{0, 2}}, Italic: [][2]int{{3, 3}}}
c.ReplyRawMarkdown("굵게 기울임", rich)
```

두 메서드는 adb 공유 인텐트로 전송하므로 `adb`가 필요합니다.

`ChatContext`는 현재 방으로 `ReplyMarkdown(본문)`·`ReplyRawMarkdown(본문, richText)`, 다른 방으로는 `ReplyMarkdownTo(방, 본문)`·`ReplyRawMarkdownTo(방, 본문, richText)`입니다. `Bot`은 첫 인자가 방이고 `ReplyMarkdown(방, 본문)`·`ReplyRawMarkdown(방, 본문, richText)`입니다. 방은 방 이름(`string`)이나 방 ID(`int64`)를 그대로 넘깁니다.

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

`PanicInfo`는 `Where`(패닉이 난 곳: `"chat handler"`, `"command handler"` 등), `Value`(recover() 값), `Stack`(`debug.Stack()`)입니다. 패닉 핸들러가 error를 돌려주면 로그로 남기고, 핸들러 자신이 panic해도 봇은 죽지 않습니다.

## 라이선스

Apache-2.0
