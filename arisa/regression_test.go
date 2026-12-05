package arisa

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"sync/atomic"
	"testing"
	"time"

	arisav1 "github.com/mini-friedegg/mio/gen/arisa/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

type fakeArisaServer struct {
	arisav1.UnimplementedArisaServer
	healthFailures atomic.Int32
	healthCalls    atomic.Int32
	subscribed     chan struct{}
}

func (s *fakeArisaServer) HealthCheck(ctx context.Context, req *emptypb.Empty) (*emptypb.Empty, error) {
	n := s.healthCalls.Add(1)
	if n <= s.healthFailures.Load() {
		return nil, status.Error(codes.Unavailable, "booting")
	}
	return &emptypb.Empty{}, nil
}

func (s *fakeArisaServer) SubscribeEvents(req *arisav1.SubscribeEventsRequest, stream grpc.ServerStreamingServer[arisav1.Event]) error {
	if s.subscribed != nil {
		select {
		case <-s.subscribed:
		default:
			close(s.subscribed)
		}
	}
	<-stream.Context().Done()
	return stream.Context().Err()
}

func (s *fakeArisaServer) RawQuery(ctx context.Context, req *arisav1.RawQueryRequest) (*arisav1.RawQueryResponse, error) {
	switch req.Sql {
	case "SELECT MAX(id) AS m FROM chat_logs":
		return &arisav1.RawQueryResponse{RowsJson: []string{`{"m":100}`}}, nil
	case "SELECT id, name FROM db2.open_link":
		return &arisav1.RawQueryResponse{RowsJson: []string{`{"id":9007199254740993,"name":"테스트방"}`}}, nil
	case "SELECT id, name FROM db2.friends":
		return &arisav1.RawQueryResponse{RowsJson: nil}, nil
	case "SELECT id, type, meta, link_id, active_member_ids FROM chat_rooms":
		return &arisav1.RawQueryResponse{RowsJson: []string{`{"id":465883954619222,"type":"OM","meta":"[]","link_id":9007199254740993,"active_member_ids":"[]"}`}}, nil
	default:
		return &arisav1.RawQueryResponse{RowsJson: []string{`{"id":5408}`}}, nil
	}
}

func (s *fakeArisaServer) GetChannel(ctx context.Context, req *arisav1.GetChannelRequest) (*arisav1.Channel, error) {
	name := "테스트방"
	return &arisav1.Channel{
		Id:          req.ChannelId,
		ChannelType: "OM",
		Name:        &name,
	}, nil
}

func (s *fakeArisaServer) GetMessage(ctx context.Context, req *arisav1.GetMessageRequest) (*arisav1.Event, error) {
	name := "테스트방"
	return &arisav1.Event{
		Value: &arisav1.Event_Message{
			Message: &arisav1.MessageEvent{
				MessageId: req.MessageId,
				Message:   "안녕",
				Channel:   &arisav1.Channel{Id: 465883954619222, Name: &name},
				Author:    &arisav1.Member{Id: 12345},
			},
		},
	}, nil
}

func (s *fakeArisaServer) GetMessages(ctx context.Context, req *arisav1.GetMessagesRequest) (*arisav1.GetMessagesResponse, error) {
	name := "테스트방"
	events := make([]*arisav1.Event, 0, len(req.MessageIds))
	for _, id := range req.MessageIds {
		events = append(events, &arisav1.Event{
			Value: &arisav1.Event_Message{
				Message: &arisav1.MessageEvent{
					MessageId: id,
					Message:   "안녕",
					Channel:   &arisav1.Channel{Id: req.ChannelId, Name: &name},
					Author:    &arisav1.Member{Id: 12345},
				},
			},
		})
	}
	return &arisav1.GetMessagesResponse{Events: events}, nil
}

func startFakeServer(t *testing.T, srv *fakeArisaServer) string {
	t.Helper()
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	gs := grpc.NewServer()
	arisav1.RegisterArisaServer(gs, srv)
	go func() { _ = gs.Serve(lis) }()
	t.Cleanup(gs.Stop)
	return lis.Addr().String()
}

func TestAnyToInt64JSONNumber(t *testing.T) {
	const big int64 = 9007199254740993 // > 2^53
	if got := anyToInt64(json.Number("9007199254740993")); got != big {
		t.Fatalf("anyToInt64(json.Number) = %d, want %d", got, big)
	}
	row := map[string]any{"id": json.Number("465883954619222")}
	if got := rowInt64(row, "id"); got != 465883954619222 {
		t.Fatalf("rowInt64 = %d, want 465883954619222", got)
	}
}

func TestGetChannelAndGetRecentChatsWithJSONNumber(t *testing.T) {
	srv := &fakeArisaServer{}
	addr := startFakeServer(t, srv)

	bot, err := NewBot(addr)
	if err != nil {
		t.Fatal(err)
	}
	defer bot.Close()

	ch := bot.GetChannel("테스트방")
	if ch.Err() != nil {
		t.Fatalf("GetChannel err: %v", ch.Err())
	}
	if ch.ID != 465883954619222 || ch.Name != "테스트방" {
		t.Fatalf("unexpected channel: %+v", ch)
	}

	msgs, err := ch.GetRecentChats(1)
	if err != nil {
		t.Fatalf("GetRecentChats err: %v", err)
	}
	if len(msgs) != 1 || msgs[0].ID != 5408 || msgs[0].Text != "안녕" {
		t.Fatalf("unexpected msgs: %+v", msgs)
	}
}

func TestStartRetriesInitialHealthCheckAndStopsOnCanceledCtx(t *testing.T) {
	srv := &fakeArisaServer{subscribed: make(chan struct{})}
	srv.healthFailures.Store(2)
	addr := startFakeServer(t, srv)

	bot, err := NewBot(addr, WithReconnectDelay(20*time.Millisecond), WithLogger(nil))
	if err != nil {
		t.Fatal(err)
	}
	defer bot.Close()

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		done <- bot.Start(ctx)
	}()

	select {
	case <-srv.subscribed:
	case <-time.After(2 * time.Second):
		t.Fatal("Start did not recover after initial HealthCheck failures")
	}
	if srv.healthCalls.Load() < 3 {
		t.Fatalf("expected >= 3 HealthCheck calls, got %d", srv.healthCalls.Load())
	}

	cancel()
	select {
	case err := <-done:
		if err != nil && !errors.Is(err, context.Canceled) {
			t.Fatalf("Start returned unexpected err: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Start did not exit after cancel")
	}

	srv2 := &fakeArisaServer{}
	srv2.healthFailures.Store(100)
	addr2 := startFakeServer(t, srv2)
	bot2, err := NewBot(addr2, WithReconnectDelay(5*time.Second), WithLogger(nil))
	if err != nil {
		t.Fatal(err)
	}
	defer bot2.Close()

	cctx, ccancel := context.WithCancel(context.Background())
	ccancel()
	start := time.Now()
	if err := bot2.Start(cctx); err != nil {
		t.Fatalf("canceled Start err: %v", err)
	}
	if time.Since(start) > 500*time.Millisecond {
		t.Fatalf("canceled Start took too long: %v", time.Since(start))
	}
}
