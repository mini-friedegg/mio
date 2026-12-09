# Mio

arisa2 위에서 도는 Go 카카오톡 봇 프레임워크

문서: https://mini-friedegg.github.io/mio/

## 설치

```sh
go get github.com/mini-friedegg/mio
```

Go 1.27 이상과 실행 중인 arisa2(기본 `127.0.0.1:3005`)가 필요합니다. 방 지정 인자는 Go 1.27 제네릭 메서드라 `type Target interface{ ~int64 | ~string }` 제약을 씁니다. JSON은 `encoding/json/v2`를 쓰므로 빌드할 때 `GOEXPERIMENT=jsonv2`를 켭니다.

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

- `On("chat" | "feed", handler)` — 이벤트 핸들러 등록 (`func(c)` 또는 `func(c, channel)`)
- `Start(ctx)` / `Close()` — 수신 시작과 종료
- `GetChannel(이름·ID)`, `GetChannels(이름·ID)`, `GetAllChannels`
- `Reply(방, 본문, threadID...)`, `ReplyMarkdown(방, 본문)`, `ReplyRawMarkdown(방, 본문, richText)`
- `Client()`, `GetAot()`, `KakaoLink()`

### ChatContext

- 필드: `ID`, `ThreadID`, `Channel`, `User`, `Message`, `Command`, `Param`, `Args`, `Attachment`, `Raw`
- 응답: `Reply(본문, threadID...)`, `ReplyTo(방, 본문, threadID...)`, `ReplyMarkdown(본문)`, `ReplyMarkdownTo(방, 본문)`, `ReplyRawMarkdown(본문, richText)`, `ReplyRawMarkdownTo(방, 본문, richText)`, `ReplyMedia`, `ReplyImage`
- 조회: `GetSource`, `GetPrevChat`, `GetNextChat`, `GetThreadChats`, `GetReadMembers`, `GetUnreadMembers`, `GetMentions`, `GetProfileImageURL`
- 판별: `IsNormal`, `IsPhoto`, `IsVideo`, `IsAudio`, `IsFile`, `IsReply`, `IsMultiPhoto`, `IsEmoticon`, `IsMention`

### Channel

- `Send`, `SendMedia`, `SendImage`, `Reply(본문, threadID...)`, `ReplyTo(방, 본문, threadID...)`, `MarkAsRead`, `Enter`
- `GetInfo`, `GetMembers`, `GetMemberIDs`, `GetUser`, `GetRecentChats`, `GetChatLog`

### Client

- `GetUser`, `GetUsers`, `GetChannel`, `GetAllChannels`, `GetMessage`
- `RawQuery`, `Decrypt`, `GetCredential`, `GetAot`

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

핸들러에서 panic이 나면 `debug.Stack()`과 함께 로그만 남기고 봇은 계속 돕니다.

## 라이선스

Apache-2.0
