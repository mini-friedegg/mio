package main

import (
	"context"
	"fmt"
	"log"
	"os/signal"
	"strings"
	"syscall"
	"time"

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
			users, err := chat.GetReadMembers()
			if err != nil {
				return
			}
			names := make([]string, 0, len(users))
			for _, u := range users {
				names = append(names, u.Name)
			}
			channel.Send(fmt.Sprintf("읽은 사람(%d): %s", len(names), strings.Join(names, ", ")))
		} else if chat.Message == ".핑" {
			start := time.Now()
			if err := chat.Client().HealthCheck(chat.Context()); err == nil {
				channel.Send(fmt.Sprintf("퐁! (%dms)", time.Since(start).Milliseconds()))
			}
		} else if chat.Message == ".원본" {
			src, err := chat.GetSource()
			if err != nil || src == nil {
				return
			}
			chat.Reply(fmt.Sprintf("원본(%s): %s", src.User.Name, src.Message))
		}
	})

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	if err := bot.Start(ctx); err != nil {
		log.Fatal(err)
	}
}
