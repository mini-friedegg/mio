package miotest

import (
	"context"
	"net"
	"sync"
	"testing"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/test/bufconn"
	"google.golang.org/protobuf/types/known/emptypb"

	"github.com/mini-friedegg/mio"
	arisav1 "github.com/mini-friedegg/mio/gen/arisa/v1"
)

const bufSize = 1 << 20

const DefaultChannelID int64 = 1

type Reply struct {
	ChannelID int64
	ThreadID  int64
	Text      string
}

type Server struct {
	arisav1.UnimplementedArisaServer

	mu      sync.Mutex
	replies []Reply

	lis    *bufconn.Listener
	grpc   *grpc.Server
	conn   *grpc.ClientConn
	client *mio.Client
}

func NewServer(t testing.TB) *Server {
	t.Helper()

	s := &Server{lis: bufconn.Listen(bufSize)}
	s.grpc = grpc.NewServer()
	arisav1.RegisterArisaServer(s.grpc, s)
	go func() { _ = s.grpc.Serve(s.lis) }()

	conn, err := grpc.NewClient("passthrough:///bufnet",
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) {
			return s.lis.DialContext(ctx)
		}),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		t.Fatalf("miotest: dial bufconn: %v", err)
	}
	s.conn = conn

	client, err := mio.NewClient("bufnet", mio.WithConn(conn))
	if err != nil {
		t.Fatalf("miotest: client: %v", err)
	}
	s.client = client

	t.Cleanup(s.Close)
	return s
}

func (s *Server) Close() {
	if s.conn != nil {
		_ = s.conn.Close()
	}
	if s.grpc != nil {
		s.grpc.Stop()
	}
	if s.lis != nil {
		_ = s.lis.Close()
	}
}

func (s *Server) Client() *mio.Client { return s.client }

func (s *Server) Bot(t testing.TB) *mio.Bot {
	t.Helper()
	bot, err := mio.NewBot("", mio.WithClient(s.client))
	if err != nil {
		t.Fatalf("miotest: bot: %v", err)
	}
	return bot
}

func (s *Server) Chat(text string) *mio.ChatContext {
	return s.ChatIn(DefaultChannelID, text)
}

func (s *Server) ChatIn(channelID int64, text string) *mio.ChatContext {
	return mio.NewChatContext(s.client, &mio.MessageEvent{
		Channel: &mio.Channel{ID: channelID, Type: "MultiChat"},
		Author:  &mio.User{ID: 1, Name: "tester"},
		Text:    text,
	})
}

func (s *Server) Replies() []Reply {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]Reply, len(s.replies))
	copy(out, s.replies)
	return out
}

func (s *Server) Last() (Reply, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.replies) == 0 {
		return Reply{}, false
	}
	return s.replies[len(s.replies)-1], true
}

func (s *Server) Reset() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.replies = nil
}

func (s *Server) Reply(_ context.Context, req *arisav1.ReplyRequest) (*emptypb.Empty, error) {
	var threadID int64
	if req.ThreadId != nil {
		threadID = *req.ThreadId
	}
	s.mu.Lock()
	s.replies = append(s.replies, Reply{
		ChannelID: req.ChannelId,
		ThreadID:  threadID,
		Text:      req.Message,
	})
	s.mu.Unlock()
	return &emptypb.Empty{}, nil
}

func (s *Server) SendMedia(context.Context, *arisav1.SendMediaRequest) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

func (s *Server) RawQuery(context.Context, *arisav1.RawQueryRequest) (*arisav1.RawQueryResponse, error) {
	return &arisav1.RawQueryResponse{}, nil
}
