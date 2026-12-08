# Mio

Arisa2 기반 카카오톡 봇 Go 프레임워크

## 시작하기

### 준비

- Go 1.26 이상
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
- `Start(ctx)` / `Close()` — 이벤트 수신, 고루틴 병렬 처리, 초기 연결 및 끊김 시 자동 재연결
- `GetAot()` — `DeviceUUID`, `AccessToken` 조회
- `GetChannel(이름·ID)` — 방 하나 조회 (없는 방은 `Err()`)
- `GetChannels(검색어·ID)` — 조건에 맞는 방 목록
- `GetAllChannels()` — 봇이 들어가 있는 모든 방 목록 (`[]*Channel, error`), 최근 활동 순
  - 돌려주는 방에는 `ID`·`Name`·`Type` 외에 `LastUpdatedAt`·`UnreadCount`·`ActiveMembersCount`·`ActiveMemberIDs`·`LinkID`·`Meta`·`V`도 채워집니다.
- `Markdown(adb 시리얼)` — 카톡 서식(richText) 전송기

### `ChatContext` (`chat`)
- **메시지**: `ID`, `ThreadID`, `IsThread`, `Message`, `Type`, `Attachment`, `User` (`ID`, `Name`, `Type`, `ProfileType`, `LinkID`)
- **응답**: `Reply(msg, threadID...)`, `ReplyMedia(urlOrPathOrBytes, mode...)`, `ReplyImage(urlOrPath, opts...)`
- **조회**: `GetSource()`, `GetPrevChat(count...)`, `GetNextChat(count...)`, `GetThreadChats(threadID...)`, `GetReadMembers(msgID...)`, `GetUnreadMembers(msgID...)`
- **프로필**: `GetProfileImageURL()` — 보낸 사람(답장이면 답장 대상)의 프로필 이미지 URL
- **타입 판별**: `IsNormal()`, `IsPhoto()`, `IsVideo()`, `IsAudio()`, `IsFile()`, `IsReply()`, `IsMultiPhoto()`, `IsEmoticon()`

### `Client` (`bot.Client()`)
- `GetUser(ctx, channelID, userID)` / `GetUsers(ctx, channelID, userIDs)` — 멤버 조회
- `GetProfileImageURL(ctx, userID)` — 유저 프로필 이미지 URL (원본 → 전체 → 썸네일 → 오픈프로필 순으로 찾고, 없으면 빈 문자열)
- `GetChannel(ctx, channelID)`, `GetAllChannels(ctx)` — 방 하나 / 봇이 들어가 있는 모든 방
- `GetMessage(ctx, channelID, messageID)`, `RawQuery(ctx, sql, params...)`, `Decrypt(ctx, ciphertext, enc)`, `GetCredential(ctx)`, `GetAot(ctx)`

### `Channel` (`channel`)
- **정보**: `ID`, `Name`, `Type` (`DirectChat`, `MultiChat`, `OD`, `OM` 등)
- **전송·제어**: `Send(msg, threadID...)`, `SendMedia(urlOrPathOrBytes, mode...)`, `SendImage(urlOrPath, opts...)`, `MarkAsRead()`, `Enter()`
- **조회**: `GetInfo()`, `GetMembers()`, `GetMemberIDs()`, `GetUser(id)`, `GetBot()`, `GetAot()`, `GetMessage(id)`, `GetRecentChats(count...)`, `GetChatLog(sinceID, limit...)`, `GetReadMembers(msgID)`, `GetUnreadMembers(msgID)`, `GetThreadChats(threadID)`

### `Markdown` (`bot.Markdown(adb 시리얼)`)

카톡의 굵게·기울임·취소선 서식은 `attachment.richText`에만 실리기 때문에 `Reply`·`Send`(arisa 경로)로는 보낼 수 없습니다. `bot.Markdown`은 adb로 카톡 공유 인텐트를 보내 그 서식을 그대로 붙입니다.

```go
markdown := bot.Markdown("127.0.0.1:5555")

markdown.Send("정보", "## 오늘 브리핑\n**급식**: 김치찌개\n*날씨* ~~비~~\n- 준비물\n- 숙제")

err := markdown.SendID(chatID, "**굵게** *기울임* ~~취소선~~")
```

- `Send(방 이름·ID, 마크다운)` / `SendID(chatID, 마크다운)` — 마크다운을 서식 범위로 바꿔 전송
  - 지원: `**굵게**`·`__굵게__`, `*기울임*`·`_기울임_`, `~~취소선~~`, `` `코드` ``(글자만), `# 제목`(줄 전체 굵게), `- 목록`(•), `> 인용`, `---`(구분선)
- `SendRich(방, 본문, attachment)` / `SendRichID(chatID, 본문, attachment)` — `attachment`(`mio.Attachment`)를 직접 지정
- `FormatMarkdown(마크다운)` — 전송 없이 `(본문, attachment)`만 만듭니다. 범위 단위는 UTF-16 코드유닛
- adb 경로는 `WithAdbPath(경로)`로 바꿀 수 있고, 전송할 때 카톡이 포그라운드로 올라옵니다

## 라이선스

Apache-2.0
