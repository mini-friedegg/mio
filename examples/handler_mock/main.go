package main

import (
	"fmt"
	"log"

	"github.com/mini-friedegg/mio"
	"github.com/mini-friedegg/mio/miotest"
)

func pingHandler(c *mio.ChatContext) {
	if c.Command != "!ping" {
		return
	}
	if err := c.Channel.Reply(c.Context(), "pong"); err != nil {
		log.Printf("reply: %v", err)
	}
}

func main() {
	srv := miotest.NewServer()
	defer srv.Close()

	pingHandler(srv.Chat("!ping"))

	reply, ok := srv.Last()
	if !ok {
		log.Fatal("no reply recorded")
	}
	fmt.Printf("channel=%d text=%s\n", reply.ChannelID, reply.Text)

	srv.Reset()
	pingHandler(srv.Chat("!other"))
	if _, ok := srv.Last(); ok {
		log.Fatal("handler replied to a foreign command")
	}
	fmt.Println("no reply for !other")
}
