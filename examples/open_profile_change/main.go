package main

import (
	"context"
	"log"
	"time"

	"github.com/mini-friedegg/mio"
)

func main() {
	bot, err := mio.Create("127.0.0.1:3005")
	if err != nil {
		log.Fatal(err)
	}
	defer bot.Close()

	bot.OnOpenProfileChange(func(e *mio.OpenProfileChangeContext) {
		ctx := e.Context()
		if e.IsNameChange() {
			e.Channel.Reply(ctx, "닉네임 변경: "+e.Before.Name+" -> "+e.After.Name)
		}
		if e.IsProfileChange() {
			e.Channel.Reply(ctx, "프로필 사진 변경: "+e.Before.ProfileImageURL+" -> "+e.After.ProfileImageURL)
		}
	},
		mio.WithOpenProfilePollRate(time.Second),
		mio.WithOpenProfileSyncInterval(30*time.Second),
		mio.WithOpenProfileCooldown(3*time.Second),
	)

	log.Fatal(bot.Start(context.Background()))
}
