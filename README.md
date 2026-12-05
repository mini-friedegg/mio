# Mio

Arisa2 기반 카카오톡 봇 Go 프레임워크

## 시작하기

### 준비

- Go 1.24 이상
- 실행 중인 Arisa2 서버 (기본 주소 `127.0.0.1:3005`)

### 설치

```sh
go get github.com/mini-friedegg/mio
```

## 예제

```go
package main

import (
	"context"
	"fmt"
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

	bot.On("chat", func(chat *mio.ChatContext, channel *mio.Channel) {
		if chat.Message == "!ㅎㅇ" {
			chat.Reply("안녕하세요 " + chat.User.Name + "님!")
		} else if chat.Message == "!사진" {
			channel.SendMedia("./frog.jpg")
		} else if chat.Message == "!읽은사람" {
			users, _ := chat.GetReadMembers()
			channel.Send(fmt.Sprintf("읽은 사람: %d명", len(users)))
		}
	})

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	if err := bot.Start(ctx); err != nil {
		log.Fatal(err)
	}
}
```

## 주요 기능

### `Bot` (`mio.Create`)
- `On("chat" | "feed", handler)` — 이벤트 핸들러 등록 (`func(chat, channel)` / `func(chat)`)
- `Start(ctx)` / `Close()` — 이벤트 수신, 고루틴 병렬 처리, 자동 재연결
- `GetAot()` — `DeviceUUID`, `AccessToken` 조회

### `ChatContext` (`chat`)
- **메시지**: `ID`, `ThreadID`, `IsThread`, `Message`, `Type`, `Attachment`, `User` (`ID`, `Name`, `Type`, `ProfileType`, `LinkID`)
- **응답**: `Reply(msg, threadID...)`, `ReplyMedia(urlOrPathOrBytes, mode...)`, `ReplyImage(urlOrPath, opts...)`
- **조회**: `GetSource()`, `GetPrevChat(count...)`, `GetNextChat(count...)`, `GetThreadChats(threadID...)`, `GetReadMembers(msgID...)`, `GetUnreadMembers(msgID...)`
- **타입 판별**: `IsNormal()`, `IsPhoto()`, `IsVideo()`, `IsAudio()`, `IsFile()`, `IsReply()`, `IsMultiPhoto()`, `IsEmoticon()`

### `Channel` (`channel`)
- **정보**: `ID`, `Name`, `Type` (`DirectChat`, `MultiChat`, `OD`, `OM` 등)
- **전송·제어**: `Send(msg, threadID...)`, `SendMedia(urlOrPathOrBytes, mode...)`, `SendImage(urlOrPath, opts...)`, `MarkAsRead()`, `Enter()`
- **조회**: `GetInfo()`, `GetMembers()`, `GetMemberIDs()`, `GetUser(id)`, `GetBot()`, `GetAot()`, `GetMessage(id)`, `GetRecentChats(count...)`, `GetChatLog(sinceID, limit...)`, `GetReadMembers(msgID)`, `GetUnreadMembers(msgID)`, `GetThreadChats(threadID)`

## 라이선스

Apache-2.0
