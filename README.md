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
- `ReplyMarkdown(방 이름·ID, 마크다운)` — 서식이 적용된 말풍선을 `adb`로 전송 (`Reply`와 같은 인자), 실패하면 `error`만 돌려줍니다
- `ReplyRawMarkdown(방 이름·ID, 본문, richText, threadID...)` — `mio.RichText`나 `mio.Attachment`를 파서 없이 그대로 실어 전송

### `ChatContext` (`chat`)
- **메시지**: `ID`, `ThreadID`, `IsThread`, `Message`, `Type`, `Attachment`, `User` (`ID`, `Name`, `Type`, `ProfileType`, `LinkID`)
- **응답**: `Reply(msg, threadID...)`, `ReplyMarkdown(msg, threadID...)`, `ReplyRawMarkdown(target, 본문, richText, threadID...)`, `ReplyMedia(urlOrPathOrBytes, mode...)`, `ReplyImage(urlOrPath, opts...)`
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

### `ReplyMarkdown`

마크다운을 파싱해 서식이 적용된 말풍선을 `adb` 공유 인텐트로 보냅니다. `arisa` 응답 경로는 문자열만 실을 수 있어 서식이 붙지 않기 때문에, 서식이 필요한 메시지는 이 경로를 씁니다. 인자는 `Reply`와 같습니다.

```go
chat.ReplyMarkdown("**굵게** *기울임* ~~취소선~~")
chat.ReplyMarkdown("테스트 1012", "## 브리핑\n- 급식")
bot.ReplyMarkdown("테스트 1012", "## 브리핑\n- 급식")
```

- `ChatContext.ReplyMarkdown(마크다운, threadID...)`, `Bot.ReplyMarkdown(방 이름·ID, 마크다운)` — `Reply`처럼 `string`·`[]byte`·`fmt.Stringer`를 받습니다
- `adb` 시리얼은 따로 정하지 않아도 `adb devices`에서 `online` 상태인 기기를 찾아 씁니다. 환경변수 `ADB_SERIAL`·`ANDROID_SERIAL`이 있으면 그 값을 먼저 쓰고, `ADB_PATH`는 adb 실행 파일 경로입니다 (기본 `adb`)
- `adb`를 찾지 못하면 `arisa: ReplyMarkdown requires adb, but the "adb" executable was not found in PATH`, `adb devices`가 실패하면 `arisa: ReplyMarkdown failed to query adb devices`, 연결된 기기가 없으면 `arisa: ReplyMarkdown cannot send message: no online adb device connected ...`를 돌려줍니다
- `am start` 인텐트를 넘기면 바로 돌아옵니다. 실제 서버 전송은 카톡이 비동기로 처리하므로, 도착 여부는 `KakaoTalk.db`의 `chat_sending_logs`에 행이 남는지로 확인합니다
- 인텐트를 처리하지 못하면 `am` 출력의 `Error:`·`Failure`를 에러로 돌려줍니다
- 서식을 쓰지 않은 평문도 같은 경로로 갑니다
- 스레드(`ThreadID`)는 adb 인텐트로 지정할 수 없어 방에 그대로 보냅니다
- 지원: `**굵게**`·`__굵게__`, `*기울임*`·`_기울임_`, `***굵게 기울임***`, `~~취소선~~`, `` `코드` ``와 ```` ``` ```` 블록(내용은 그대로), `# 제목`(줄 전체 굵게), `- 목록`(•), `> 인용`, `---`(구분선)
- 공백에 붙은 `*`·`_`(`2 * 3 * 4`, `* 가 *`)와 단어 중간의 `_`(`snake_case`, `_foo_bar`, `a__b__c`)는 기울임·굵게로 보지 않고 그대로 둡니다
- `# **A** B`처럼 제목 안에 서식이 있어도 제목 전체가 한 번만 적용되고, 겹치거나 맞붙은 서식 범위는 하나로 합쳐집니다
- 한 줄에서 열고 닫는 ` ```코드``` `는 블록으로 보지 않고 그 줄만 그대로 두며, `*a **b** c*`처럼 안에 굵게가 섞여도 바깥 기울임이 끝까지 적용됩니다
- 서식 범위 단위는 UTF-16 코드유닛입니다 (이모지 포함)

### `ReplyRawMarkdown`

파서를 거치지 않고 본문과 서식 범위를 직접 만들어 `adb` 공유 인텐트로 보냅니다. 이미 평문으로 가공한 문장이나, 다른 곳에서 만든 서식 범위를 그대로 싣고 싶을 때 씁니다.

```go
rich := mio.RichText{Bold: [][2]int{{0, 2}}, Italic: [][2]int{{3, 3}}}
chat.ReplyRawMarkdown("테스트 1012", "본문", rich)
chat.ReplyRawMarkdown(chat.Channel.ID, "본문", rich)
chat.ReplyRawMarkdown("테스트 1012", "본문", rich, 42)
bot.ReplyRawMarkdown("테스트 1012", "본문", mio.Attachment{"richText": rich})
chat.ReplyRawMarkdown(nil, "서식 없는 본문", nil)
```

- `RichText{Bold, Italic, Strike}` — 범위는 `[시작, 길이]`이고 단위는 UTF-16 코드유닛입니다 (`mio.RichText = arisa.RichText`)
- 첫 번째 인자는 항상 `target`(방 이름·ID)이라 `bot.ReplyRawMarkdown`과 `chat.ReplyRawMarkdown`의 모양이 같습니다. `ChatContext`에서 `nil`을 넘기면 현재 방에 보냅니다
- `richText`에는 `mio.RichText`, `*mio.RichText`, `mio.Attachment`, `map[string]any`, `nil`(서식 없음)을 넘길 수 있습니다. `{"richText": {...}}` JSON으로 직렬화해 인텐트에 싣고, 이미 `richText` 키가 있는 맵은 그대로 인코딩합니다
- 맨 뒤에 `threadID`를 하나 더 넘길 수 있습니다 (`chat.ReplyRawMarkdown("테스트 1012", "본문", rich, 42)`). `ReplyMarkdown`처럼 정수 타입인지만 확인하고, adb 인텐트로는 스레드를 지정할 수 없어 방에 그대로 보냅니다
- 인자가 다섯 개 이상이면 `arisa: reply accepts at most 4 arguments, got N`, `threadID`가 정수가 아니면 `arisa: reply thread id must be an integer, got T`를 돌려줍니다
- `nil`이나 범위가 빈 `RichText`는 `EXTRA_CHAT_ATTACHMENT` 없이 본문만 보냅니다
- 본문이 비면 `arisa: markdown message is empty`, 지원하지 않는 타입은 `arisa: unsupported rich text type ...`를 돌려줍니다
- 실패해도 `Reply`로 대신 보내지 않고 `error`만 돌려줍니다. `ReplyMarkdown`도 같습니다
- 마크다운 기호를 해석하는 파서(`parseMarkdown`·`formatMarkdown`)는 패키지 밖으로 공개되지 않습니다. 마크다운은 `ReplyMarkdown`이, 이미 만든 서식 범위는 이 메서드가 보냅니다

## 라이선스

Apache-2.0
